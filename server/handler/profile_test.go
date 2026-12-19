package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestProfileWithMySQL(t *testing.T) {
	t.Run("初期プロフィール取得", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		me := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/me", alice, "", http.StatusOK))
		wantMe := handler.MemberProfileDetail{TraqID: alice, DisplayName: alice, Bio: ""}
		if me != wantMe {
			t.Fatalf("GET /api/me = %+v, want %+v", me, wantMe)
		}

		// 未登録の有効な traqId でも初期値で 200 を返す
		other := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/members/unregistered_user-1", alice, "", http.StatusOK))
		wantOther := handler.MemberProfileDetail{TraqID: "unregistered_user-1", DisplayName: "unregistered_user-1", Bio: ""}
		if other != wantOther {
			t.Fatalf("GET /api/members/unregistered_user-1 = %+v, want %+v", other, wantOther)
		}
	})

	t.Run("部分更新とクリア・境界値", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		// 未登録状態から bio のみ更新すると displayName は初期値 traqId のまま保存される
		bioOnly := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"bio":"SysAd 班です。\n**Go** と Docker が好きです。"}`, http.StatusOK))
		want := handler.MemberProfileDetail{TraqID: alice, DisplayName: alice, Bio: "SysAd 班です。\n**Go** と Docker が好きです。"}
		if bioOnly != want {
			t.Fatalf("bio-only update = %+v, want %+v", bioOnly, want)
		}

		// 未登録状態から displayName のみ更新すると bio は空文字列のまま保存される
		bobNameOnly := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", bob, `{"displayName":"Bob"}`, http.StatusOK))
		wantBob := handler.MemberProfileDetail{TraqID: bob, DisplayName: "Bob", Bio: ""}
		if bobNameOnly != wantBob {
			t.Fatalf("bob displayName-only update = %+v, want %+v", bobNameOnly, wantBob)
		}

		// displayName のみ更新すると既存の bio を維持する
		nameOnly := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"Alice"}`, http.StatusOK))
		want.DisplayName = "Alice"
		if nameOnly != want {
			t.Fatalf("displayName-only update = %+v, want %+v", nameOnly, want)
		}

		// 空白のみの bio もそのまま保存する
		spaces := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"bio":"  \n\t "}`, http.StatusOK))
		want.Bio = "  \n\t "
		if spaces != want {
			t.Fatalf("whitespace-only bio = %+v, want %+v", spaces, want)
		}

		// 1,000 文字（3 バイト文字と 4 バイト絵文字を含む）の境界値と両方同時更新
		maxBio := strings.Repeat("あ", 999) + "😀"
		payload, err := json.Marshal(map[string]string{"displayName": "Alice2", "bio": maxBio})
		if err != nil {
			t.Fatal(err)
		}
		both := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, string(payload), http.StatusOK))
		want = handler.MemberProfileDetail{TraqID: alice, DisplayName: "Alice2", Bio: maxBio}
		if both != want {
			t.Fatalf("both update = %+v, want %+v", both, want)
		}

		// 空文字列で bio をクリアできる
		cleared := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"bio":""}`, http.StatusOK))
		want.Bio = ""
		if cleared != want {
			t.Fatalf("clear bio = %+v, want %+v", cleared, want)
		}

		// GET /api/me と GET /api/members/:traqId（本人・他人）で同じ内容が取得できる
		gotMe := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/me", alice, "", http.StatusOK))
		gotSelf := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/members/"+alice, alice, "", http.StatusOK))
		gotMember := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/members/"+alice, bob, "", http.StatusOK))
		if gotMe != want || gotSelf != want || gotMember != want {
			t.Fatalf("getMe=%+v, getSelf=%+v, getMember=%+v, want %+v", gotMe, gotSelf, gotMember, want)
		}
	})

	t.Run("過去の質問・回答と一覧への反映", func(t *testing.T) {
		db, dsn := startTestDatabase(t)
		e := testRouter(db)

		question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)
		apiRequest(t, e, http.MethodPost, path+"/answers", alice, `{"body":"回答"}`, http.StatusCreated)

		updated := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"更新した名前","bio":"自己紹介です"}`, http.StatusOK))
		if updated != (handler.MemberProfileDetail{TraqID: alice, DisplayName: "更新した名前", Bio: "自己紹介です"}) {
			t.Fatalf("updated profile = %+v", updated)
		}

		restarted := testRouter(connectTestDatabase(t, dsn))
		wantAuthor := handler.MemberProfile{TraqID: alice, DisplayName: "更新した名前"}
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, bob, "", http.StatusOK))
		if detail.Author != wantAuthor || len(detail.Answers) != 1 || detail.Answers[0].Author != wantAuthor {
			t.Fatalf("profiles after update in detail = %+v", detail)
		}
		list := decodeResponse[handler.QuestionPage](t, apiRequest(t, restarted, http.MethodGet, "/api/questions", bob, "", http.StatusOK))
		if len(list.Items) != 1 || list.Items[0].Author != wantAuthor {
			t.Fatalf("profiles after update in list = %+v", list.Items)
		}
		member := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, restarted, http.MethodGet, "/api/members/"+alice, bob, "", http.StatusOK))
		if member != updated {
			t.Fatalf("GET /api/members/%s after restart = %+v, want %+v", alice, member, updated)
		}
		// bio にのみ含まれる語は質問の全文検索（fullText）の対象外
		bioSearch := decodeResponse[handler.QuestionPage](t, apiRequest(t, restarted, http.MethodGet, "/api/questions?fullText="+url.QueryEscape("自己紹介です"), bob, "", http.StatusOK))
		if bioSearch.Total != 0 || len(bioSearch.Items) != 0 {
			t.Fatalf("fullText search matched bio: %+v", bioSearch)
		}
	})

	t.Run("他部員取得の大文字小文字区別", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		apiRequest(t, e, http.MethodPatch, "/api/me", "Alice", `{"displayName":"Upper Alice","bio":"upper bio"}`, http.StatusOK)

		upper := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/members/Alice", bob, "", http.StatusOK))
		if upper != (handler.MemberProfileDetail{TraqID: "Alice", DisplayName: "Upper Alice", Bio: "upper bio"}) {
			t.Fatalf("GET /api/members/Alice = %+v", upper)
		}
		lower := decodeResponse[handler.MemberProfileDetail](t, apiRequest(t, e, http.MethodGet, "/api/members/alice", bob, "", http.StatusOK))
		if lower != (handler.MemberProfileDetail{TraqID: "alice", DisplayName: "alice", Bio: ""}) {
			t.Fatalf("GET /api/members/alice = %+v", lower)
		}
	})
}
