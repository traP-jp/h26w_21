package handler

import (
	"cmp"
	"context"
	"log"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

type questionSort string

const (
	questionSortNewest    questionSort = "newest"
	questionSortUpdated   questionSort = "updated"
	questionSortInterest  questionSort = "interest"
	questionSortAnswers   questionSort = "answers"
	questionSortRelevance questionSort = "relevance"
	maxFullTextLength                  = 500
	maxVectorQueryLength               = 500
)

func validQuestionCategory(category string) bool {
	switch category {
	case "creation", "programming", "study", "life", "relationship", "other":
		return true
	default:
		return false
	}
}

func querySingleParam(params url.Values, name string) (string, bool, error) {
	values, ok := params[name]
	if !ok {
		return "", false, nil
	}
	if len(values) != 1 || values[0] == "" {
		return "", false, badRequest(name + " must be specified once and not be empty")
	}
	return values[0], true, nil
}

func queryTagFilters(params url.Values) ([]string, error) {
	values, ok := params["tag"]
	if !ok {
		return nil, nil
	}
	if len(values) > maxQuestionTags {
		return nil, badRequest("tag must be specified at most " + strconv.Itoa(maxQuestionTags) + " times")
	}
	tags := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, tag := range values {
		if err := validateTag(tag); err != nil {
			return nil, err
		}
		if _, dup := seen[tag]; dup {
			continue
		}
		seen[tag] = struct{}{}
		tags = append(tags, tag)
	}
	return tags, nil
}

// ListQuestions は GET /api/questions。全文検索・各種フィルタ・ソート順で質問一覧を返す。
// 最終ページを超えたページを指定しても 200 で、items は空の配列になる。
func (h *Handler) ListQuestions(c echo.Context) error {
	params, err := parseQueryParams(c)
	if err != nil {
		return err
	}
	page, err := queryInt(params, "page", 1, 1, math.MaxInt32)
	if err != nil {
		return err
	}
	pageSize, err := queryInt(params, "pageSize", defaultPageSize, 1, maxPageSize)
	if err != nil {
		return err
	}

	rawFullText, hasFullText, err := querySingleParam(params, "fullText")
	if err != nil {
		return err
	}
	rawVectorQuery, hasVectorQuery, err := querySingleParam(params, "vectorQuery")
	if err != nil {
		return err
	}
	if hasFullText && hasVectorQuery {
		return badRequest("fullText and vectorQuery cannot be used together")
	}

	sort := questionSortNewest
	if hasVectorQuery {
		sort = questionSortRelevance
	}
	if rawSort, ok, err := querySingleParam(params, "sort"); err != nil {
		return err
	} else if ok {
		sort = questionSort(rawSort)
	}
	const newestOrder = `q.created_at DESC, q.id DESC`
	var orderBy string
	switch sort {
	case questionSortNewest:
		orderBy = newestOrder
	case questionSortUpdated:
		orderBy = `q.last_activity_at DESC, ` + newestOrder
	case questionSortInterest:
		orderBy = `interest_count DESC, ` + newestOrder
	case questionSortAnswers:
		orderBy = `answer_count DESC, ` + newestOrder
	case questionSortRelevance:
		if !hasVectorQuery {
			return badRequest("sort=relevance requires vectorQuery")
		}
	default:
		return badRequest("sort must be newest, updated, interest, answers or relevance")
	}

	var conditions []string
	var filterArgs []any

	if hasFullText {
		if err := checkText("fullText", rawFullText, maxFullTextLength); err != nil {
			return err
		}
		terms := strings.FieldsFunc(strings.TrimSpace(rawFullText), unicode.IsSpace)
		seenTerms := make(map[string]struct{}, len(terms))
		for _, term := range terms {
			if _, dup := seenTerms[term]; dup {
				continue
			}
			seenTerms[term] = struct{}{}
			pattern := "%" + escapeLike(term) + "%"
			conditions = append(conditions, `(
				q.title COLLATE utf8mb4_0900_as_ci LIKE CONVERT(? USING utf8mb4) COLLATE utf8mb4_0900_as_ci ESCAPE '!'
				OR q.body COLLATE utf8mb4_0900_as_ci LIKE CONVERT(? USING utf8mb4) COLLATE utf8mb4_0900_as_ci ESCAPE '!'
				OR EXISTS (
					SELECT 1 FROM qa_answers a
					WHERE a.question_id = q.id
					  AND a.body COLLATE utf8mb4_0900_as_ci LIKE CONVERT(? USING utf8mb4) COLLATE utf8mb4_0900_as_ci ESCAPE '!'
				)
			)`)
			filterArgs = append(filterArgs, pattern, pattern, pattern)
		}
	}
	if hasVectorQuery {
		if err := checkText("vectorQuery", rawVectorQuery, maxVectorQueryLength); err != nil {
			return err
		}
	}

	if author, ok, err := querySingleParam(params, "author"); err != nil {
		return err
	} else if ok {
		if !traqIDPattern.MatchString(author) {
			return badRequest("author must be a valid traQ ID without leading @")
		}
		conditions = append(conditions, `q.author_id = ?`)
		filterArgs = append(filterArgs, author)
	}

	if category, ok, err := querySingleParam(params, "category"); err != nil {
		return err
	} else if ok {
		if category != "all" && !validQuestionCategory(category) {
			return badRequest("category must be a question category or all")
		}
		if category != "all" {
			conditions = append(conditions, `q.category = ?`)
			filterArgs = append(filterArgs, category)
		}
	}

	tags, err := queryTagFilters(params)
	if err != nil {
		return err
	}
	if len(tags) > 0 {
		placeholders := strings.Repeat("?, ", len(tags)-1) + "?"
		conditions = append(conditions, `q.id IN (SELECT t.question_id FROM qa_question_tags t WHERE t.tag IN (`+placeholders+`) GROUP BY t.question_id HAVING COUNT(*) = ?)`)
		for _, tag := range tags {
			filterArgs = append(filterArgs, tag)
		}
		filterArgs = append(filterArgs, len(tags))
	}

	if status, ok, err := querySingleParam(params, "status"); err != nil {
		return err
	} else if ok {
		if status != statusOpen && status != statusClosed {
			return badRequest("status must be open or closed")
		}
		conditions = append(conditions, `q.status = ?`)
		filterArgs = append(filterArgs, status)
	}

	if unanswered, ok, err := querySingleParam(params, "unanswered"); err != nil {
		return err
	} else if ok {
		switch unanswered {
		case "true":
			conditions = append(conditions, `NOT EXISTS (SELECT 1 FROM qa_answers a WHERE a.question_id = q.id)`)
		case "false":
			conditions = append(conditions, `EXISTS (SELECT 1 FROM qa_answers a WHERE a.question_id = q.id)`)
		default:
			return badRequest("unanswered must be true or false")
		}
	}

	var filter string
	if len(conditions) > 0 {
		filter = ` WHERE ` + strings.Join(conditions, ` AND `)
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	if hasVectorQuery {
		return h.listQuestionsByVector(c, ctx, me, strings.TrimSpace(rawVectorQuery), filter, filterArgs, sort, orderBy, page, pageSize)
	}

	result := QuestionPage{Items: []Question{}, Page: page, PageSize: pageSize}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &result.Total, `SELECT COUNT(*) FROM qa_questions q`+filter, filterArgs...); err != nil {
			return err
		}
		if err := tx.GetContext(ctx, &result.UnansweredCount, `
			SELECT COUNT(*) FROM qa_questions q
			WHERE q.status = ? AND NOT EXISTS (SELECT 1 FROM qa_answers a WHERE a.question_id = q.id)`, statusOpen); err != nil {
			return err
		}
		offset := (int64(page) - 1) * int64(pageSize)
		if offset >= int64(result.Total) {
			return nil
		}
		var rows []questionRow
		queryArgs := append([]any{me.traqID}, filterArgs...)
		queryArgs = append(queryArgs, pageSize, offset)
		if err := tx.SelectContext(ctx, &rows, `SELECT `+questionColumns+questionsWithProfile+filter+`
			ORDER BY `+orderBy+` LIMIT ? OFFSET ?`, queryArgs...); err != nil {
			return err
		}
		items, err := buildQuestions(ctx, tx, me.traqID, rows)
		if err != nil {
			return err
		}
		result.Items = items
		return nil
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func buildQuestions(ctx context.Context, tx *sqlx.Tx, viewerID string, rows []questionRow) ([]Question, error) {
	if len(rows) == 0 {
		return []Question{}, nil
	}
	questionIDs := make([]int32, 0, len(rows))
	for _, row := range rows {
		questionIDs = append(questionIDs, row.ID)
	}
	tagsByQuestion, err := loadQuestionTags(ctx, tx, questionIDs)
	if err != nil {
		return nil, err
	}
	stampsByQuestion, err := loadQuestionStamps(ctx, tx, questionIDs, viewerID)
	if err != nil {
		return nil, err
	}
	items := make([]Question, 0, len(rows))
	for _, row := range rows {
		row.Tags = tagsByQuestion[row.ID]
		row.Stamps = stampsByQuestion[row.ID]
		items = append(items, row.question())
	}
	return items, nil
}

type vectorCandidateRow struct {
	ID        int32     `db:"id"`
	CreatedAt time.Time `db:"created_at"`
}

type scoredQuestionCandidate struct {
	id        int32
	createdAt time.Time
	score     float64
}

func (h *Handler) listQuestionsByVector(
	c echo.Context,
	ctx context.Context,
	me member,
	query string,
	filter string,
	filterArgs []any,
	sort questionSort,
	orderBy string,
	page, pageSize int32,
) error {
	if h.vectorIndex == nil || !h.vectorIndex.Available() {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Vector search is currently unavailable")
	}
	queryVec, err := h.vectorIndex.EmbedQuery(ctx, query)
	if err != nil {
		log.Printf("vector search embed query failed: %v", err)
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Vector search is currently unavailable").SetInternal(err)
	}

	result := QuestionPage{Items: []Question{}, Page: page, PageSize: pageSize}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &result.UnansweredCount, `
			SELECT COUNT(*) FROM qa_questions q
			WHERE q.status = ? AND NOT EXISTS (SELECT 1 FROM qa_answers a WHERE a.question_id = q.id)`, statusOpen); err != nil {
			return err
		}

		var candidates []vectorCandidateRow
		if err := tx.SelectContext(ctx, &candidates, `SELECT q.id, q.created_at FROM qa_questions q`+filter, filterArgs...); err != nil {
			return err
		}
		candidateIDs := make([]int32, 0, len(candidates))
		for _, cand := range candidates {
			candidateIDs = append(candidateIDs, cand.ID)
		}
		scores := h.vectorIndex.ScoreQuestions(queryVec, candidateIDs)
		matched := make([]scoredQuestionCandidate, 0, len(scores))
		for _, cand := range candidates {
			if score, ok := scores[cand.ID]; ok {
				matched = append(matched, scoredQuestionCandidate{
					id:        cand.ID,
					createdAt: cand.CreatedAt,
					score:     score,
				})
			}
		}

		result.Total = int32(len(matched))
		offset := (int64(page) - 1) * int64(pageSize)
		if offset >= int64(result.Total) {
			return nil
		}

		var rows []questionRow
		if sort == questionSortRelevance {
			slices.SortFunc(matched, func(a, b scoredQuestionCandidate) int {
				if c := cmp.Compare(b.score, a.score); c != 0 {
					return c
				}
				if !a.createdAt.Equal(b.createdAt) {
					if b.createdAt.After(a.createdAt) {
						return 1
					}
					return -1
				}
				return cmp.Compare(b.id, a.id)
			})
			end := min(offset+int64(pageSize), int64(len(matched)))
			pageSlice := matched[offset:end]
			pageIDs := make([]int32, 0, len(pageSlice))
			for _, item := range pageSlice {
				pageIDs = append(pageIDs, item.id)
			}
			inQuery, inArgs, err := sqlx.In(`SELECT `+questionColumns+questionsWithProfile+` WHERE q.id IN (?)`, me.traqID, pageIDs)
			if err != nil {
				return err
			}
			var fetched []questionRow
			if err := tx.SelectContext(ctx, &fetched, tx.Rebind(inQuery), inArgs...); err != nil {
				return err
			}
			byID := make(map[int32]questionRow, len(fetched))
			for _, row := range fetched {
				byID[row.ID] = row
			}
			rows = make([]questionRow, 0, len(pageIDs))
			for _, id := range pageIDs {
				if row, ok := byID[id]; ok {
					rows = append(rows, row)
				}
			}
		} else {
			matchedIDs := make([]int32, 0, len(matched))
			for _, item := range matched {
				matchedIDs = append(matchedIDs, item.id)
			}
			inQuery, inArgs, err := sqlx.In(
				`SELECT `+questionColumns+questionsWithProfile+` WHERE q.id IN (?) ORDER BY `+orderBy+` LIMIT ? OFFSET ?`,
				me.traqID, matchedIDs, pageSize, offset,
			)
			if err != nil {
				return err
			}
			if err := tx.SelectContext(ctx, &rows, tx.Rebind(inQuery), inArgs...); err != nil {
				return err
			}
		}

		items, err := buildQuestions(ctx, tx, me.traqID, rows)
		if err != nil {
			return err
		}
		result.Items = items
		return nil
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

type createQuestionRequest struct {
	Title    *string    `json:"title"`
	Body     *string    `json:"body"`
	Category *string    `json:"category"`
	Tags     *[]*string `json:"tags"`
}

// CreateQuestion は POST /api/questions。状態が open の質問を作る。
func (h *Handler) CreateQuestion(c echo.Context) error {
	var req createQuestionRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.Title == nil || req.Body == nil || req.Category == nil {
		return badRequest("title, body and category are required")
	}
	if !validQuestionCategory(*req.Category) {
		return badRequest("category must be a question category")
	}
	if err := checkText("title", *req.Title, maxTitleLength); err != nil {
		return err
	}
	if err := checkText("body", *req.Body, maxBodyLength); err != nil {
		return err
	}
	tags := []string{}
	if req.Tags != nil {
		var err error
		tags, err = validateTags(*req.Tags)
		if err != nil {
			return err
		}
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var created questionRow
	err := h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		now, err := dbNow(ctx, tx)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `
			INSERT INTO qa_questions (author_id, title, body, category, created_at, updated_at, last_activity_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, me.traqID, *req.Title, *req.Body, *req.Category, now, now, now)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		if err := insertQuestionTags(ctx, tx, int32(id), tags); err != nil {
			return err
		}
		created, err = readQuestion(ctx, tx, int32(id), me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	h.notifyVectorIndex()
	return c.JSON(http.StatusCreated, created.question())
}

// GetQuestion は GET /api/questions/:questionId。回答は古い順に全件返す。
func (h *Handler) GetQuestion(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var question questionRow
	var answers []answerRow
	var stampsByAnswer map[int32][]StampReaction
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		question, err = readQuestion(ctx, tx, id, me.traqID)
		if err != nil {
			return err
		}
		if err := tx.SelectContext(ctx, &answers, selectAnswers+`
			WHERE a.question_id = ? ORDER BY a.created_at, a.id`, id); err != nil {
			return err
		}
		answerIDs := make([]int32, 0, len(answers))
		for _, a := range answers {
			answerIDs = append(answerIDs, a.ID)
		}
		stampsByAnswer, err = loadAnswerStamps(ctx, tx, answerIDs, me.traqID)
		return err
	})
	if err != nil {
		return err
	}

	detail := QuestionDetail{
		Question:    question.question(),
		Answers:     []AnswerDetail{},
		Permissions: question.permissions(me),
	}
	for _, answer := range answers {
		item := answer.answer()
		if stamps := stampsByAnswer[answer.ID]; stamps != nil {
			item.Reactions.Stamps = stamps
		}
		detail.Answers = append(detail.Answers, AnswerDetail{
			Answer:      item,
			Permissions: AnswerPermissions{IsAuthor: me.traqID == answer.AuthorID},
		})
	}
	return c.JSON(http.StatusOK, detail)
}

func (q questionRow) permissions(me member) QuestionPermissions {
	isAuthor := q.AuthorID == me.traqID
	return QuestionPermissions{
		IsAuthor: isAuthor,
		CanClose: isAuthor && q.Status == statusOpen,
	}
}

type updateQuestionRequest struct {
	Title    *string `json:"title"`
	Body     *string `json:"body"`
	Category *string `json:"category"`
}

// UpdateQuestion は PATCH /api/questions/:questionId。投稿者本人が、指定した項目だけを更新する。
func (h *Handler) UpdateQuestion(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	var req updateQuestionRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.Title == nil && req.Body == nil && req.Category == nil {
		return badRequest("at least one of title, body or category is required")
	}
	if req.Category != nil && !validQuestionCategory(*req.Category) {
		return badRequest("category must be a question category")
	}
	if req.Title != nil {
		if err := checkText("title", *req.Title, maxTitleLength); err != nil {
			return err
		}
	}
	if req.Body != nil {
		if err := checkText("body", *req.Body, maxBodyLength); err != nil {
			return err
		}
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var saved questionRow
	var contentChanged bool
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var current questionRow
		err := tx.GetContext(ctx, &current, `
			SELECT id, author_id, title, body, category, updated_at, last_activity_at
			FROM qa_questions WHERE id = ? FOR UPDATE`, id)
		if err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		if current.AuthorID != me.traqID {
			return echo.NewHTTPError(http.StatusForbidden, "You cannot change this question")
		}
		next := current
		if req.Title != nil {
			next.Title = *req.Title
		}
		if req.Body != nil {
			next.Body = *req.Body
		}
		if req.Category != nil {
			next.Category = *req.Category
		}
		contentChanged = next.Title != current.Title || next.Body != current.Body
		categoryChanged := next.Category != current.Category
		if contentChanged || categoryChanged {
			now, err := dbNow(ctx, tx)
			if err != nil {
				return err
			}
			next.UpdatedAt = now
			if contentChanged {
				next.LastActivityAt = now
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE qa_questions
				SET title = ?, body = ?, category = ?, updated_at = ?, last_activity_at = ?
				WHERE id = ?`,
				next.Title, next.Body, next.Category, next.UpdatedAt, next.LastActivityAt, id); err != nil {
				return err
			}
		}
		saved, err = readQuestion(ctx, tx, id, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	if contentChanged {
		h.notifyVectorIndex()
	}
	return c.JSON(http.StatusOK, saved.question())
}

// CloseQuestion は POST /api/questions/:questionId/close。質問者本人が質問を閉じる。
func (h *Handler) CloseQuestion(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var saved questionRow
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var current questionRow
		err := tx.GetContext(ctx, &current, `
			SELECT id, author_id, status FROM qa_questions WHERE id = ? FOR UPDATE`, id)
		if err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		if current.AuthorID != me.traqID {
			return echo.NewHTTPError(http.StatusForbidden, "You cannot close this question")
		}
		if current.Status == statusOpen {
			if _, err := tx.ExecContext(ctx, `
				UPDATE qa_questions SET status = ?, updated_at = UTC_TIMESTAMP(6)
				WHERE id = ?`, statusClosed, id); err != nil {
				return err
			}
		}
		saved, err = readQuestion(ctx, tx, id, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, ClosedQuestion{
		Question:    saved.question(),
		Permissions: saved.permissions(me),
	})
}
