package handler_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestQuestionInterestsWithMySQL(t *testing.T) {
	t.Run("idempotent writes and persistence", func(t *testing.T) {
		db, dsn := startTestDatabase(t)
		e := testRouter(db)
		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			apiRequest(t, e, method, "/api/questions/2147483647/interest", alice, "", http.StatusNotFound)
		}
		question := postQuestion(t, e, alice, `{"title":"閉じた質問","body":"本文","category":"日常"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)
		closed := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"closed"}`, http.StatusOK))
		counts := make(chan int32, 2)
		t.Run("concurrent adds", func(t *testing.T) {
			for _, member := range []string{alice, bob} {
				t.Run(member, func(t *testing.T) {
					t.Parallel()
					got := decodeResponse[handler.QuestionInterest](t, apiRequest(t, e, http.MethodPost, path+"/interest", member, "", http.StatusOK))
					if got.ID != question.ID || !got.Interested {
						t.Fatalf("added interest = %+v", got)
					}
					counts <- got.InterestCount
				})
			}
		})
		close(counts)
		observed := make(map[int32]bool)
		for count := range counts {
			observed[count] = true
		}
		if !observed[1] || !observed[2] {
			t.Fatalf("concurrent response counts = %v, want 1 and 2", observed)
		}
		assertInterest(t, e, http.MethodPost, question.ID, bob, 2)
		assertInterest(t, e, http.MethodDelete, question.ID, alice, 1)
		assertInterest(t, e, http.MethodDelete, question.ID, alice, 1)

		restarted := testRouter(connectTestDatabase(t, dsn))
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, bob, "", http.StatusOK))
		if !detail.Interested || detail.InterestCount != 1 || detail.UpdatedAt != closed.UpdatedAt {
			t.Fatalf("persisted question interest = %+v", detail)
		}
		otherView := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, admin, "", http.StatusOK))
		if otherView.Interested || otherView.InterestCount != 1 {
			t.Fatalf("question interest as another viewer = %+v", otherView)
		}
	})

	t.Run("member list visibility and display names", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		apiRequest(t, e, http.MethodGet, "/api/questions/2147483647/interested-members", alice, "", http.StatusNotFound)
		question := postQuestion(t, e, alice, `{"title":"部員一覧の質問","body":"本文","category":"日常"}`)
		path := fmt.Sprintf("/api/questions/%d/interested-members", question.ID)
		const viewer = "mock-carol"
		empty := decodeResponse[handler.InterestedMembers](t, apiRequest(t, e, http.MethodGet, path, viewer, "", http.StatusOK))
		if empty.Items == nil || len(empty.Items) != 0 {
			t.Fatalf("initial interested members = %+v", empty.Items)
		}

		assertInterest(t, e, http.MethodPost, question.ID, bob, 1)
		assertInterest(t, e, http.MethodPost, question.ID, alice, 2)
		want := []handler.MemberProfile{{TraqID: alice, DisplayName: alice}, {TraqID: bob, DisplayName: bob}}
		for _, member := range []string{alice, bob, viewer, admin} {
			members := decodeResponse[handler.InterestedMembers](t, apiRequest(t, e, http.MethodGet, path, member, "", http.StatusOK))
			if !slices.Equal(members.Items, want) {
				t.Fatalf("interested members as %s = %+v, want %+v", member, members.Items, want)
			}
		}
		apiRequest(t, e, http.MethodPatch, "/api/me", bob, `{"displayName":"新しい表示名"}`, http.StatusOK)
		want[1].DisplayName = "新しい表示名"
		members := decodeResponse[handler.InterestedMembers](t, apiRequest(t, e, http.MethodGet, path, viewer, "", http.StatusOK))
		if !slices.Equal(members.Items, want) {
			t.Fatalf("interested members after renaming = %+v, want %+v", members.Items, want)
		}
	})
}

func TestQuestionInterestSortWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)
	older := postQuestion(t, e, alice, `{"title":"最初の質問","body":"本文","category":"日常"}`)
	latest := postQuestion(t, e, bob, `{"title":"新しい質問","body":"本文","category":"日常"}`)
	assertInterest(t, e, http.MethodPost, older.ID, alice, 1)
	assertInterest(t, e, http.MethodPost, older.ID, bob, 2)
	assertInterest(t, e, http.MethodPost, latest.ID, bob, 1)

	page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?sort=interest&pageSize=1", bob, "", http.StatusOK))
	if len(page.Items) != 1 || page.Items[0].ID != older.ID || !page.Items[0].Interested || page.Items[0].InterestCount != 2 {
		t.Fatalf("first interest page = %+v", page)
	}
	assertInterest(t, e, http.MethodDelete, older.ID, alice, 1)
	tied := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?sort=interest", alice, "", http.StatusOK))
	if len(tied.Items) != 2 || tied.Items[0].ID != latest.ID || tied.Items[0].Interested || tied.Items[1].Interested {
		t.Fatalf("tied interest sort = %+v", tied)
	}
	assertInterest(t, e, http.MethodDelete, latest.ID, bob, 0)
	for _, path := range []string{"/api/questions", "/api/questions?sort=newest"} {
		newest := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
		if len(newest.Items) != 2 || newest.Items[0].ID != latest.ID || newest.Items[1].InterestCount != 1 {
			t.Fatalf("%s newest sort = %+v", path, newest)
		}
	}
}

func assertInterest(t *testing.T, e *echo.Echo, method string, questionID int32, member string, count int32) {
	t.Helper()
	path := fmt.Sprintf("/api/questions/%d/interest", questionID)
	got := decodeResponse[handler.QuestionInterest](t, apiRequest(t, e, method, path, member, "", http.StatusOK))
	want := handler.QuestionInterest{ID: questionID, Interested: method == http.MethodPost, InterestCount: count}
	if got != want {
		t.Fatalf("%s %s as %s returned %+v, want %+v", method, path, member, got, want)
	}
}
