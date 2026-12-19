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
	"unicode/utf8"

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
	if hasFullText || hasVectorQuery {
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
		if !hasFullText && !hasVectorQuery {
			return badRequest("sort=relevance requires fullText or vectorQuery")
		}
	default:
		return badRequest("sort must be newest, updated, interest, answers or relevance")
	}

	var conditions []string
	var filterArgs []any
	var fullTextTerms []string

	if hasFullText {
		if err := checkText("fullText", rawFullText, maxFullTextLength); err != nil {
			return err
		}
		fullTextTerms = parseFullTextTerms(rawFullText)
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
	if hasFullText {
		return h.listQuestionsByFullText(c, ctx, me, fullTextTerms, filter, filterArgs, sort, page, pageSize)
	}

	result := QuestionPage{Items: []Question{}, Page: page, PageSize: pageSize}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &result.Total, `SELECT COUNT(*) FROM qa_questions q`+filter, filterArgs...); err != nil {
			return err
		}
		unansweredCount, err := countUnansweredQuestions(ctx, tx)
		if err != nil {
			return err
		}
		result.UnansweredCount = unansweredCount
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
		items, err := buildQuestionListItems(ctx, tx, rows)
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

func countUnansweredQuestions(ctx context.Context, tx *sqlx.Tx) (int32, error) {
	var count int32
	if err := tx.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM qa_questions q
		WHERE q.status = ? AND NOT EXISTS (SELECT 1 FROM qa_answers a WHERE a.question_id = q.id)`, statusOpen); err != nil {
		return 0, err
	}
	return count, nil
}

func buildQuestionListItems(ctx context.Context, tx *sqlx.Tx, rows []questionRow) ([]QuestionListItem, error) {
	if len(rows) == 0 {
		return []QuestionListItem{}, nil
	}
	questionIDs := make([]int32, 0, len(rows))
	for _, row := range rows {
		questionIDs = append(questionIDs, row.ID)
	}
	tagsByQuestion, err := loadQuestionTags(ctx, tx, questionIDs)
	if err != nil {
		return nil, err
	}
	items := make([]QuestionListItem, 0, len(rows))
	for _, row := range rows {
		row.Tags = tagsByQuestion[row.ID]
		items = append(items, row.listItem())
	}
	return items, nil
}

func loadOrderedQuestionListItems(ctx context.Context, tx *sqlx.Tx, viewerID string, pageIDs []int32) ([]QuestionListItem, error) {
	if len(pageIDs) == 0 {
		return []QuestionListItem{}, nil
	}
	inQuery, inArgs, err := sqlx.In(`SELECT `+questionColumns+questionsWithProfile+` WHERE q.id IN (?)`, viewerID, pageIDs)
	if err != nil {
		return nil, err
	}
	var fetched []questionRow
	if err := tx.SelectContext(ctx, &fetched, tx.Rebind(inQuery), inArgs...); err != nil {
		return nil, err
	}
	byID := make(map[int32]questionRow, len(fetched))
	for _, row := range fetched {
		byID[row.ID] = row
	}
	ordered := make([]questionRow, 0, len(pageIDs))
	for _, id := range pageIDs {
		row, ok := byID[id]
		if !ok {
			continue
		}
		ordered = append(ordered, row)
	}
	return buildQuestionListItems(ctx, tx, ordered)
}

type fullTextScoredCandidate struct {
	id             int32
	createdAt      time.Time
	lastActivityAt time.Time
	answerCount    int32
	interestCount  int32
	termCounts     []int
	matchedKinds   int
	totalMatches   int
}

// halfwidthKanaToHiragana は U+FF61〜U+FF9D の半角カタカナ・記号を全角ひらがな等へ対応付ける。
var halfwidthKanaToHiragana = [...]rune{
	'。', '「', '」', '、', '・', 'を', 'ぁ', 'ぃ', 'ぅ', 'ぇ', 'ぉ', 'ゃ', 'ゅ', 'ょ', 'っ', 'ー',
	'あ', 'い', 'う', 'え', 'お', 'か', 'き', 'く', 'け', 'こ', 'さ', 'し', 'す', 'せ', 'そ',
	'た', 'ち', 'つ', 'て', 'と', 'な', 'に', 'ぬ', 'ね', 'の', 'は', 'ひ', 'ふ', 'へ', 'ほ',
	'ま', 'み', 'む', 'め', 'も', 'や', 'ゆ', 'よ', 'ら', 'り', 'る', 'れ', 'ろ', 'わ', 'ん',
}

func combineDakuten(r rune) (rune, bool) {
	switch r {
	case 'か', 'き', 'く', 'け', 'こ',
		'さ', 'し', 'す', 'せ', 'そ',
		'た', 'ち', 'つ', 'て', 'と',
		'は', 'ひ', 'ふ', 'へ', 'ほ',
		'ゝ':
		return r + 1, true
	case 'う':
		return 'ゔ', true
	default:
		return 0, false
	}
}

func combineHandakuten(r rune) (rune, bool) {
	switch r {
	case 'は', 'ひ', 'ふ', 'へ', 'ほ':
		return r + 2, true
	default:
		return 0, false
	}
}

// normalizeFullText は fullText 検索の照合ルール（大文字・小文字、ひらがな・カタカナ、全角・半角を区別せず、
// 濁点・半濁点・アクセントは区別する）に合わせて文字列を正規化する。
func normalizeFullText(s string) string {
	out := make([]rune, 0, utf8.RuneCountInString(s))
	for _, r := range s {
		switch {
		case r == '\uFF9E' || r == '\u3099': // 半角濁点・結合濁点
			if len(out) > 0 {
				if combined, ok := combineDakuten(out[len(out)-1]); ok {
					out[len(out)-1] = combined
					continue
				}
			}
			if r == '\uFF9E' {
				out = append(out, '゛')
			} else {
				out = append(out, r)
			}
		case r == '\uFF9F' || r == '\u309A': // 半角半濁点・結合半濁点
			if len(out) > 0 {
				if combined, ok := combineHandakuten(out[len(out)-1]); ok {
					out[len(out)-1] = combined
					continue
				}
			}
			if r == '\uFF9F' {
				out = append(out, '゜')
			} else {
				out = append(out, r)
			}
		case r >= '\uFF61' && r <= '\uFF9D':
			out = append(out, halfwidthKanaToHiragana[r-'\uFF61'])
		case r >= '\u30A1' && r <= '\u30F6': // 全角カタカナ ァ〜ヶ
			out = append(out, r-0x60)
		case r == '\u30FD' || r == '\u30FE': // ヽ ヾ
			out = append(out, r-0x60)
		case r >= '\uFF01' && r <= '\uFF5E': // 全角 ASCII 記号・英数字
			out = append(out, unicode.ToLower(r-0xFEE0))
		case r == '\u3000': // 全角スペース
			out = append(out, ' ')
		case r == '\uFFE0': // ￠
			out = append(out, '¢')
		case r == '\uFFE1': // ￡
			out = append(out, '£')
		case r == '\uFFE3': // ￣
			out = append(out, '¯')
		case r == '\uFFE5': // ￥
			out = append(out, '¥')
		default:
			out = append(out, unicode.ToLower(r))
		}
	}
	return string(out)
}

func parseFullTextTerms(raw string) []string {
	fields := strings.FieldsFunc(strings.TrimSpace(raw), unicode.IsSpace)
	terms := make([]string, 0, len(fields))
	seen := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		norm := normalizeFullText(field)
		if norm == "" {
			continue
		}
		if _, dup := seen[norm]; dup {
			continue
		}
		seen[norm] = struct{}{}
		terms = append(terms, norm)
	}
	return terms
}

func addTermCounts(counts []int, terms []string, text string) {
	norm := normalizeFullText(text)
	for i, term := range terms {
		if c := strings.Count(norm, term); c > 0 {
			counts[i] += c
		}
	}
}

func (h *Handler) listQuestionsByFullText(
	c echo.Context,
	ctx context.Context,
	me member,
	terms []string,
	filter string,
	filterArgs []any,
	sort questionSort,
	page, pageSize int32,
) error {
	result := QuestionPage{Items: []QuestionListItem{}, Page: page, PageSize: pageSize}
	err := h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		unansweredCount, err := countUnansweredQuestions(ctx, tx)
		if err != nil {
			return err
		}
		result.UnansweredCount = unansweredCount

		var candidates []*fullTextScoredCandidate
		byID := make(map[int32]*fullTextScoredCandidate)
		if err := func() error {
			rows, err := tx.QueryxContext(ctx, `
				SELECT q.id, q.created_at, q.last_activity_at,
					(SELECT COUNT(*) FROM qa_answers a WHERE a.question_id = q.id) AS answer_count,
					(SELECT COUNT(*) FROM qa_question_interests i WHERE i.question_id = q.id) AS interest_count,
					q.title, q.body
				FROM qa_questions q`+filter, filterArgs...)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id, answerCount, interestCount int32
				var createdAt, lastActivityAt time.Time
				var title, body string
				if err := rows.Scan(&id, &createdAt, &lastActivityAt, &answerCount, &interestCount, &title, &body); err != nil {
					return err
				}
				cand := &fullTextScoredCandidate{
					id:             id,
					createdAt:      createdAt,
					lastActivityAt: lastActivityAt,
					answerCount:    answerCount,
					interestCount:  interestCount,
					termCounts:     make([]int, len(terms)),
				}
				addTermCounts(cand.termCounts, terms, title)
				addTermCounts(cand.termCounts, terms, body)
				candidates = append(candidates, cand)
				byID[id] = cand
			}
			return rows.Err()
		}(); err != nil {
			return err
		}

		if len(candidates) == 0 {
			return nil
		}

		if err := func() error {
			rows, err := tx.QueryxContext(ctx, `
				SELECT ans.question_id, ans.body
				FROM qa_answers ans
				INNER JOIN qa_questions q ON q.id = ans.question_id`+filter, filterArgs...)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var questionID int32
				var body string
				if err := rows.Scan(&questionID, &body); err != nil {
					return err
				}
				if cand, ok := byID[questionID]; ok {
					addTermCounts(cand.termCounts, terms, body)
				}
			}
			return rows.Err()
		}(); err != nil {
			return err
		}

		matched := make([]*fullTextScoredCandidate, 0, len(candidates))
		for _, cand := range candidates {
			for _, c := range cand.termCounts {
				if c > 0 {
					cand.matchedKinds++
					cand.totalMatches += c
				}
			}
			cand.termCounts = nil
			if cand.matchedKinds > 0 {
				matched = append(matched, cand)
			}
		}

		result.Total = int32(len(matched))
		offset := (int64(page) - 1) * int64(pageSize)
		if offset >= int64(result.Total) {
			return nil
		}

		slices.SortFunc(matched, func(a, b *fullTextScoredCandidate) int {
			switch sort {
			case questionSortRelevance:
				if c := cmp.Compare(b.matchedKinds, a.matchedKinds); c != 0 {
					return c
				}
				if c := cmp.Compare(b.totalMatches, a.totalMatches); c != 0 {
					return c
				}
			case questionSortUpdated:
				if c := b.lastActivityAt.Compare(a.lastActivityAt); c != 0 {
					return c
				}
			case questionSortInterest:
				if c := cmp.Compare(b.interestCount, a.interestCount); c != 0 {
					return c
				}
			case questionSortAnswers:
				if c := cmp.Compare(b.answerCount, a.answerCount); c != 0 {
					return c
				}
			}
			if c := b.createdAt.Compare(a.createdAt); c != 0 {
				return c
			}
			return cmp.Compare(b.id, a.id)
		})

		end := min(offset+int64(pageSize), int64(len(matched)))
		pageSlice := matched[offset:end]
		pageIDs := make([]int32, 0, len(pageSlice))
		for _, item := range pageSlice {
			pageIDs = append(pageIDs, item.id)
		}

		items, err := loadOrderedQuestionListItems(ctx, tx, me.traqID, pageIDs)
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
		unansweredCount, err := countUnansweredQuestions(ctx, tx)
		if err != nil {
			return err
		}
		result.UnansweredCount = unansweredCount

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

		if sort == questionSortRelevance {
			slices.SortFunc(matched, func(a, b scoredQuestionCandidate) int {
				if c := cmp.Compare(b.score, a.score); c != 0 {
					return c
				}
				if c := b.createdAt.Compare(a.createdAt); c != 0 {
					return c
				}
				return cmp.Compare(b.id, a.id)
			})
			end := min(offset+int64(pageSize), int64(len(matched)))
			pageSlice := matched[offset:end]
			pageIDs := make([]int32, 0, len(pageSlice))
			for _, item := range pageSlice {
				pageIDs = append(pageIDs, item.id)
			}
			items, err := loadOrderedQuestionListItems(ctx, tx, me.traqID, pageIDs)
			if err != nil {
				return err
			}
			result.Items = items
			return nil
		}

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
		var rows []questionRow
		if err := tx.SelectContext(ctx, &rows, tx.Rebind(inQuery), inArgs...); err != nil {
			return err
		}
		items, err := buildQuestionListItems(ctx, tx, rows)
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
