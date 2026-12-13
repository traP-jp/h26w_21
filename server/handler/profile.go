package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
)

// GetMe は GET /api/me。表示名を設定するまでは traQ ID を表示名として返す。
func (h *Handler) GetMe(c echo.Context) error {
	me := currentMember(c)
	var name string
	err := h.db.GetContext(c.Request().Context(), &name,
		`SELECT display_name FROM qa_profiles WHERE traq_id = ?`, me.traqID)
	if errors.Is(err, sql.ErrNoRows) {
		name = me.traqID
	} else if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, MemberProfile{DisplayName: name, TraqID: me.traqID})
}

type updateMeRequest struct {
	DisplayName *string `json:"displayName"`
}

// UpdateMe は PATCH /api/me。過去の質問と回答の表示名も、読み出し時に新しい名前になる。
func (h *Handler) UpdateMe(c echo.Context) error {
	var req updateMeRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.DisplayName == nil {
		return badRequest("displayName is required")
	}
	if err := checkText("displayName", *req.DisplayName, maxDisplayNameLength); err != nil {
		return err
	}

	me := currentMember(c)
	_, err := h.db.ExecContext(c.Request().Context(), `
		INSERT INTO qa_profiles (traq_id, display_name) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE display_name = VALUES(display_name)`, me.traqID, *req.DisplayName)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, MemberProfile{DisplayName: *req.DisplayName, TraqID: me.traqID})
}
