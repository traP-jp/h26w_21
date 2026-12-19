package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

func getProfile(ctx context.Context, q sqlx.QueryerContext, traqID string) (MemberProfileDetail, error) {
	var row struct {
		DisplayName string `db:"display_name"`
		Bio         string `db:"bio"`
	}
	err := sqlx.GetContext(ctx, q, &row,
		`SELECT display_name, bio FROM qa_profiles WHERE traq_id = ?`, traqID)
	if errors.Is(err, sql.ErrNoRows) {
		return MemberProfileDetail{DisplayName: traqID, TraqID: traqID, Bio: ""}, nil
	}
	if err != nil {
		return MemberProfileDetail{}, err
	}
	return MemberProfileDetail{DisplayName: row.DisplayName, TraqID: traqID, Bio: row.Bio}, nil
}

// GetMe は GET /api/me。表示名を設定するまでは traQ ID、bio は空文字列を返す。
func (h *Handler) GetMe(c echo.Context) error {
	profile, err := getProfile(c.Request().Context(), h.db, currentMember(c).traqID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, profile)
}

// GetMember は GET /api/members/:traqId。指定した部員のプロフィールを返す。
// プロフィール未設定の部員でも、traQ ID の形式が正しければ初期値（displayName=traqId, bio=""）を返す。
func (h *Handler) GetMember(c echo.Context) error {
	traqID := c.Param("traqId")
	if !traqIDPattern.MatchString(traqID) {
		return badRequest("traqId must be a valid traQ ID")
	}
	profile, err := getProfile(c.Request().Context(), h.db, traqID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, profile)
}

type updateMeRequest struct {
	DisplayName *string `json:"displayName"`
	Bio         *string `json:"bio"`
}

// UpdateMe は PATCH /api/me。指定した項目だけを更新する。変更した表示名は過去の質問と回答にも読み出し時に反映される。
func (h *Handler) UpdateMe(c echo.Context) error {
	var req updateMeRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.DisplayName == nil && req.Bio == nil {
		return badRequest("at least one of displayName or bio is required")
	}
	if req.DisplayName != nil {
		if err := checkText("displayName", *req.DisplayName, maxDisplayNameLength); err != nil {
			return err
		}
	}
	if req.Bio != nil {
		if err := checkBio(*req.Bio); err != nil {
			return err
		}
	}

	me := currentMember(c)
	var updated MemberProfileDetail
	err := h.inTransaction(c.Request().Context(), nil, func(tx *sqlx.Tx) error {
		ctx := c.Request().Context()
		var execErr error
		switch {
		case req.DisplayName != nil && req.Bio != nil:
			_, execErr = tx.ExecContext(ctx, `
				INSERT INTO qa_profiles (traq_id, display_name, bio) VALUES (?, ?, ?) AS new_row
				ON DUPLICATE KEY UPDATE display_name = new_row.display_name, bio = new_row.bio`,
				me.traqID, *req.DisplayName, *req.Bio)
		case req.DisplayName != nil:
			_, execErr = tx.ExecContext(ctx, `
				INSERT INTO qa_profiles (traq_id, display_name, bio) VALUES (?, ?, '') AS new_row
				ON DUPLICATE KEY UPDATE display_name = new_row.display_name`,
				me.traqID, *req.DisplayName)
		default:
			_, execErr = tx.ExecContext(ctx, `
				INSERT INTO qa_profiles (traq_id, display_name, bio) VALUES (?, ?, ?) AS new_row
				ON DUPLICATE KEY UPDATE bio = new_row.bio`,
				me.traqID, me.traqID, *req.Bio)
		}
		if execErr != nil {
			return execErr
		}
		var err error
		updated, err = getProfile(ctx, tx, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, updated)
}
