package handler

import (
	"context"
	"errors"
	"math"
	"net/http"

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

		if interested {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO qa_question_interests (question_id, traq_id, created_at, last_read_answer_id)
				VALUES (?, ?, UTC_TIMESTAMP(6), COALESCE((SELECT MAX(id) FROM qa_answers WHERE question_id = ?), 0))
				ON DUPLICATE KEY UPDATE traq_id = traq_id`, id, me.traqID, id)
		} else {
			_, err = tx.ExecContext(ctx, `DELETE FROM qa_question_interests WHERE question_id = ? AND traq_id = ?`, id, me.traqID)
		}
		if err != nil {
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

// MarkQuestionRead は POST /api/questions/:questionId/read。
// 閲覧者が「気になる」を付けている質問について、現時点までの回答を既読にする。
func (h *Handler) MarkQuestionRead(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	me := currentMember(c)
	var reactions QuestionReactions
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var existingID int32
		if err := tx.GetContext(ctx, &existingID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, id); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE qa_question_interests
			SET last_read_answer_id = COALESCE((SELECT MAX(id) FROM qa_answers WHERE question_id = ?), 0)
			WHERE question_id = ? AND traq_id = ?`, id, id, me.traqID); err != nil {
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

// ListMyInterests は GET /api/me/interests。閲覧者自身が「気になる」を付けている質問の一覧を返す。
func (h *Handler) ListMyInterests(c echo.Context) error {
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

	ctx := c.Request().Context()
	me := currentMember(c)
	result := InterestedQuestionPage{Items: []Question{}, Page: page, PageSize: pageSize}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		var summary struct {
			Total            int32 `db:"total"`
			TotalUnreadCount int32 `db:"total_unread_count"`
		}
		if err := tx.GetContext(ctx, &summary, `
			SELECT COUNT(*) AS total,
			       COALESCE(SUM(`+unreadAnswerCountSubquery+`), 0) AS total_unread_count
			FROM qa_question_interests my_i
			WHERE my_i.traq_id = ?`, me.traqID); err != nil {
			return err
		}
		result.Total = summary.Total
		result.TotalUnreadCount = summary.TotalUnreadCount
		offset := (int64(page) - 1) * int64(pageSize)
		if offset >= int64(result.Total) {
			return nil
		}

		var rows []questionRow
		if err := tx.SelectContext(ctx, &rows, `
			SELECT q.id, q.author_id, COALESCE(p.display_name, q.author_id) AS display_name,
			       q.title, q.body, q.category, q.status, q.created_at, q.updated_at, q.last_activity_at, q.closed_at,
			       (SELECT COUNT(*) FROM qa_answers a WHERE a.question_id = q.id) AS answer_count,
			       (SELECT COUNT(*) FROM qa_question_interests ci WHERE ci.question_id = q.id) AS interest_count,
			       1 AS interested,
			       `+unreadAnswerCountSubquery+` AS unread_count
			FROM qa_question_interests my_i
			JOIN qa_questions q ON q.id = my_i.question_id
			LEFT JOIN qa_profiles p ON p.traq_id = q.author_id
			WHERE my_i.traq_id = ?
			ORDER BY `+hasUnreadAnswerExpr+` DESC, q.last_activity_at DESC, q.created_at DESC, q.id DESC
			LIMIT ? OFFSET ?`, me.traqID, pageSize, offset); err != nil {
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
		interestedByQuestion, err := loadQuestionInterestedMembers(ctx, tx, questionIDs)
		if err != nil {
			return err
		}
		stampsByQuestion, err := loadQuestionStamps(ctx, tx, questionIDs, me.traqID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			row.Tags = tagsByQuestion[row.ID]
			row.InterestedMembers = interestedByQuestion[row.ID]
			row.Stamps = stampsByQuestion[row.ID]
			result.Items = append(result.Items, row.question())
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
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
		SELECT s.question_id AS target_id, s.stamp_id,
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
	TargetID    int32  `db:"target_id"`
	StampID     string `db:"stamp_id"`
	TraqID      string `db:"traq_id"`
	DisplayName string `db:"display_name"`
	Count       int32  `db:"count"`
}

// buildStampReactions は (target_id, stamp_created_at, stamp_id, member_created_at, traq_id) 昇順で
// 並んだ rows を StampReaction 配列へ集約する。
func buildStampReactions(rows []stampMemberRow, capacity int, viewerID string) map[int32][]StampReaction {
	result := make(map[int32][]StampReaction, capacity)
	for _, row := range rows {
		stamps := result[row.TargetID]
		if len(stamps) == 0 || stamps[len(stamps)-1].StampID != row.StampID {
			stamps = append(stamps, StampReaction{
				StampID: row.StampID,
				Members: make([]StampReactionMember, 0, 1),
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

type interestedMemberRow struct {
	QuestionID  int32  `db:"question_id"`
	TraqID      string `db:"traq_id"`
	DisplayName string `db:"display_name"`
}

func loadQuestionInterestedMembers(ctx context.Context, tx *sqlx.Tx, questionIDs []int32) (map[int32][]MemberProfile, error) {
	if len(questionIDs) == 0 {
		return make(map[int32][]MemberProfile), nil
	}
	query, args, err := sqlx.In(`
		SELECT i.question_id, i.traq_id, COALESCE(p.display_name, i.traq_id) AS display_name
		FROM qa_question_interests i
		LEFT JOIN qa_profiles p ON p.traq_id = i.traq_id
		WHERE i.question_id IN (?)
		ORDER BY i.question_id ASC, i.created_at ASC, i.traq_id ASC`, questionIDs)
	if err != nil {
		return nil, err
	}
	var rows []interestedMemberRow
	if err := tx.SelectContext(ctx, &rows, tx.Rebind(query), args...); err != nil {
		return nil, err
	}
	result := make(map[int32][]MemberProfile, len(questionIDs))
	for _, row := range rows {
		result[row.QuestionID] = append(result[row.QuestionID], MemberProfile{
			TraqID:      row.TraqID,
			DisplayName: row.DisplayName,
		})
	}
	return result, nil
}

func readQuestionReactions(ctx context.Context, tx *sqlx.Tx, questionID int32, viewerID string) (QuestionReactions, error) {
	interestedByQuestion, err := loadQuestionInterestedMembers(ctx, tx, []int32{questionID})
	if err != nil {
		return QuestionReactions{}, err
	}
	interestedMembers := interestedByQuestion[questionID]
	if interestedMembers == nil {
		interestedMembers = []MemberProfile{}
	}
	var viewerInterest struct {
		Interested  bool  `db:"interested"`
		UnreadCount int32 `db:"unread_count"`
	}
	if err := tx.GetContext(ctx, &viewerInterest, `
		SELECT COUNT(*) > 0 AS interested,
		       COALESCE(MAX(`+unreadAnswerCountSubquery+`), 0) AS unread_count
		FROM qa_question_interests my_i
		WHERE my_i.question_id = ? AND my_i.traq_id = ?`, questionID, viewerID); err != nil {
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
		Interested:        viewerInterest.Interested,
		InterestCount:     int32(len(interestedMembers)),
		InterestedMembers: interestedMembers,
		UnreadCount:       viewerInterest.UnreadCount,
		Stamps:            stamps,
	}, nil
}
