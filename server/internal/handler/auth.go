package handler

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/cp-20/web-mini-template/server/internal/middleware/authx"
)

type member struct {
	traqID  string
	isAdmin bool
}

const memberKey = "member"

// requireMember は、authx が読み取った traQ ID が部員として登録されているか確認し、
// 後続のハンドラーが currentMember で取り出せるように echo.Context に保存する。
func (h *Handler) requireMember(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, ok := authx.UserFromContext(c)
		if !ok || !h.members[id] {
			return echo.NewHTTPError(http.StatusUnauthorized, "A configured development member is required")
		}
		c.Set(memberKey, member{traqID: id, isAdmin: h.admins[id]})
		return next(c)
	}
}

func currentMember(c echo.Context) member {
	return c.Get(memberKey).(member)
}

var traqIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// ParseTraqIDs はカンマ区切りの traQ ID を読み取る。name はエラーメッセージに使う環境変数名。
func ParseTraqIDs(name, raw string) (map[string]bool, error) {
	ids := make(map[string]bool)
	if strings.TrimSpace(raw) == "" {
		return ids, nil
	}
	for _, value := range strings.Split(raw, ",") {
		id := strings.TrimSpace(value)
		if !traqIDPattern.MatchString(id) {
			return nil, fmt.Errorf("%s must contain comma-separated traQ IDs", name)
		}
		ids[id] = true
	}
	return ids, nil
}
