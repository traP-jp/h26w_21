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

func TestQuestionTagsValidationAndLifecycle(t *testing.T) {
	t.Run("request validation without DB", func(t *testing.T) {
		t.Parallel()
		e := testRouter(nil)
		apiRequest(t, e, http.MethodGet, "/api/tags", "", "", http.StatusUnauthorized)
		apiRequest(t, e, http.MethodPut, "/api/questions/1/tags", "", `{"tags":[]}`, http.StatusUnauthorized)
		apiRequest(t, e, http.MethodPut, "/api/questions/0/tags", alice, `{"tags":[]}`, http.StatusBadRequest)

		for _, query := range []string{
			"query=", "query=%20%E3%80%80", "query=" + strings.Repeat("a", 33), "query=a&query=b", "query=%FF",
			"limit=", "limit=0", "limit=51", "limit=abc", "limit=1&limit=2", "limit=%ZZ",
		} {
			apiRequest(t, e, http.MethodGet, "/api/tags?"+query, alice, "", http.StatusBadRequest)
		}

		for _, body := range []string{
			``, `{}`, `null`, `{"tags":null}`, `{"tags":[null]}`, `{"tags":"Vue"}`, `{"tags":[],"extra":1}`, `{"TAGS":[]}`,
			`{"tags":[""]}`, `{"tags":[" "]}`, `{"tags":["#Vue"]}`, `{"tags":[" Vue"]}`, `{"tags":["Vue "]}`,
			`{"tags":["\u3000Vue"]}`, `{"tags":["Vue\n3"]}`, `{"tags":["Vue\r3"]}`,
			`{"tags":["Vue\u00853"]}`, `{"tags":["Vue\u20283"]}`, `{"tags":["Vue\u20293"]}`,
			`{"tags":["` + strings.Repeat("あ", 33) + `"]}`,
			`{"tags":["Vue","Vue"]}`,
		} {
			apiRequest(t, e, http.MethodPut, "/api/questions/1/tags", alice, body, http.StatusBadRequest)
		}

		var tooMany []string
		for i := 0; i < 51; i++ {
			tooMany = append(tooMany, fmt.Sprintf("%q", fmt.Sprintf("tag-%02d", i)))
		}
		apiRequest(t, e, http.MethodPut, "/api/questions/1/tags", alice, `{"tags":[`+strings.Join(tooMany, ",")+`]}`, http.StatusBadRequest)
		apiRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"本文","category":"programming","tags":["`+strings.Repeat("あ", 33)+`"]}`, http.StatusBadRequest)
		apiRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"本文","category":"programming","tags":null}`, http.StatusBadRequest)
	})

	t.Run("create and replace tags preserving order and timestamps", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		apiRequest(t, e, http.MethodPut, "/api/questions/2147483647/tags", alice, `{"tags":[]}`, http.StatusNotFound)

		// 32文字・途中空白・大文字小文字区別・50件上限の確認
		tag32 := strings.Repeat("あ", 32)
		created := postQuestion(t, e, alice, fmt.Sprintf(`{"title":"タグ付き質問","body":"本文","category":"programming","tags":["Vue","vue","Vue 3",%q]}`, tag32))
		wantTags := []string{"Vue", "vue", "Vue 3", tag32}
		if !slices.Equal(created.Tags, wantTags) {
			t.Fatalf("created tags = %v, want %v", created.Tags, wantTags)
		}

		var fiftyTags []string
		for i := 0; i < 50; i++ {
			fiftyTags = append(fiftyTags, fmt.Sprintf("t%02d", i))
		}
		fiftyJSON := `"` + strings.Join(fiftyTags, `","`) + `"`
		maxTagged := postQuestion(t, e, alice, `{"title":"50タグ","body":"本文","category":"programming","tags":[`+fiftyJSON+`]}`)
		if !slices.Equal(maxTagged.Tags, fiftyTags) {
			t.Fatalf("50 tags = %v", maxTagged.Tags)
		}

		// クローズ後も質問者以外の部員がタグを編集でき、順序変更のみで updatedAt が更新され lastActivityAt は維持される。
		path := fmt.Sprintf("/api/questions/%d", created.ID)
		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))

		reordered := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, path+"/tags", bob, `{"tags":["vue","Vue"]}`, http.StatusOK))
		if !slices.Equal(reordered.Tags, []string{"vue", "Vue"}) || reordered.UpdatedAt <= closed.UpdatedAt || reordered.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("reordered = %+v, closed = %+v", reordered, closed)
		}
		// 順序のみ入れ替え
		swapped := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, path+"/tags", carol, `{"tags":["Vue","vue"]}`, http.StatusOK))
		if !slices.Equal(swapped.Tags, []string{"Vue", "vue"}) || swapped.UpdatedAt <= reordered.UpdatedAt || swapped.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("swapped = %+v, reordered = %+v", swapped, reordered)
		}
		// 同一配列の再送では updatedAt も lastActivityAt も変わらない
		repeated := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, path+"/tags", bob, `{"tags":["Vue","vue"]}`, http.StatusOK))
		if repeated.UpdatedAt != swapped.UpdatedAt || repeated.LastActivityAt != swapped.LastActivityAt {
			t.Fatalf("repeated = %+v, swapped = %+v", repeated, swapped)
		}
		// 空配列で全解除
		cleared := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, path+"/tags", bob, `{"tags":[]}`, http.StatusOK))
		if cleared.Tags == nil || len(cleared.Tags) != 0 || cleared.UpdatedAt <= repeated.UpdatedAt || cleared.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("cleared = %+v", cleared)
		}
		// 空配列をさらに再送しても updatedAt は変わらない
		clearedAgain := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, path+"/tags", bob, `{"tags":[]}`, http.StatusOK))
		if clearedAgain.UpdatedAt != cleared.UpdatedAt || clearedAgain.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("cleared again = %+v, cleared = %+v", clearedAgain, cleared)
		}
	})
}

func TestListTagsWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)

	empty := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags", alice, "", http.StatusOK))
	if empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("initial tags = %+v", empty)
	}

	q1 := postQuestion(t, e, alice, `{"title":"q1","body":"b","category":"programming","tags":["vue","Vue","Vuetify","Z","a","a\tb","パス","バス","Vue 3","100%_!tag","一時タグ"]}`)
	postQuestion(t, e, bob, `{"title":"q2","body":"b","category":"programming","tags":["Vue","Go","Ｖｕｅ"]}`)

	// 外されたタグは一覧から消える
	apiRequest(t, e, http.MethodPut, fmt.Sprintf("/api/questions/%d/tags", q1.ID), bob, `{"tags":["vue","Vue","Vuetify","Z","a","a\tb","パス","バス","Vue 3","100%_!tag"]}`, http.StatusOK)

	// 引数なしでは厳密な Unicode コードポイント昇順（"a" < "a\tb" を含む）
	all := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags", alice, "", http.StatusOK))
	wantAll := []string{"100%_!tag", "Go", "Vue", "Vue 3", "Vuetify", "Z", "a", "a\tb", "vue", "バス", "パス", "Ｖｕｅ"}
	if !slices.Equal(all.Items, wantAll) {
		t.Fatalf("all tags = %v, want %v", all.Items, wantAll)
	}

	// limit のみ
	limited := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?limit=3", alice, "", http.StatusOK))
	if !slices.Equal(limited.Items, []string{"100%_!tag", "Go", "Vue"}) {
		t.Fatalf("limited tags = %v", limited.Items)
	}

	// query 補完: 前後空白トリム、大文字小文字無視、全角半角揺れ、元の表記維持・コードポイント昇順
	vue := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape(" vu "), alice, "", http.StatusOK))
	if !slices.Equal(vue.Items, []string{"Vue", "Vue 3", "Vuetify", "vue", "Ｖｕｅ"}) {
		t.Fatalf("query=vu tags = %v", vue.Items)
	}

	// 途中空白で分割しない
	vue3 := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape("vue 3"), alice, "", http.StatusOK))
	if !slices.Equal(vue3.Items, []string{"Vue 3"}) {
		t.Fatalf("query='vue 3' tags = %v", vue3.Items)
	}

	// 先頭の # は除去しない（200 空配列）
	hash := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape("#Vue"), alice, "", http.StatusOK))
	if hash.Items == nil || len(hash.Items) != 0 {
		t.Fatalf("query=#Vue tags = %v", hash.Items)
	}

	// 濁点区別・ひらがな/カタカナ・半角カタカナ濁点同一視
	dakuten := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape("パス"), alice, "", http.StatusOK))
	if !slices.Equal(dakuten.Items, []string{"パス"}) {
		t.Fatalf("query=パス tags = %v", dakuten.Items)
	}
	kana := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape("ぱす"), alice, "", http.StatusOK))
	if !slices.Equal(kana.Items, []string{"パス"}) {
		t.Fatalf("query=ぱす tags = %v", kana.Items)
	}
	halfKana := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape("ﾊﾟｽ"), alice, "", http.StatusOK))
	if !slices.Equal(halfKana.Items, []string{"パス"}) {
		t.Fatalf("query=ﾊﾟｽ tags = %v", halfKana.Items)
	}

	// LIKE ワイルドカード文字のリテラル検索
	wildcard := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query="+url.QueryEscape("%_!"), alice, "", http.StatusOK))
	if !slices.Equal(wildcard.Items, []string{"100%_!tag"}) {
		t.Fatalf("query=%%_! tags = %v", wildcard.Items)
	}

	// query 指定時のデフォルト limit=10 の確認
	var twelve []string
	for i := 0; i < 12; i++ {
		twelve = append(twelve, fmt.Sprintf("%q", fmt.Sprintf("bulk-%02d", i)))
	}
	postQuestion(t, e, alice, `{"title":"bulk","body":"b","category":"programming","tags":[`+strings.Join(twelve, ",")+`]}`)
	bulkDefault := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query=bulk-", alice, "", http.StatusOK))
	if len(bulkDefault.Items) != 10 {
		t.Fatalf("default query limit = %d, want 10", len(bulkDefault.Items))
	}
	bulkAll := decodeResponse[handler.TagList](t, apiRequest(t, e, http.MethodGet, "/api/tags?query=bulk-&limit=50", alice, "", http.StatusOK))
	if len(bulkAll.Items) != 12 {
		t.Fatalf("explicit limit=50 got %d, want 12", len(bulkAll.Items))
	}
}
