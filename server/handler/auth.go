package handler

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/labstack/echo/v4"
)

// HeaderForwardedUser は、前段のプロキシ（本番は NeoShowcase、開発は Vite）が
// ログイン済みの traQ ID を入れるヘッダー。
const HeaderForwardedUser = "X-Forwarded-User"

type member struct {
	traqID  string
	isAdmin bool
}

const memberKey = "member"

var traqIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// RequireMember は、X-Forwarded-User の traQ ID を部員として扱い、
// 後続のハンドラーが currentMember で取り出せるように echo.Context に保存する。
// ヘッダーがない、または traQ ID の形式でなければ 401 を返す。
//
// ヘッダーの値はそのまま信用する。アプリには、利用者が付けたヘッダーを
// ログイン済みの ID で上書きするプロキシを通してだけ届くようにする。
func (h *Handler) RequireMember(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Request().Header.Get(HeaderForwardedUser)
		if !traqIDPattern.MatchString(id) {
			return echo.NewHTTPError(http.StatusUnauthorized, HeaderForwardedUser+" must contain a traQ ID")
		}
		c.Set(memberKey, member{traqID: id, isAdmin: h.admins[id]})
		return next(c)
	}
}

func currentMember(c echo.Context) member {
	return c.Get(memberKey).(member)
}

// ParseTraqIDs はカンマ区切りの traQ ID を読み取る。name はエラーメッセージに使う環境変数名。
func ParseTraqIDs(name, raw string) (map[string]bool, error) {
	ids := make(map[string]bool)
	if strings.TrimSpace(raw) == "" {
		return ids, nil
	}
	for value := range strings.SplitSeq(raw, ",") {
		id := strings.TrimSpace(value)
		if !traqIDPattern.MatchString(id) {
			return nil, fmt.Errorf("%s must contain comma-separated traQ IDs", name)
		}
		ids[id] = true
	}
	return ids, nil
}
