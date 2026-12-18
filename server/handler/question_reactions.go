package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

// AddQuestionInterest は POST /api/questions/:questionId/interest。
func (h *Handler) AddQuestionInterest(c echo.Context) error {
	return h.setQuestionInterest(c, true)
}

// RemoveQuestionInterest は DELETE /api/questions/:questionId/interest。
func (h *Handler) RemoveQuestionInterest(c echo.Context) error {
	return h.setQuestionInterest(c, false)
}

func (h *Handler) setQuestionInterest(c echo.Context, interested bool) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	me := currentMember(c)
	var reactions QuestionReactions
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		// 同じ質問への付け外しは、質問の行をロックして集計まで直列に行う。
		var existingID int32
		if err := tx.GetContext(ctx, &existingID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, id); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}

		query := `DELETE FROM qa_question_interests WHERE question_id = ? AND traq_id = ?`
		if interested {
			query = `INSERT INTO qa_question_interests (question_id, traq_id) VALUES (?, ?)
				ON DUPLICATE KEY UPDATE traq_id = traq_id`
		}
		if _, err := tx.ExecContext(ctx, query, id, me.traqID); err != nil {
			return err
		}
		reactions, err = readQuestionReactions(ctx, tx, id, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reactions)
}

// AddQuestionStamp は POST /api/questions/:questionId/stamps/:stampId。質問にスタンプを付ける。
func (h *Handler) AddQuestionStamp(c echo.Context) error {
	return h.setQuestionStamp(c, true)
}

// RemoveQuestionStamp は DELETE /api/questions/:questionId/stamps/:stampId。質問に自分が付けたスタンプを取り消す。
func (h *Handler) RemoveQuestionStamp(c echo.Context) error {
	return h.setQuestionStamp(c, false)
}

func (h *Handler) setQuestionStamp(c echo.Context, stamped bool) error {
	questionID, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	stampID, err := parseStampID(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	if stamped && h.stampStore != nil {
		exists, err := h.stampStore.Exists(ctx, stampID)
		if err != nil {
			if errors.Is(err, ErrStampServiceUnavailable) {
				return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
			}
			return err
		}
		if !exists {
			return echo.NewHTTPError(http.StatusNotFound, "Stamp not found")
		}
	}
	me := currentMember(c)
	var reactions QuestionReactions
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var existingID int32
		if err := tx.GetContext(ctx, &existingID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, questionID); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		if stamped {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO qa_question_stamps (question_id, stamp_id, created_at)
				VALUES (?, ?, UTC_TIMESTAMP(6))
				ON DUPLICATE KEY UPDATE question_id = question_id`, questionID, stampID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO qa_question_stamp_members (question_id, stamp_id, traq_id, count, created_at)
				VALUES (?, ?, ?, 1, UTC_TIMESTAMP(6))
				ON DUPLICATE KEY UPDATE count = count + 1`, questionID, stampID, me.traqID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM qa_question_stamp_members
				WHERE question_id = ? AND stamp_id = ? AND traq_id = ?`, questionID, stampID, me.traqID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM qa_question_stamps
				WHERE question_id = ? AND stamp_id = ?
				  AND NOT EXISTS (
					SELECT 1 FROM qa_question_stamp_members m
					WHERE m.question_id = qa_question_stamps.question_id
					  AND m.stamp_id = qa_question_stamps.stamp_id
				  )`, questionID, stampID); err != nil {
				return err
			}
		}
		reactions, err = readQuestionReactions(ctx, tx, questionID, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reactions)
}

func loadQuestionStamps(ctx context.Context, tx *sqlx.Tx, questionIDs []int32, viewerID string) (map[int32][]StampReaction, error) {
	if len(questionIDs) == 0 {
		return make(map[int32][]StampReaction), nil
	}
	query, args, err := sqlx.In(`
		SELECT s.question_id AS target_id, s.stamp_id, s.created_at AS stamp_created_at,
		       m.traq_id, COALESCE(p.display_name, m.traq_id) AS display_name, m.count
		FROM qa_question_stamps s
		JOIN qa_question_stamp_members m
		  ON m.question_id = s.question_id AND m.stamp_id = s.stamp_id
		LEFT JOIN qa_profiles p
		  ON p.traq_id = m.traq_id
		WHERE s.question_id IN (?)
		ORDER BY s.question_id ASC, s.created_at ASC, s.stamp_id ASC, m.created_at ASC, m.traq_id ASC`, questionIDs)
	if err != nil {
		return nil, err
	}
	var rows []stampMemberRow
	if err := tx.SelectContext(ctx, &rows, tx.Rebind(query), args...); err != nil {
		return nil, err
	}
	return buildStampReactions(rows, len(questionIDs), viewerID), nil
}

type stampMemberRow struct {
	TargetID       int32     `db:"target_id"`
	StampID        string    `db:"stamp_id"`
	StampCreatedAt time.Time `db:"stamp_created_at"`
	TraqID         string    `db:"traq_id"`
	DisplayName    string    `db:"display_name"`
	Count          int32     `db:"count"`
}

// buildStampReactions は (target_id, stamp_created_at, stamp_id, member_created_at, traq_id) 昇順で
// 並んだ rows を StampReaction 配列へ集約する。
func buildStampReactions(rows []stampMemberRow, capacity int, viewerID string) map[int32][]StampReaction {
	result := make(map[int32][]StampReaction, capacity)
	for _, row := range rows {
		stamps := result[row.TargetID]
		if len(stamps) == 0 || stamps[len(stamps)-1].StampID != row.StampID {
			stamps = append(stamps, StampReaction{
				StampID:   row.StampID,
				CreatedAt: formatTimestamp(row.StampCreatedAt),
				Members:   make([]StampReactionMember, 0, 1),
			})
		}
		last := &stamps[len(stamps)-1]
		last.Count += row.Count
		if row.TraqID == viewerID {
			last.Stamped = true
		}
		last.Members = append(last.Members, StampReactionMember{
			Member: MemberProfile{TraqID: row.TraqID, DisplayName: row.DisplayName},
			Count:  row.Count,
		})
		result[row.TargetID] = stamps
	}
	return result
}

func readQuestionReactions(ctx context.Context, tx *sqlx.Tx, questionID int32, viewerID string) (QuestionReactions, error) {
	var interest struct {
		Count      int32 `db:"interest_count"`
		Interested bool  `db:"interested"`
	}
	if err := tx.GetContext(ctx, &interest, `
		SELECT COUNT(*) AS interest_count,
		       COALESCE(MAX(CASE WHEN traq_id = ? THEN 1 ELSE 0 END), 0) AS interested
		FROM qa_question_interests
		WHERE question_id = ?`, viewerID, questionID); err != nil {
		return QuestionReactions{}, err
	}
	stampsByQuestion, err := loadQuestionStamps(ctx, tx, []int32{questionID}, viewerID)
	if err != nil {
		return QuestionReactions{}, err
	}
	stamps := stampsByQuestion[questionID]
	if stamps == nil {
		stamps = []StampReaction{}
	}
	return QuestionReactions{
		Interested:    interest.Interested,
		InterestCount: interest.Count,
		Stamps:        stamps,
	}, nil
}
