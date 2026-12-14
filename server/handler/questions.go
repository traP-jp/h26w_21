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

// ListQuestions は GET /api/questions。新着順、または「気になる」の人数が多い順に返す。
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

	ctx := c.Request().Context()
	me := currentMember(c)
	result := QuestionPage{Items: []QuestionListItem{}, Page: page, PageSize: pageSize}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &result.TotalCount, `SELECT COUNT(*) FROM qa_questions`); err != nil {
			return err
		}
		var rows []questionRow
		offset := (int64(page) - 1) * int64(pageSize)
		if err := tx.SelectContext(ctx, &rows, `SELECT `+questionColumns+questionsWithProfile+`
			ORDER BY `+orderBy+` LIMIT ? OFFSET ?`, me.traqID, pageSize, offset); err != nil {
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
	Title *string `json:"title"`
	Body  *string `json:"body"`
}

// CreateQuestion は POST /api/questions。状態が open の質問を作る。
func (h *Handler) CreateQuestion(c echo.Context) error {
	var req createQuestionRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.Title == nil || req.Body == nil {
		return badRequest("title and body are required")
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
			INSERT INTO qa_questions (author_id, title, body, created_at, updated_at)
			VALUES (?, ?, ?, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`, me.traqID, *req.Title, *req.Body)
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

	isAuthor := me.traqID == question.AuthorID
	detail := QuestionDetail{
		Question: question.question(),
		Answers:  []AnswerDetail{},
		Permissions: QuestionPermissions{
			CanEdit:         isAuthor,
			CanChangeStatus: isAuthor || me.isAdmin,
		},
	}
	for _, answer := range answers {
		detail.Answers = append(detail.Answers, AnswerDetail{
			Answer:      answer.answer(),
			Permissions: AnswerPermissions{CanEdit: me.traqID == answer.AuthorID},
		})
	}
	return c.JSON(http.StatusOK, detail)
}

type updateQuestionRequest struct {
	Title *string `json:"title"`
	Body  *string `json:"body"`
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
	if req.Title == nil && req.Body == nil {
		return badRequest("title or body is required")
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

	return h.changeQuestion(c, id, false, func(q *questionRow) {
		if req.Title != nil {
			q.Title = *req.Title
		}
		if req.Body != nil {
			q.Body = *req.Body
		}
	})
}

type updateQuestionStatusRequest struct {
	Status *string `json:"status"`
}

// UpdateQuestionStatus は PATCH /api/questions/:questionId/status。質問者または管理者が、質問を閉じる・再開する。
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

	return h.changeQuestion(c, id, true, func(q *questionRow) {
		q.Status = *req.Status
	})
}

// changeQuestion は質問を行ロックして読み、change で書き換え、変化があれば保存して 200 で返す。
// 投稿者本人でなければ 403 を返す。allowAdmin が true なら管理者も変更できる。
// 値が変わらなかったときは updated_at を更新しない。
func (h *Handler) changeQuestion(c echo.Context, id int32, allowAdmin bool, change func(q *questionRow)) error {
	ctx := c.Request().Context()
	me := currentMember(c)
	var saved questionRow
	err := h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var current questionRow
		err := tx.GetContext(ctx, &current, `
			SELECT id, author_id, title, body, status FROM qa_questions WHERE id = ? FOR UPDATE`, id)
		if err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		if me.traqID != current.AuthorID && !(allowAdmin && me.isAdmin) {
			return echo.NewHTTPError(http.StatusForbidden, "You cannot change this question")
		}

		next := current
		change(&next)
		if next != current {
			_, err := tx.ExecContext(ctx, `
				UPDATE qa_questions SET title = ?, body = ?, status = ?, updated_at = UTC_TIMESTAMP(6)
				WHERE id = ?`, next.Title, next.Body, next.Status, id)
			if err != nil {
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
