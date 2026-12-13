package handler

import (
	"context"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/cp-20/web-mini-template/server/internal/gen/openapi"
)

func (h *Handler) AddQuestionInterest(ctx context.Context, params openapi.AddQuestionInterestParams) (openapi.AddQuestionInterestRes, error) {
	return h.setQuestionInterest(ctx, params.QuestionId, true)
}

func (h *Handler) RemoveQuestionInterest(ctx context.Context, params openapi.RemoveQuestionInterestParams) (openapi.RemoveQuestionInterestRes, error) {
	return h.setQuestionInterest(ctx, params.QuestionId, false)
}

func (h *Handler) setQuestionInterest(ctx context.Context, id openapi.PostId, interested bool) (*openapi.QuestionInterest, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, nil, func(tx *sqlx.Tx) (*openapi.QuestionInterest, error) {
		// Serialize changes to each question's interests through the returned count.
		var questionID openapi.PostId
		if err := tx.GetContext(ctx, &questionID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, id); err != nil {
			return nil, knowledgePostError(err, "Question not found")
		}
		if interested {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO qa_question_interests (question_id, traq_id) VALUES (?, ?)
				ON DUPLICATE KEY UPDATE traq_id = ?`, questionID, member.id, member.id); err != nil {
				return nil, err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `DELETE FROM qa_question_interests WHERE question_id = ? AND traq_id = ?`, questionID, member.id); err != nil {
				return nil, err
			}
		}
		var count openapi.InterestCount
		if err := tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM qa_question_interests WHERE question_id = ?`, questionID); err != nil {
			return nil, err
		}
		return &openapi.QuestionInterest{ID: questionID, Interested: openapi.Interested(interested), InterestCount: count}, nil
	})
}

func (h *Handler) ListInterestedMembers(ctx context.Context, params openapi.ListInterestedMembersParams) (openapi.ListInterestedMembersRes, error) {
	member := knowledgeMemberFrom(ctx)
	return inTransaction(ctx, h.db, &knowledgeReadSnapshot, func(tx *sqlx.Tx) (openapi.ListInterestedMembersRes, error) {
		var authorID string
		if err := tx.GetContext(ctx, &authorID, `SELECT author_id FROM qa_questions WHERE id = ?`, params.QuestionId); err != nil {
			return nil, knowledgePostError(err, "Question not found")
		}
		if member.id != authorID {
			return nil, echo.NewHTTPError(http.StatusForbidden)
		}
		var profiles []struct {
			TraqID      string              `db:"traq_id"`
			DisplayName openapi.DisplayName `db:"display_name"`
		}
		if err := tx.SelectContext(ctx, &profiles, `
			SELECT i.traq_id, COALESCE(p.display_name, i.traq_id) AS display_name
			FROM qa_question_interests i LEFT JOIN qa_profiles p ON p.traq_id = i.traq_id
			WHERE i.question_id = ? ORDER BY i.traq_id`, params.QuestionId); err != nil {
			return nil, err
		}
		items := make([]openapi.MemberProfile, 0, len(profiles))
		for _, profile := range profiles {
			items = append(items, openapi.MemberProfile{TraqId: profile.TraqID, DisplayName: profile.DisplayName})
		}
		return &openapi.InterestedMembers{Items: items}, nil
	})
}
