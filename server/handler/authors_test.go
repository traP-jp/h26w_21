package handler_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestListAuthorsValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	apiRequest(t, e, http.MethodGet, "/api/authors?query=a", "", "", http.StatusUnauthorized)
	for _, query := range []string{
		"", "limit=5", "query=", "query=%20%E3%80%80", "query=" + strings.Repeat("a", 33), "query=%FF",
		"query=a&query=b", "query=a&limit=", "query=a&limit=0", "query=a&limit=51",
		"query=a&limit=abc", "query=a&limit=1&limit=2", "query=a&limit=%ZZ",
	} {
		path := "/api/authors"
		if query != "" {
			path += "?" + query
		}
		apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusBadRequest)
	}
}

func TestListAuthorsWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)

	qAlice := postQuestion(t, e, "alice", `{"title":"q1","body":"b","category":"programming"}`)
	postQuestion(t, e, "alice", `{"title":"q2","body":"b","category":"programming"}`)
	// クローズ済み質問の質問者も含む
	postQuestion(t, e, "alice2", `{"title":"q3","body":"b","category":"programming"}`)
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/close", qAlice.ID), "alice", "", http.StatusOK)
	// 回答のみの部員は含めない
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", qAlice.ID), "answer_only_ali", `{"body":"ans"}`, http.StatusCreated)

	// 表示名が同じでも ID ごとに区別され、ID の Unicode コードポイント昇順で返る
	apiRequest(t, e, http.MethodPatch, "/api/me", "alice", `{"displayName":"Alice","bio":"UniqueBioKeyword"}`, http.StatusOK)
	apiRequest(t, e, http.MethodPatch, "/api/me", "alice2", `{"displayName":"Alice"}`, http.StatusOK)
	apiRequest(t, e, http.MethodPatch, "/api/me", "answer_only_ali", `{"displayName":"Alice"}`, http.StatusOK)

	got := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query="+url.QueryEscape(" ALI "), bob, "", http.StatusOK))
	want := []handler.MemberProfile{
		{TraqID: "alice", DisplayName: "Alice"},
		{TraqID: "alice2", DisplayName: "Alice"},
	}
	if !slices.Equal(got.Items, want) {
		t.Fatalf("authors query=ALI = %+v, want %+v", got.Items, want)
	}

	// bio は入力補完の照合対象外
	bioSearch := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query=UniqueBioKeyword", bob, "", http.StatusOK))
	if bioSearch.Items == nil || len(bioSearch.Items) != 0 {
		t.Fatalf("authors query=UniqueBioKeyword = %+v, want empty", bioSearch.Items)
	}

	// 表示名変更後の反映と濁点区別・ワイルドカードエスケープ
	postQuestion(t, e, "user_01", `{"title":"q4","body":"b","category":"programming"}`)
	apiRequest(t, e, http.MethodPatch, "/api/me", "user_01", `{"displayName":"パス_100%!"}`, http.StatusOK)
	postQuestion(t, e, "user_02", `{"title":"q5","body":"b","category":"programming"}`)
	apiRequest(t, e, http.MethodPatch, "/api/me", "user_02", `{"displayName":"バス_100%!"}`, http.StatusOK)

	dakuten := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query="+url.QueryEscape("パス_100%!"), bob, "", http.StatusOK))
	if !slices.Equal(dakuten.Items, []handler.MemberProfile{{TraqID: "user_01", DisplayName: "パス_100%!"}}) {
		t.Fatalf("authors dakuten/wildcard = %+v", dakuten.Items)
	}
	kana := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query="+url.QueryEscape("ぱす_100%!"), bob, "", http.StatusOK))
	if !slices.Equal(kana.Items, []handler.MemberProfile{{TraqID: "user_01", DisplayName: "パス_100%!"}}) {
		t.Fatalf("authors kana/wildcard = %+v", kana.Items)
	}
	halfKana := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query="+url.QueryEscape("ﾊﾟｽ_100%!"), bob, "", http.StatusOK))
	if !slices.Equal(halfKana.Items, []handler.MemberProfile{{TraqID: "user_01", DisplayName: "パス_100%!"}}) {
		t.Fatalf("authors half-width kana = %+v", halfKana.Items)
	}

	// 先頭の @ は自動除去しない（該当なし 200 空配列）
	atSign := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query="+url.QueryEscape("@alice"), bob, "", http.StatusOK))
	if atSign.Items == nil || len(atSign.Items) != 0 {
		t.Fatalf("authors query=@alice = %+v", atSign.Items)
	}

	// 既定 limit=10 と limit 指定
	for i := 0; i < 12; i++ {
		postQuestion(t, e, fmt.Sprintf("bulk_%02d", i), `{"title":"q","body":"b","category":"programming"}`)
	}
	bulkDefault := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query=bulk_", bob, "", http.StatusOK))
	if len(bulkDefault.Items) != 10 {
		t.Fatalf("default limit got %d, want 10", len(bulkDefault.Items))
	}
	bulkLimited := decodeResponse[handler.AuthorList](t, apiRequest(t, e, http.MethodGet, "/api/authors?query=bulk_&limit=5", bob, "", http.StatusOK))
	if len(bulkLimited.Items) != 5 {
		t.Fatalf("limit=5 got %d, want 5", len(bulkLimited.Items))
	}
}
