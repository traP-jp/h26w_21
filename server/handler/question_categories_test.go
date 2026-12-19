package handler_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestQuestionCategoriesWithMySQL(t *testing.T) {
	t.Run("create requires a valid category", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		apiRequest(t, e, http.MethodPost, "/api/questions", "", `{"title":"質問","body":"本文","category":"programming"}`, http.StatusUnauthorized)
		apiRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"本文"}`, http.StatusBadRequest)
		for _, value := range []string{`null`, `1`, `""`, `"all"`, `"Creation"`, `"programming "`, `"others"`, `"SysAd"`, `"traP"`, `"日常"`} {
			payload := `{"title":"質問","body":"本文","category":` + value + `}`
			apiRequest(t, e, http.MethodPost, "/api/questions", alice, payload, http.StatusBadRequest)
		}
		for _, category := range []string{"creation", "programming", "study", "life", "relationship", "other"} {
			created := createCategorizedQuestion(t, e, category)
			if created.Category != category {
				t.Fatalf("created category = %q, want %q", created.Category, category)
			}
		}
	})

	t.Run("filter before counting and paginating", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		first := createCategorizedQuestion(t, e, "programming")
		second := createCategorizedQuestion(t, e, "programming")
		third := createCategorizedQuestion(t, e, "other")
		categories := map[int32]string{first.ID: "programming", second.ID: "programming", third.ID: "other"}
		assertInterest(t, e, http.MethodPost, first.ID, bob, 2)
		assertInterest(t, e, http.MethodPost, third.ID, alice, 1)
		assertInterest(t, e, http.MethodPost, third.ID, bob, 2)
		for _, query := range []string{"category=", "category=others", "category=Programming", "category=SysAd", "category=日常", "category=programming&category=programming"} {
			apiRequest(t, e, http.MethodGet, "/api/questions?"+query, alice, "", http.StatusBadRequest)
		}
		for _, test := range []struct {
			query string
			count int32
			ids   []int32
		}{
			{query: "", count: 3, ids: []int32{third.ID, second.ID, first.ID}},
			{query: "?category=all", count: 3, ids: []int32{third.ID, second.ID, first.ID}},
			{query: "?category=programming&pageSize=1", count: 2, ids: []int32{second.ID}},
			{query: "?category=programming&pageSize=1&page=2", count: 2, ids: []int32{first.ID}},
			{query: "?category=programming&pageSize=1&page=3", count: 2},
			{query: "?category=programming&sort=interest", count: 2, ids: []int32{first.ID, second.ID}},
			{query: "?category=other", count: 1, ids: []int32{third.ID}},
			{query: "?category=study", count: 0},
		} {
			response := apiRequest(t, e, http.MethodGet, "/api/questions"+test.query, alice, "", http.StatusOK)
			page := decodeResponse[handler.QuestionPage](t, response)
			var ids []int32
			for _, item := range page.Items {
				if item.Category != categories[item.ID] {
					t.Fatalf("listed category = %q, want %q for question %d", item.Category, categories[item.ID], item.ID)
				}
				ids = append(ids, item.ID)
			}
			if page.Items == nil || page.Total != test.count || !slices.Equal(ids, test.ids) {
				t.Fatalf("page %q = %s, want total %d and IDs %v", test.query, response.Body, test.count, test.ids)
			}
		}
	})

	t.Run("only the author can update a category and lastActivityAt stays unchanged", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		created := createCategorizedQuestion(t, e, "creation")
		path := fmt.Sprintf("/api/questions/%d", created.ID)
		change := `{"category":"life"}`
		apiRequest(t, e, http.MethodPatch, path, "", change, http.StatusUnauthorized)
		for _, member := range []string{bob, carol} {
			apiRequest(t, e, http.MethodPatch, path, member, change, http.StatusForbidden)
		}
		apiRequest(t, e, http.MethodPatch, "/api/questions/2147483647", alice, change, http.StatusNotFound)
		for _, value := range []string{`null`, `1`, `""`, `"all"`, `"Life"`, `"SysAd"`, `"日常"`} {
			apiRequest(t, e, http.MethodPatch, path, alice, `{"category":`+value+`}`, http.StatusBadRequest)
		}
		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
		updated := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, path, alice, change, http.StatusOK))
		repeated := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, path, alice, change, http.StatusOK))
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, bob, "", http.StatusOK))
		if closed.Category != "creation" || updated.Category != "life" || updated.Status != "closed" ||
			updated.Title != created.Title || updated.Body != created.Body ||
			updated.UpdatedAt <= closed.UpdatedAt || updated.LastActivityAt != created.LastActivityAt ||
			repeated.UpdatedAt != updated.UpdatedAt || repeated.LastActivityAt != updated.LastActivityAt ||
			detail.Category != "life" {
			t.Fatalf("close = %+v, update = %+v, repeated = %+v, detail = %+v", closed, updated, repeated, detail)
		}
	})
}

func createCategorizedQuestion(t *testing.T, e *echo.Echo, category string) handler.Question {
	t.Helper()
	payload := fmt.Sprintf(`{"title":"質問","body":"本文","category":%q}`, category)
	return postQuestion(t, e, alice, payload)
}
