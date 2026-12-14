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
	case "algorithm", "SysAd", "graphics", "sound", "CTF", "game", "kaggle", "Univ", "日常":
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
		var rows []questionRow
		offset := (int64(page) - 1) * int64(pageSize)
		queryArgs := append([]any{me.traqID}, filterArgs...)
		queryArgs = append(queryArgs, pageSize, offset)
		if err := tx.SelectContext(ctx, &rows, `SELECT `+questionColumns+questionsWithProfile+filter+`
			ORDER BY `+orderBy+` LIMIT ? OFFSET ?`, queryArgs...); err != nil {
			return err
		}
		for _, row := range rows {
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
	Title    *string `json:"title"`
	Body     *string `json:"body"`
	Category *string `json:"category"`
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

	ctx := c.Request().Context()
	me := currentMember(c)
	var created questionRow
	err := h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO qa_questions (author_id, title, body, category, created_at, updated_at)
			VALUES (?, ?, ?, ?, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`, me.traqID, *req.Title, *req.Body, *req.Category)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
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
			Permissions: AnswerPermissions{CanEdit: me.traqID == answer.AuthorID},
		})
	}
	return c.JSON(http.StatusOK, detail)
}

func (q questionRow) permissions(me member) QuestionPermissions {
	nextStatus := statusOpen
	if q.Status == statusOpen {
		nextStatus = statusClosed
	}
	return QuestionPermissions{
		CanEdit:         q.AuthorID == me.traqID,
		CanChangeStatus: q.canSetStatus(me, nextStatus),
	}
}

func (q questionRow) canSetStatus(me member, status string) bool {
	return me.isAdmin || (status == statusClosed && q.AuthorID == me.traqID)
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

	me := currentMember(c)
	saved, err := h.changeQuestion(c, id, func(q *questionRow) bool {
		if q.AuthorID != me.traqID {
			return false
		}
		if req.Title != nil {
			q.Title = *req.Title
		}
		if req.Body != nil {
			q.Body = *req.Body
		}
		if req.Category != nil {
			q.Category = *req.Category
		}
		return true
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, saved.question())
}

type updateQuestionStatusRequest struct {
	Status *string `json:"status"`
}

// UpdateQuestionStatus は PATCH /api/questions/:questionId/status。質問者と管理者が質問を閉じられ、管理者が再開できる。
func (h *Handler) UpdateQuestionStatus(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	var req updateQuestionStatusRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.Status == nil || (*req.Status != statusOpen && *req.Status != statusClosed) {
		return badRequest("status must be open or closed")
	}

	me := currentMember(c)
	status := *req.Status
	saved, err := h.changeQuestion(c, id, func(q *questionRow) bool {
		if !q.canSetStatus(me, status) {
			return false
		}
		q.Status = status
		return true
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, QuestionStatusUpdate{
		Question:    saved.question(),
		Permissions: saved.permissions(me),
	})
}

// changeQuestion は質問を行ロックして読み、change が許可した変更を保存する。
// change が false を返した場合は 403 を返す。
// 値が変わらなかったときは updated_at を更新しない。
func (h *Handler) changeQuestion(c echo.Context, id int32, change func(q *questionRow) bool) (questionRow, error) {
	ctx := c.Request().Context()
	me := currentMember(c)
	var saved questionRow
	err := h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var current questionRow
		err := tx.GetContext(ctx, &current, `
			SELECT id, author_id, title, body, category, status FROM qa_questions WHERE id = ? FOR UPDATE`, id)
		if err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		next := current
		if !change(&next) {
			return echo.NewHTTPError(http.StatusForbidden, "You cannot change this question")
		}
		if next != current {
			_, err := tx.ExecContext(ctx, `
				UPDATE qa_questions SET title = ?, body = ?, category = ?, status = ?, updated_at = UTC_TIMESTAMP(6)
				WHERE id = ?`, next.Title, next.Body, next.Category, next.Status, id)
			if err != nil {
				return err
			}
		}
		saved, err = readQuestion(ctx, tx, id, me.traqID)
		return err
	})
	return saved, err
}
