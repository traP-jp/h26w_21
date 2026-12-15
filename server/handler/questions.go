package handler

import (
	"math"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

type questionSort string

const (
	questionSortNewest   questionSort = "newest"
	questionSortInterest questionSort = "interest"
)

func validQuestionCategory(category string) bool {
	switch category {
	case "algorithm", "CTF", "Game", "graphics", "Kaggle", "sound", "SysAd", "traP", "univ", "others":
		return true
	default:
		return false
	}
}

// ListQuestions は GET /api/questions。カテゴリで絞り込み、新着順または「気になる」の人数が多い順に返す。
// 最終ページを超えたページを指定しても 200 で、items は空の配列になる。
func (h *Handler) ListQuestions(c echo.Context) error {
	page, err := queryInt(c, "page", 1, 1, math.MaxInt32)
	if err != nil {
		return err
	}
	pageSize, err := queryInt(c, "pageSize", defaultPageSize, 1, maxPageSize)
	if err != nil {
		return err
	}

	sort := questionSortNewest
	if values := c.QueryParams()["sort"]; len(values) > 0 {
		if len(values) != 1 {
			return badRequest("sort must be specified at most once")
		}
		sort = questionSort(values[0])
	}
	const newestOrder = `q.created_at DESC, q.id DESC`
	var orderBy string
	switch sort {
	case questionSortNewest:
		orderBy = newestOrder
	case questionSortInterest:
		orderBy = `interest_count DESC, ` + newestOrder
	default:
		return badRequest("sort must be newest or interest")
	}
	var filter string
	var filterArgs []any
	if values, ok := c.QueryParams()["category"]; ok {
		if len(values) != 1 || (values[0] != "all" && !validQuestionCategory(values[0])) {
			return badRequest("category must be a question category or all, specified once")
		}
		if values[0] != "all" {
			filter = ` WHERE q.category = ?`
			filterArgs = append(filterArgs, values[0])
		}
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	result := QuestionPage{Items: []QuestionListItem{}, Page: page, PageSize: pageSize}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &result.Total, `SELECT COUNT(*) FROM qa_questions q`+filter, filterArgs...); err != nil {
			return err
		}
		if err := tx.GetContext(ctx, &result.UnansweredCount, `
			SELECT COUNT(*) FROM qa_questions q
			WHERE q.status = ? AND NOT EXISTS (SELECT 1 FROM qa_answers a WHERE a.question_id = q.id)`, statusOpen); err != nil {
			return err
		}
		var rows []questionRow
		offset := (int64(page) - 1) * int64(pageSize)
		queryArgs := append([]any{me.traqID}, filterArgs...)
		queryArgs = append(queryArgs, pageSize, offset)
		if err := tx.SelectContext(ctx, &rows, `SELECT `+questionColumns+questionsWithProfile+filter+`
			ORDER BY `+orderBy+` LIMIT ? OFFSET ?`, queryArgs...); err != nil {
			return err
		}
		questionIDs := make([]int32, 0, len(rows))
		for _, row := range rows {
			questionIDs = append(questionIDs, row.ID)
		}
		tagsByQuestion, err := loadQuestionTags(ctx, tx, questionIDs)
		if err != nil {
			return err
		}
		for _, row := range rows {
			row.Tags = tagsByQuestion[row.ID]
			result.Items = append(result.Items, row.listItem())
		}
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
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		question, err = readQuestion(ctx, tx, id, me.traqID)
		if err != nil {
			return err
		}
		return tx.SelectContext(ctx, &answers, selectAnswers+`
			WHERE a.question_id = ? ORDER BY a.created_at, a.id`, id)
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
		detail.Answers = append(detail.Answers, AnswerDetail{
			Answer:      answer.answer(),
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
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var current questionRow
		err := tx.GetContext(ctx, &current, `
			SELECT id, author_id, title, body, category, status, updated_at, last_activity_at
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
		contentChanged := next.Title != current.Title || next.Body != current.Body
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
