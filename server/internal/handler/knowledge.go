package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/cp-20/web-mini-template/server/internal/gen/openapi"
)

func (h *Handler) GetMe(ctx context.Context) (openapi.GetMeRes, error) {
	member := knowledgeMemberFrom(ctx)
	var name openapi.DisplayName
	err := h.db.GetContext(ctx, &name, `SELECT display_name FROM qa_profiles WHERE traq_id = ?`, member.id)
	if errors.Is(err, sql.ErrNoRows) {
		name = openapi.DisplayName(member.id)
	} else if err != nil {
		return nil, err
	}
	return &openapi.MemberProfile{TraqId: member.id, DisplayName: name}, nil
}

func (h *Handler) UpdateMe(ctx context.Context, req *openapi.UpdateMeRequest) (openapi.UpdateMeRes, error) {
	member := knowledgeMemberFrom(ctx)
	_, err := h.db.ExecContext(ctx, `
		INSERT INTO qa_profiles (traq_id, display_name) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE display_name = ?`, member.id, req.DisplayName, req.DisplayName)
	if err != nil {
		return nil, err
	}
	return &openapi.MemberProfile{TraqId: member.id, DisplayName: req.DisplayName}, nil
}

func (h *Handler) ListQuestions(ctx context.Context, params openapi.ListQuestionsParams) (openapi.ListQuestionsRes, error) {
	member := knowledgeMemberFrom(ctx)
	page := params.Page.Or(1)
	size := params.PageSize.Or(20)
	offset := (int64(page) - 1) * int64(size)
	order := `q.created_at DESC, q.id DESC`
	if params.Sort.Or("") == "interest" {
		order = `interest_count DESC, ` + order
	}
	return inTransaction(ctx, h.db, &knowledgeReadSnapshot, func(tx *sqlx.Tx) (openapi.ListQuestionsRes, error) {
		var total int32
		if err := tx.GetContext(ctx, &total, `SELECT COUNT(*) FROM qa_questions`); err != nil {
			return nil, err
		}
		items := make([]openapi.QuestionListItem, 0)
		if offset < int64(total) {
			var questions []storedQuestion
			if err := tx.SelectContext(ctx, &questions, `
				SELECT `+questionColumns+`
				FROM qa_questions q LEFT JOIN qa_profiles p ON p.traq_id = q.author_id
				ORDER BY `+order+` LIMIT ? OFFSET ?`, member.id, size, offset); err != nil {
				return nil, err
			}
			for _, question := range questions {
				items = append(items, question.listItem())
			}
		}
		return &openapi.QuestionPage{Items: items, Page: page, PageSize: size, TotalCount: total}, nil
	})
}

