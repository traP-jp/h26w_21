package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/cp-20/web-mini-template/server/internal/gen/openapi"
	"github.com/cp-20/web-mini-template/server/internal/middleware/authx"
)

type knowledgeMember struct {
	id      string
	isAdmin bool
}

type knowledgeMemberKey struct{}

func knowledgeMemberFrom(ctx context.Context) knowledgeMember {
	return ctx.Value(knowledgeMemberKey{}).(knowledgeMember)
}

func RegisterKnowledgeAPI(e *echo.Echo, h *Handler, devUsers, adminUsers string) error {
	devMembers, err := parseKnowledgeMembers("QA_DEV_USERS", devUsers)
	if err != nil {
		return err
	}
	admins, err := parseKnowledgeMembers("QA_ADMIN_USERS", adminUsers)
	if err != nil {
		return err
	}
	server, err := openapi.NewServer(h, openapi.WithErrorHandler(knowledgeAPIError))
	if err != nil {
		return err
	}

	handler := echo.WrapHandler(server)
	identity := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set(echo.HeaderCacheControl, "private, no-store")
			id, known := authx.UserFromContext(c)
			if !known || !devMembers[id] {
				return c.JSON(http.StatusUnauthorized, openapi.ApiError{Message: "A configured development member is required"})
			}
			member := knowledgeMember{id: id, isAdmin: admins[id]}
			request := c.Request()
			c.SetRequest(request.WithContext(context.WithValue(request.Context(), knowledgeMemberKey{}, member)))
			return next(c)
		}
	}

	e.Match([]string{http.MethodGet, http.MethodPatch}, "/api/me", handler, identity)
	e.Match([]string{http.MethodGet, http.MethodPost}, "/api/questions", handler, identity)
	e.Match([]string{http.MethodGet, http.MethodPatch}, "/api/questions/:questionId", handler, identity)
	e.PATCH("/api/questions/:questionId/status", handler, identity)
	e.Match([]string{http.MethodPost, http.MethodDelete}, "/api/questions/:questionId/interest", handler, identity)
	e.GET("/api/questions/:questionId/interested-members", handler, identity)
	e.POST("/api/questions/:questionId/answers", handler, identity)
	e.PATCH("/api/answers/:answerId", handler, identity)
	return nil
}

var knowledgeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

func parseKnowledgeMembers(key, raw string) (map[string]bool, error) {
	ids := make(map[string]bool)
	if strings.TrimSpace(raw) == "" {
		return ids, nil
	}
	for value := range strings.SplitSeq(raw, ",") {
		id := strings.TrimSpace(value)
		if !knowledgeIDPattern.MatchString(id) {
			return nil, fmt.Errorf("%s must contain comma-separated traQ IDs", key)
		}
		ids[id] = true
	}
	return ids, nil
}

func knowledgeAPIError(_ context.Context, w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	message := http.StatusText(status)
	var httpError *echo.HTTPError
	var requestError ogenerrors.Error
	switch {
	case errors.As(err, &httpError):
		status = httpError.Code
		message = http.StatusText(status)
		if value, ok := httpError.Message.(string); ok {
			message = value
		}
	case errors.As(err, &requestError):
		status = requestError.Code()
		message = http.StatusText(status)
	default:
		log.Printf("knowledge API %s %s: %v", r.Method, r.URL.Path, err)
	}
	w.Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(openapi.ApiError{Message: message})
}
