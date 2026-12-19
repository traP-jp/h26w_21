package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestQuestionReactionsValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apiRequest(t, e, method, "/api/questions/1/interest", "", "", http.StatusUnauthorized)
		apiRequest(t, e, method, "/api/questions/0/interest", alice, "", http.StatusBadRequest)
		apiRequest(t, e, method, "/api/questions/1/stamps/"+stampALower, "", "", http.StatusUnauthorized)
		apiRequest(t, e, method, "/api/questions/0/stamps/"+stampALower, alice, "", http.StatusBadRequest)
		for _, badStamp := range []string{
			"not-a-uuid",
			"56bc4c0316504c1a8db3879cf11c14be",      // ハイフンなし
			"56bc4c03-1650-4c1a-8db3-879cf11c14b",   // 35文字
			"56bc4c03-1650-4c1a-8db3-879cf11c14bee", // 37文字
			"56bc4c03-1650-4c1a-8db3-879cf11c14bg",  // 非hex
		} {
			apiRequest(t, e, method, "/api/questions/1/stamps/"+badStamp, alice, "", http.StatusBadRequest)
		}
	}
	apiRequest(t, e, http.MethodPost, "/api/questions/1/read", "", "", http.StatusUnauthorized)
	apiRequest(t, e, http.MethodPost, "/api/questions/0/read", alice, "", http.StatusBadRequest)
	apiRequest(t, e, http.MethodGet, "/api/me/interests", "", "", http.StatusUnauthorized)
	for _, query := range []string{"page=", "page=0", "page=-1", "page=abc", "page=1&page=2", "pageSize=", "pageSize=0", "pageSize=101", "pageSize=abc", "pageSize=1&pageSize=2"} {
		apiRequest(t, e, http.MethodGet, "/api/me/interests?"+query, alice, "", http.StatusBadRequest)
	}
}