func (h *Handler) CreateQuestion(ctx context.Context, req *openapi.CreateQuestionRequest) (openapi.CreateQuestionRes, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, nil, func(tx *sqlx.Tx) (openapi.CreateQuestionRes, error) {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO qa_questions (author_id, title, body, created_at, updated_at)
			VALUES (?, ?, ?, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`, member.id, req.Title, req.Body)
		if err != nil {
			return nil, err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		question, err := readQuestion(ctx, tx, openapi.PostId(id), member.id)
		if err != nil {
			return nil, err
		}
		return question.response(), nil
	})
}

func (h *Handler) GetQuestion(ctx context.Context, params openapi.GetQuestionParams) (openapi.GetQuestionRes, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, &knowledgeReadSnapshot, func(tx *sqlx.Tx) (openapi.GetQuestionRes, error) {
		question, err := readQuestion(ctx, tx, params.QuestionId, member.id)
		if err != nil {
			return nil, err
		}
		var records []storedAnswer
		if err := tx.SelectContext(ctx, &records, answersWithProfile+`
			WHERE a.question_id = ? ORDER BY a.created_at, a.id`, params.QuestionId); err != nil {
			return nil, err
		}
		answers := make([]openapi.AnswerDetail, 0, len(records))
		for _, record := range records {
			answer := record.response()
			answers = append(answers, openapi.AnswerDetail{
				ID: answer.ID, QuestionId: answer.QuestionId, Body: answer.Body, Author: answer.Author,
				CreatedAt: answer.CreatedAt, UpdatedAt: answer.UpdatedAt,
				Permissions: openapi.AnswerPermissions{CanEdit: member.id == record.AuthorID},
			})
		}
		response := question.response()
		ownQuestion := member.id == question.AuthorID
		return &openapi.QuestionDetail{
			ID: response.ID, Title: response.Title, Status: response.Status, Author: response.Author,
			CreatedAt: response.CreatedAt, UpdatedAt: response.UpdatedAt, Body: response.Body, Answers: answers,
			Interested: response.Interested, InterestCount: response.InterestCount,
			Permissions: openapi.QuestionPermissions{CanEdit: ownQuestion, CanChangeStatus: ownQuestion || member.isAdmin},
		}, nil
	})
}

func (h *Handler) UpdateQuestion(ctx context.Context, req *openapi.UpdateQuestionRequest, params openapi.UpdateQuestionParams) (openapi.UpdateQuestionRes, error) {
	return h.changeQuestion(ctx, params.QuestionId, false, func(question *storedQuestion) bool {
		title := req.Title.Or(question.Title)
		body := req.Body.Or(question.Body)
		changed := question.Title != title || question.Body != body
		question.Title = title
		question.Body = body
		return changed
	})
}

func (h *Handler) UpdateQuestionStatus(ctx context.Context, req *openapi.UpdateQuestionStatusRequest, params openapi.UpdateQuestionStatusParams) (openapi.UpdateQuestionStatusRes, error) {
	return h.changeQuestion(ctx, params.QuestionId, true, func(question *storedQuestion) bool {
		changed := question.Status != req.Status
		question.Status = req.Status
		return changed
	})
}

func (h *Handler) changeQuestion(ctx context.Context, id openapi.PostId, allowAdmin bool, change func(*storedQuestion) bool) (*openapi.Question, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, nil, func(tx *sqlx.Tx) (*openapi.Question, error) {
		var question storedQuestion
		if err := tx.GetContext(ctx, &question, `
			SELECT author_id, title, body, status FROM qa_questions WHERE id = ? FOR UPDATE`, id); err != nil {
			return nil, knowledgePostError(err, "Question not found")
		}
		if member.id != question.AuthorID && !(allowAdmin && member.isAdmin) {
			return nil, echo.NewHTTPError(http.StatusForbidden)
		}
		if change(&question) {
			_, err := tx.ExecContext(ctx, `
				UPDATE qa_questions SET title = ?, body = ?, status = ?, updated_at = UTC_TIMESTAMP(6) WHERE id = ?`,
				question.Title, question.Body, question.Status, id)
			if err != nil {
				return nil, err
			}
		}
		question, err := readQuestion(ctx, tx, id, member.id)
		if err != nil {
			return nil, err
		}
		return question.response(), nil
	})
}

func (h *Handler) CreateAnswer(ctx context.Context, req *openapi.WriteAnswerRequest, params openapi.CreateAnswerParams) (openapi.CreateAnswerRes, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, nil, func(tx *sqlx.Tx) (openapi.CreateAnswerRes, error) {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO qa_answers (question_id, author_id, body, created_at, updated_at)
			SELECT id, ?, ?, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6) FROM qa_questions WHERE id = ?`,
			member.id, req.Body, params.QuestionId)
		if err != nil {
			return nil, err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		if id == 0 {
			return nil, echo.NewHTTPError(http.StatusNotFound, "Question not found")
		}
		answer, err := readAnswer(ctx, tx, openapi.PostId(id))
		if err != nil {
			return nil, err
		}
		return answer.response(), nil
	})
}

func (h *Handler) UpdateAnswer(ctx context.Context, req *openapi.WriteAnswerRequest, params openapi.UpdateAnswerParams) (openapi.UpdateAnswerRes, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, nil, func(tx *sqlx.Tx) (openapi.UpdateAnswerRes, error) {
		var answer storedAnswer
		if err := tx.GetContext(ctx, &answer, `
			SELECT author_id, body FROM qa_answers WHERE id = ? FOR UPDATE`, params.AnswerId); err != nil {
			return nil, knowledgePostError(err, "Answer not found")
		}
		if member.id != answer.AuthorID {
			return nil, echo.NewHTTPError(http.StatusForbidden)
		}
		if req.Body != answer.Body {
			_, err := tx.ExecContext(ctx, `UPDATE qa_answers SET body = ?, updated_at = UTC_TIMESTAMP(6) WHERE id = ?`, req.Body, params.AnswerId)
			if err != nil {
				return nil, err
			}
		}
		answer, err := readAnswer(ctx, tx, params.AnswerId)
		if err != nil {
			return nil, err
		}
		return answer.response(), nil
	})
}