func TestQuestionInterestsWithMySQL(t *testing.T) {
	t.Run("idempotent writes, stamp independence, and persistence", func(t *testing.T) {
		db, dsn := startTestDatabase(t)
		e := testRouter(db)
		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			apiRequest(t, e, method, "/api/questions/2147483647/interest", alice, "", http.StatusNotFound)
		}
		question := postQuestion(t, e, alice, `{"title":"閉じた質問","body":"本文","category":"programming"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)
		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))

		// スタンプを付けておき、interest の操作でスタンプが変わらないこととレスポンスに含まれることを確認
		apiRequest(t, e, http.MethodPost, path+"/stamps/"+stampALower, carol, "", http.StatusOK)
		// 質問作成時に alice へ自動付与された「気になる」を外してから並行付与を検証する
		assertInterest(t, e, http.MethodDelete, question.ID, alice, 0)

		counts := make(chan int32, 2)
		t.Run("concurrent adds", func(t *testing.T) {
			for _, member := range []string{alice, bob} {
				t.Run(member, func(t *testing.T) {
					t.Parallel()
					got := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, path+"/interest", member, "", http.StatusOK))
					if !got.Interested || len(got.Stamps) != 1 || got.Stamps[0].StampID != stampALower {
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
		if got := assertInterest(t, e, http.MethodPost, question.ID, bob, 2); len(got.Stamps) != 1 {
			t.Fatalf("bob repeat interest stamps = %+v", got)
		}
		if got := assertInterest(t, e, http.MethodDelete, question.ID, alice, 1); len(got.Stamps) != 1 {
			t.Fatalf("alice delete interest stamps = %+v", got)
		}
		if got := assertInterest(t, e, http.MethodDelete, question.ID, alice, 1); len(got.Stamps) != 1 {
			t.Fatalf("alice repeat delete interest stamps = %+v", got)
		}

		restarted := testRouter(connectTestDatabase(t, dsn))
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, bob, "", http.StatusOK))
		if !detail.Interested || detail.InterestCount != 1 || len(detail.Stamps) != 1 || detail.Stamps[0].StampID != stampALower ||
			detail.UpdatedAt != closed.UpdatedAt || detail.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("persisted question reactions = %+v", detail)
		}
		otherView := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, carol, "", http.StatusOK))
		if otherView.Interested || otherView.InterestCount != 1 || len(otherView.Stamps) != 1 || !otherView.Stamps[0].Stamped {
			t.Fatalf("question reactions as another viewer = %+v", otherView)
		}
	})
}

func TestQuestionInterestSortWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)
	older := postQuestion(t, e, alice, `{"title":"最初の質問","body":"本文","category":"programming"}`)
	latest := postQuestion(t, e, bob, `{"title":"新しい質問","body":"本文","category":"programming"}`)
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

func TestQuestionStampsWithMySQL(t *testing.T) {
	t.Run("lifecycle, ordering, normalization, question endpoints, and viewer perspective", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			apiRequest(t, e, method, "/api/questions/2147483647/stamps/"+stampALower, alice, "", http.StatusNotFound)
		}

		q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		if q.Stamps == nil || len(q.Stamps) != 0 {
			t.Fatalf("created question stamps = %+v, want []", q.Stamps)
		}
		qPath := fmt.Sprintf("/api/questions/%d", q.ID)
		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, qPath+"/close", alice, "", http.StatusOK))

		// 「気になる」を付けておき、スタンプ操作で影響しないことと旧 id フィールドが含まれないことを確認
		interestRec := apiRequest(t, e, http.MethodPost, qPath+"/interest", alice, "", http.StatusOK)
		var rawReactions map[string]any
		if err := json.Unmarshal(interestRec.Body.Bytes(), &rawReactions); err != nil {
			t.Fatal(err)
		}
		if _, hasID := rawReactions["id"]; hasID {
			t.Fatalf("QuestionReactions must not contain id: %+v", rawReactions)
		}

		stampAPath := fmt.Sprintf("%s/stamps/%s", qPath, stampAUpper)
		stampALowerPath := fmt.Sprintf("%s/stamps/%s", qPath, stampALower)
		stampBPath := fmt.Sprintf("%s/stamps/%s", qPath, stampBLower)

		// 1人目が stampA (大文字指定 -> 小文字正規化) を2回、2人目も stampA、1人目が stampB を追加
		r1 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampAPath, alice, "", http.StatusOK))
		if !r1.Interested || r1.InterestCount != 1 || len(r1.Stamps) != 1 ||
			r1.Stamps[0].StampID != stampALower || r1.Stamps[0].Count != 1 || !r1.Stamps[0].Stamped {
			t.Fatalf("first stamp = %+v", r1)
		}

		// 同じ部員が再送すると count が増える
		r1Again := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, alice, "", http.StatusOK))
		if r1Again.Stamps[0].Count != 2 || !r1Again.Stamps[0].Stamped {
			t.Fatalf("second stamp by same member = %+v", r1Again)
		}

		r2 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, bob, "", http.StatusOK))
		if r2.Interested || r2.InterestCount != 1 || r2.Stamps[0].Count != 3 || !r2.Stamps[0].Stamped {
			t.Fatalf("second user stamp = %+v", r2)
		}

		rB := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampBPath, alice, "", http.StatusOK))
		if len(rB.Stamps) != 2 || rB.Stamps[0].StampID != stampALower || rB.Stamps[0].Count != 3 ||
			rB.Stamps[1].StampID != stampBLower || rB.Stamps[1].Count != 1 {
			t.Fatalf("multi stamp order = %+v", rB)
		}

		// stampB を付けた後に stampA へ追加付与しても、[stampA, stampB] の並び順を維持する
		rA3 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, alice, "", http.StatusOK))
		if len(rA3.Stamps) != 2 || rA3.Stamps[0].StampID != stampALower || rA3.Stamps[0].Count != 4 ||
			rA3.Stamps[1].StampID != stampBLower || rA3.Stamps[1].Count != 1 {
			t.Fatalf("stamp order after adding to earlier stamp = %+v", rA3)
		}

		// 最初の人が stampA を外すと自分の3回分がすべて消え（大文字指定でも正規化される）、2人目が残っている間は先頭順序を維持
		rDel1 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, stampAPath, alice, "", http.StatusOK))
		if !rDel1.Interested || rDel1.InterestCount != 1 || len(rDel1.Stamps) != 2 ||
			rDel1.Stamps[0].StampID != stampALower || rDel1.Stamps[0].Count != 1 || rDel1.Stamps[0].Stamped ||
			rDel1.Stamps[1].StampID != stampBLower || rDel1.Stamps[1].Count != 1 || !rDel1.Stamps[1].Stamped {
			t.Fatalf("after alice removed stampA = %+v", rDel1)
		}

		// 付けていない人が DELETE しても 200 で変化なし（members を含む）。誰も付けていないスタンプの DELETE も同様。
		rNoop := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, stampALowerPath, carol, "", http.StatusOK))
		if rNoop.Stamps[0].Count != 1 || rNoop.Stamps[0].Stamped || !slices.Equal(rNoop.Stamps[0].Members, rDel1.Stamps[0].Members) {
			t.Fatalf("noop delete = %+v", rNoop)
		}
		rNoopMissing := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, fmt.Sprintf("%s/stamps/00000000-0000-0000-0000-000000000000", qPath), carol, "", http.StatusOK))
		if len(rNoopMissing.Stamps) != 2 || !slices.Equal(rNoopMissing.Stamps[0].Members, rDel1.Stamps[0].Members) {
			t.Fatalf("noop delete missing stamp = %+v", rNoopMissing)
		}

		// GET /api/questions/:id で閲覧者ごとの stamped と日時維持を確認
		detailBob := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		if len(detailBob.Stamps) != 2 || !detailBob.Stamps[0].Stamped ||
			detailBob.Stamps[1].Stamped ||
			detailBob.UpdatedAt != closed.UpdatedAt || detailBob.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("bob detail stamps = %+v", detailBob)
		}

		// PATCH /api/questions/:id, PUT /api/questions/:id/tags, POST /api/questions/:id/close にも stamps が含まれる
		edited := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, qPath, alice, `{"title":"質問・改"}`, http.StatusOK))
		if len(edited.Stamps) != 2 || edited.Stamps[0].Stamped || !edited.Stamps[1].Stamped {
			t.Fatalf("patch question stamps = %+v", edited.Stamps)
		}
		tagged := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, qPath+"/tags", bob, `{"tags":["Go"]}`, http.StatusOK))
		if len(tagged.Stamps) != 2 || !tagged.Stamps[0].Stamped || tagged.Stamps[1].Stamped {
			t.Fatalf("put question tags stamps = %+v", tagged.Stamps)
		}
		reclosed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, qPath+"/close", alice, "", http.StatusOK))
		if len(reclosed.Stamps) != 2 || reclosed.Stamps[0].StampID != stampALower || reclosed.Stamps[1].StampID != stampBLower {
			t.Fatalf("close question stamps = %+v", reclosed.Stamps)
		}

		// GET /api/questions（一覧・全文検索）にも body と閲覧者ごとの stamps が含まれる
		for _, listPath := range []string{"/api/questions", "/api/questions?fullText=%E8%B3%AA%E5%95%8F"} {
			listAlice := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, listPath, alice, "", http.StatusOK))
			if len(listAlice.Items) != 1 || listAlice.Items[0].Body != q.Body ||
				len(listAlice.Items[0].Stamps) != 2 ||
				listAlice.Items[0].Stamps[0].StampID != stampALower || listAlice.Items[0].Stamps[0].Count != 1 || listAlice.Items[0].Stamps[0].Stamped ||
				!slices.Equal(listAlice.Items[0].Stamps[0].Members, rDel1.Stamps[0].Members) ||
				listAlice.Items[0].Stamps[1].StampID != stampBLower || listAlice.Items[0].Stamps[1].Count != 1 || !listAlice.Items[0].Stamps[1].Stamped {
				t.Fatalf("alice %s = %+v", listPath, listAlice)
			}
			listBob := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, listPath, bob, "", http.StatusOK))
			if len(listBob.Items) != 1 || len(listBob.Items[0].Stamps) != 2 ||
				!listBob.Items[0].Stamps[0].Stamped || listBob.Items[0].Stamps[1].Stamped {
				t.Fatalf("bob %s = %+v", listPath, listBob)
			}
		}

		// 全員が stampA を外すと配列から除かれ、付け直すと末尾になる
		rDel2 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, stampALowerPath, bob, "", http.StatusOK))
		if len(rDel2.Stamps) != 1 || rDel2.Stamps[0].StampID != stampBLower {
			t.Fatalf("after all removed stampA = %+v", rDel2)
		}
		rReadd := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, carol, "", http.StatusOK))
		if len(rReadd.Stamps) != 2 || rReadd.Stamps[0].StampID != stampBLower || rReadd.Stamps[1].StampID != stampALower {
			t.Fatalf("after re-add stampA = %+v", rReadd)
		}

		// 単独押下者が複数回押した状態から 1 回の DELETE でスタンプごと消えることも確認
		rReadd2 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, carol, "", http.StatusOK))
		if len(rReadd2.Stamps) != 2 || rReadd2.Stamps[1].Count != 2 {
			t.Fatalf("after carol second stampA = %+v", rReadd2)
		}

		// すべて外すと stamps が [] になり、「気になる」は残る
		apiRequest(t, e, http.MethodDelete, stampBPath, alice, "", http.StatusOK)
		rEmpty := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, stampALowerPath, carol, "", http.StatusOK))
		if rEmpty.InterestCount != 1 || rEmpty.Stamps == nil || len(rEmpty.Stamps) != 0 {
			t.Fatalf("after removing all stamps = %+v", rEmpty)
		}
	})

	t.Run("same timestamp tie-break by stampId and concurrent adds", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)

		// 同時刻を挿入して stampId 昇順のタイブレークを確認
		const (
			s1 = "aaaaaaaa-0000-0000-0000-000000000001"
			s2 = "bbbbbbbb-0000-0000-0000-000000000002"
		)
		if _, err := db.Exec(`INSERT INTO qa_question_stamps (question_id, stamp_id, created_at) VALUES (?, ?, '2026-12-15 01:00:00.000000'), (?, ?, '2026-12-15 01:00:00.000000')`, q.ID, s2, q.ID, s1); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO qa_question_stamp_members (question_id, stamp_id, traq_id) VALUES (?, ?, ?), (?, ?, ?)`, q.ID, s2, alice, q.ID, s1, bob); err != nil {
			t.Fatal(err)
		}
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, fmt.Sprintf("/api/questions/%d", q.ID), alice, "", http.StatusOK))
		var ids []string
		for _, s := range detail.Stamps {
			ids = append(ids, s.StampID)
		}
		if !slices.Equal(ids, []string{s1, s2}) {
			t.Fatalf("same-timestamp stamp order = %v, want [%s %s]", ids, s1, s2)
		}

		// 並行付与の直列性確認（同一部員からの複数回並行付与も含む）
		stampPath := fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampALower)
		t.Run("concurrent stamp adds", func(t *testing.T) {
			for i, member := range []string{alice, alice, bob, carol} {
				t.Run(fmt.Sprintf("%s-%d", member, i), func(t *testing.T) {
					t.Parallel()
					got := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampPath, member, "", http.StatusOK))
					var found bool
					for _, s := range got.Stamps {
						if s.StampID == stampALower && s.Stamped {
							found = true
						}
					}
					if !found {
						t.Fatalf("concurrent stamp add for %s missing stamped=true: %+v", member, got)
					}
				})
			}
		})
		after := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, fmt.Sprintf("/api/questions/%d", q.ID), alice, "", http.StatusOK))
		var count, aliceCount int32
		for _, s := range after.Stamps {
			if s.StampID == stampALower {
				count = s.Count
				for _, m := range s.Members {
					if m.Member.TraqID == alice {
						aliceCount = m.Count
					}
				}
			}
		}
		if count != 4 || aliceCount != 2 {
			t.Fatalf("concurrent stamp count = %d, alice count = %d, want 4 and 2", count, aliceCount)
		}
	})

	t.Run("members ordering, unique members with counts, displayName updates, re-add order, and tie-break", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		// bob だけ表示名を設定しておき、未設定の alice は traqId にフォールバックすることを確認する。
		apiRequest(t, e, http.MethodPatch, "/api/me", bob, `{"displayName":"ボブ"}`, http.StatusOK)

		q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		qPath := fmt.Sprintf("/api/questions/%d", q.ID)
		stampPath := fmt.Sprintf("%s/stamps/%s", qPath, stampALower)

		// alice -> bob -> alice の順で付けると、最初に付けた日時順かつ重複なしで [(alice, 2), (bob, 1)] になる。
		apiRequest(t, e, http.MethodPost, stampPath, alice, "", http.StatusOK)
		apiRequest(t, e, http.MethodPost, stampPath, bob, "", http.StatusOK)
		r3 := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampPath, alice, "", http.StatusOK))
		wantInitial := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: alice}, Count: 2},
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
		}
		if len(r3.Stamps) != 1 || r3.Stamps[0].Count != 3 || !slices.Equal(r3.Stamps[0].Members, wantInitial) {
			t.Fatalf("members after alice->bob->alice = %+v, want %+v", r3.Stamps, wantInitial)
		}

		// 表示名を変更すると既存スタンプの members にも最新の表示名が反映される。
		apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"アリス"}`, http.StatusOK)
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		wantRenamed := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: "アリス"}, Count: 2},
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
		}
		if len(detail.Stamps) != 1 || !slices.Equal(detail.Stamps[0].Members, wantRenamed) {
			t.Fatalf("members after rename = %+v, want %+v", detail.Stamps, wantRenamed)
		}

		// alice が取り消した後に付け直すと、その時点が最初に付けた日時になり bob の後ろに並ぶ。
		rDel := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, stampPath, alice, "", http.StatusOK))
		wantAfterDel := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
		}
		if len(rDel.Stamps) != 1 || !slices.Equal(rDel.Stamps[0].Members, wantAfterDel) {
			t.Fatalf("members after alice delete = %+v, want %+v", rDel.Stamps, wantAfterDel)
		}
		rReadd := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, stampPath, alice, "", http.StatusOK))
		wantAfterReadd := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: "アリス"}, Count: 1},
		}
		if len(rReadd.Stamps) != 1 || !slices.Equal(rReadd.Stamps[0].Members, wantAfterReadd) {
			t.Fatalf("members after alice re-add = %+v, want %+v", rReadd.Stamps, wantAfterReadd)
		}

		// 同時刻の部員は traqId 昇順でタイブレークされ、各自の count を保持する。
		if _, err := db.Exec(`INSERT INTO qa_question_stamps (question_id, stamp_id, created_at) VALUES (?, ?, '2026-12-15 02:00:00.000000')`, q.ID, stampBLower); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO qa_question_stamp_members (question_id, stamp_id, traq_id, count, created_at)
			VALUES (?, ?, ?, 1, '2026-12-15 02:00:00.000000'),
			       (?, ?, ?, 2, '2026-12-15 02:00:00.000000'),
			       (?, ?, ?, 1, '2026-12-15 02:00:00.000000')`,
			q.ID, stampBLower, carol,
			q.ID, stampBLower, bob,
			q.ID, stampBLower, alice); err != nil {
			t.Fatal(err)
		}
		tieDetail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		var tieMembers []handler.StampReactionMember
		for _, s := range tieDetail.Stamps {
			if s.StampID == stampBLower {
				tieMembers = s.Members
			}
		}
		wantTie := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: "アリス"}, Count: 1},
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 2},
			{Member: handler.MemberProfile{TraqID: carol, DisplayName: carol}, Count: 1},
		}
		if !slices.Equal(tieMembers, wantTie) {
			t.Fatalf("same-timestamp members = %+v, want %+v", tieMembers, wantTie)
		}

		// 3 人の中から途中の bob が取り消すと、前後の alice・carol の順序と回数が維持される。
		rMidDel := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, fmt.Sprintf("%s/stamps/%s", qPath, stampBLower), bob, "", http.StatusOK))
		var afterMidDel *handler.StampReaction
		for i := range rMidDel.Stamps {
			if rMidDel.Stamps[i].StampID == stampBLower {
				afterMidDel = &rMidDel.Stamps[i]
			}
		}
		wantAfterMidDel := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: "アリス"}, Count: 1},
			{Member: handler.MemberProfile{TraqID: carol, DisplayName: carol}, Count: 1},
		}
		if afterMidDel == nil || afterMidDel.Count != 2 || afterMidDel.Stamped || !slices.Equal(afterMidDel.Members, wantAfterMidDel) {
			t.Fatalf("after middle member delete = %+v, want count=2 members=%+v", afterMidDel, wantAfterMidDel)
		}
	})
}

func assertInterest(t *testing.T, e *echo.Echo, method string, questionID int32, member string, count int32) handler.QuestionReactions {
	t.Helper()
	path := fmt.Sprintf("/api/questions/%d/interest", questionID)
	got := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, method, path, member, "", http.StatusOK))
	if got.Interested != (method == http.MethodPost) || got.InterestCount != count || got.Stamps == nil {
		t.Fatalf("%s %s as %s returned %+v, want interested=%v interestCount=%d",
			method, path, member, got, method == http.MethodPost, count)
	}
	return got
}
