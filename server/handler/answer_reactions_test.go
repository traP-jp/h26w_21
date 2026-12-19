package handler_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

const (
	stampAUpper = "56BC4C03-1650-4C1A-8DB3-879CF11C14BE"
	stampALower = "56bc4c03-1650-4c1a-8db3-879cf11c14be"
	stampBLower = "c502c794-b5d3-4816-a5a1-1584a32c2102"
)

func TestAnswerReactionsValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apiRequest(t, e, method, "/api/answers/1/heart", "", "", http.StatusUnauthorized)
		apiRequest(t, e, method, "/api/answers/0/heart", alice, "", http.StatusBadRequest)
		apiRequest(t, e, method, "/api/answers/1/stamps/"+stampALower, "", "", http.StatusUnauthorized)
		apiRequest(t, e, method, "/api/answers/0/stamps/"+stampALower, alice, "", http.StatusBadRequest)
		for _, badStamp := range []string{
			"not-a-uuid",
			"56bc4c0316504c1a8db3879cf11c14be",      // ハイフンなし
			"56bc4c03-1650-4c1a-8db3-879cf11c14b",   // 35文字
			"56bc4c03-1650-4c1a-8db3-879cf11c14bee", // 37文字
			"56bc4c03-1650-4c1a-8db3-879cf11c14bg",  // 非hex
		} {
			apiRequest(t, e, method, "/api/answers/1/stamps/"+badStamp, alice, "", http.StatusBadRequest)
		}
	}
}

func TestAnswerHeartWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)

	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apiRequest(t, e, method, "/api/answers/2147483647/heart", alice, "", http.StatusNotFound)
	}

	q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
	qPath := fmt.Sprintf("/api/questions/%d", q.ID)
	selfAns := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, qPath+"/answers", alice, `{"body":"自己回答"}`, http.StatusCreated))
	bobAns := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, qPath+"/answers", bob, `{"body":"他者回答"}`, http.StatusCreated))
	// クローズ後もハート操作できる
	closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, qPath+"/close", alice, "", http.StatusOK))

	bobHeartPath := fmt.Sprintf("/api/answers/%d/heart", bobAns.ID)
	selfHeartPath := fmt.Sprintf("/api/answers/%d/heart", selfAns.ID)

	// 質問者以外は回答者本人でも 403
	for _, member := range []string{bob, carol} {
		apiRequest(t, e, http.MethodPost, bobHeartPath, member, "", http.StatusForbidden)
		apiRequest(t, e, http.MethodDelete, bobHeartPath, member, "", http.StatusForbidden)
	}

	// スタンプが付いていてもハート付与・取消はスタンプに影響しない
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/answers/%d/stamps/%s", bobAns.ID, stampALower), carol, "", http.StatusOK)
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/answers/%d/stamps/%s", selfAns.ID, stampBLower), bob, "", http.StatusOK)

	// 未付与時の DELETE も 200
	removedBefore := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, bobHeartPath, alice, "", http.StatusOK))
	if removedBefore.Hearted || len(removedBefore.Stamps) != 1 {
		t.Fatalf("delete unhearted = %+v", removedBefore)
	}

	// 付与と重複付与の冪等性（自己回答も含む）
	hearted := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, bobHeartPath, alice, "", http.StatusOK))
	if !hearted.Hearted || len(hearted.Stamps) != 1 || hearted.Stamps[0].StampID != stampALower {
		t.Fatalf("hearted = %+v", hearted)
	}
	heartedAgain := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, bobHeartPath, alice, "", http.StatusOK))
	if !heartedAgain.Hearted || len(heartedAgain.Stamps) != 1 {
		t.Fatalf("repeated heart = %+v", heartedAgain)
	}
	selfHearted := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, selfHeartPath, alice, "", http.StatusOK))
	if !selfHearted.Hearted {
		t.Fatalf("self answer heart = %+v", selfHearted)
	}

	// GET /api/questions/:id（複数回答＋複数スタンプのグルーピング含む）と PATCH /api/answers/:id（同値・実更新双方）に反映される
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
	if detail.UpdatedAt != closed.UpdatedAt || detail.LastActivityAt != bobAns.CreatedAt ||
		!detail.Answers[0].Reactions.Hearted || !detail.Answers[1].Reactions.Hearted ||
		len(detail.Answers[0].Reactions.Stamps) != 1 || detail.Answers[0].Reactions.Stamps[0].StampID != stampBLower || !detail.Answers[0].Reactions.Stamps[0].Stamped ||
		len(detail.Answers[1].Reactions.Stamps) != 1 || detail.Answers[1].Reactions.Stamps[0].StampID != stampALower || detail.Answers[1].Reactions.Stamps[0].Stamped {
		t.Fatalf("detail after heart = %+v", detail)
	}
	editedUnchanged := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/answers/%d", bobAns.ID), bob, `{"body":"他者回答"}`, http.StatusOK))
	if !editedUnchanged.Reactions.Hearted || len(editedUnchanged.Reactions.Stamps) != 1 || editedUnchanged.UpdatedAt != bobAns.UpdatedAt {
		t.Fatalf("patch unchanged answer with reactions = %+v", editedUnchanged)
	}
	editedChanged := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/answers/%d", bobAns.ID), bob, `{"body":"他者回答・改"}`, http.StatusOK))
	if !editedChanged.Reactions.Hearted || len(editedChanged.Reactions.Stamps) != 1 || editedChanged.Reactions.Stamps[0].StampID != stampALower || editedChanged.UpdatedAt <= bobAns.UpdatedAt {
		t.Fatalf("patch changed answer with reactions = %+v", editedChanged)
	}

	// ハート取り消し後もスタンプは残る
	unhearted := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, bobHeartPath, alice, "", http.StatusOK))
	if unhearted.Hearted || len(unhearted.Stamps) != 1 || unhearted.Stamps[0].StampID != stampALower {
		t.Fatalf("unhearted = %+v", unhearted)
	}
}

func TestAnswerStampsWithMySQL(t *testing.T) {
	t.Run("lifecycle, ordering, normalization, and viewer perspective", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			apiRequest(t, e, method, "/api/answers/2147483647/stamps/"+stampALower, alice, "", http.StatusNotFound)
		}

		q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		qPath := fmt.Sprintf("/api/questions/%d", q.ID)
		ans := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, qPath+"/answers", bob, `{"body":"回答"}`, http.StatusCreated))
		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, qPath+"/close", alice, "", http.StatusOK))

		// ハートを付けておき、スタンプ操作で影響しないことを併せて確認
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/answers/%d/heart", ans.ID), alice, "", http.StatusOK)

		stampAPath := fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampAUpper)
		stampALowerPath := fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampALower)
		stampBPath := fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampBLower)

		// 1人目が stampA (大文字指定 -> 小文字正規化) を2回、2人目も stampA、1人目が stampB を追加
		r1 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampAPath, alice, "", http.StatusOK))
		if !r1.Hearted || len(r1.Stamps) != 1 || r1.Stamps[0].StampID != stampALower || r1.Stamps[0].Count != 1 || !r1.Stamps[0].Stamped {
			t.Fatalf("first stamp = %+v", r1)
		}

		// 同じ部員が再送すると count が増える
		r1Again := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, alice, "", http.StatusOK))
		if r1Again.Stamps[0].Count != 2 || !r1Again.Stamps[0].Stamped {
			t.Fatalf("second stamp by same member = %+v", r1Again)
		}

		r2 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, bob, "", http.StatusOK))
		if r2.Stamps[0].Count != 3 || !r2.Stamps[0].Stamped {
			t.Fatalf("second user stamp = %+v", r2)
		}

		rB := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampBPath, alice, "", http.StatusOK))
		if len(rB.Stamps) != 2 || rB.Stamps[0].StampID != stampALower || rB.Stamps[0].Count != 3 ||
			rB.Stamps[1].StampID != stampBLower || rB.Stamps[1].Count != 1 {
			t.Fatalf("multi stamp order = %+v", rB)
		}

		// stampB を付けた後に stampA へ追加付与しても、[stampA, stampB] の並び順を維持する
		rA3 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, alice, "", http.StatusOK))
		if len(rA3.Stamps) != 2 || rA3.Stamps[0].StampID != stampALower || rA3.Stamps[0].Count != 4 ||
			rA3.Stamps[1].StampID != stampBLower || rA3.Stamps[1].Count != 1 {
			t.Fatalf("stamp order after adding to earlier stamp = %+v", rA3)
		}

		// 最初の人が stampA を外すと自分の3回分がすべて消え（大文字指定でも正規化される）、2人目が残っている間は先頭順序を維持
		rDel1 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, stampAPath, alice, "", http.StatusOK))
		if !rDel1.Hearted || len(rDel1.Stamps) != 2 ||
			rDel1.Stamps[0].StampID != stampALower || rDel1.Stamps[0].Count != 1 || rDel1.Stamps[0].Stamped ||
			rDel1.Stamps[1].StampID != stampBLower || rDel1.Stamps[1].Count != 1 || !rDel1.Stamps[1].Stamped {
			t.Fatalf("after alice removed stampA = %+v", rDel1)
		}

		// 付けていない人が DELETE しても 200 で変化なし（members を含む）。誰も付けていないスタンプの DELETE も同様。
		rNoop := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, stampALowerPath, carol, "", http.StatusOK))
		if rNoop.Stamps[0].Count != 1 || rNoop.Stamps[0].Stamped || !slices.Equal(rNoop.Stamps[0].Members, rDel1.Stamps[0].Members) {
			t.Fatalf("noop delete = %+v", rNoop)
		}
		rNoopMissing := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, fmt.Sprintf("/api/answers/%d/stamps/00000000-0000-0000-0000-000000000000", ans.ID), carol, "", http.StatusOK))
		if len(rNoopMissing.Stamps) != 2 || !slices.Equal(rNoopMissing.Stamps[0].Members, rDel1.Stamps[0].Members) {
			t.Fatalf("noop delete missing stamp = %+v", rNoopMissing)
		}

		// 閲覧者ごとに stamped が変わる
		detailBob := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		if !detailBob.Answers[0].Reactions.Stamps[0].Stamped ||
			detailBob.Answers[0].Reactions.Stamps[1].Stamped ||
			detailBob.UpdatedAt != closed.UpdatedAt || detailBob.LastActivityAt != ans.CreatedAt {
			t.Fatalf("bob detail reactions = %+v", detailBob.Answers[0])
		}

		// 全員が stampA を外すと配列から除かれ、付け直すと末尾になる
		rDel2 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, stampALowerPath, bob, "", http.StatusOK))
		if len(rDel2.Stamps) != 1 || rDel2.Stamps[0].StampID != stampBLower {
			t.Fatalf("after all removed stampA = %+v", rDel2)
		}
		rReadd := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, carol, "", http.StatusOK))
		if len(rReadd.Stamps) != 2 || rReadd.Stamps[0].StampID != stampBLower || rReadd.Stamps[1].StampID != stampALower {
			t.Fatalf("after re-add stampA = %+v", rReadd)
		}

		// 単独押下者が複数回押した状態から 1 回の DELETE でスタンプごと消えることも確認
		rReadd2 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampALowerPath, carol, "", http.StatusOK))
		if len(rReadd2.Stamps) != 2 || rReadd2.Stamps[1].Count != 2 {
			t.Fatalf("after carol second stampA = %+v", rReadd2)
		}

		// stampB も外す -> stampA だけ残る -> stampA も 1 回の DELETE で全取り消し -> stamps が []
		apiRequest(t, e, http.MethodDelete, stampBPath, alice, "", http.StatusOK)
		rEmpty := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, stampALowerPath, carol, "", http.StatusOK))
		if !rEmpty.Hearted || rEmpty.Stamps == nil || len(rEmpty.Stamps) != 0 {
			t.Fatalf("after removing all stamps = %+v", rEmpty)
		}
	})

	t.Run("same timestamp tie-break by stampId and concurrent adds", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		ans := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q.ID), bob, `{"body":"回答"}`, http.StatusCreated))

		// 同時刻を挿入して stampId 昇順のタイブレークを確認
		const (
			s1 = "aaaaaaaa-0000-0000-0000-000000000001"
			s2 = "bbbbbbbb-0000-0000-0000-000000000002"
		)
		if _, err := db.Exec(`INSERT INTO qa_answer_stamps (answer_id, stamp_id, created_at) VALUES (?, ?, '2026-12-15 01:00:00.000000'), (?, ?, '2026-12-15 01:00:00.000000')`, ans.ID, s2, ans.ID, s1); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO qa_answer_stamp_members (answer_id, stamp_id, traq_id) VALUES (?, ?, ?), (?, ?, ?)`, ans.ID, s2, alice, ans.ID, s1, bob); err != nil {
			t.Fatal(err)
		}
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, fmt.Sprintf("/api/questions/%d", q.ID), alice, "", http.StatusOK))
		var ids []string
		for _, s := range detail.Answers[0].Reactions.Stamps {
			ids = append(ids, s.StampID)
		}
		if !slices.Equal(ids, []string{s1, s2}) {
			t.Fatalf("same-timestamp stamp order = %v, want [%s %s]", ids, s1, s2)
		}

		// 並行付与の直列性確認（同一部員からの複数回並行付与も含む）
		stampPath := fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampALower)
		t.Run("concurrent stamp adds", func(t *testing.T) {
			for i, member := range []string{alice, alice, bob, carol} {
				t.Run(fmt.Sprintf("%s-%d", member, i), func(t *testing.T) {
					t.Parallel()
					got := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampPath, member, "", http.StatusOK))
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
		for _, s := range after.Answers[0].Reactions.Stamps {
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

		apiRequest(t, e, http.MethodPatch, "/api/me", bob, `{"displayName":"ボブ"}`, http.StatusOK)

		q := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		qPath := fmt.Sprintf("/api/questions/%d", q.ID)
		ans := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, qPath+"/answers", bob, `{"body":"回答"}`, http.StatusCreated))
		stampPath := fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampALower)

		// alice -> bob -> alice の順で付けると、最初に付けた日時順かつ重複なしで [(alice, 2), (bob, 1)] になる。
		apiRequest(t, e, http.MethodPost, stampPath, alice, "", http.StatusOK)
		apiRequest(t, e, http.MethodPost, stampPath, bob, "", http.StatusOK)
		r3 := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampPath, alice, "", http.StatusOK))
		wantInitial := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: alice}, Count: 2},
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
		}
		if len(r3.Stamps) != 1 || r3.Stamps[0].Count != 3 || !slices.Equal(r3.Stamps[0].Members, wantInitial) {
			t.Fatalf("members after alice->bob->alice = %+v, want %+v", r3.Stamps, wantInitial)
		}

		// 表示名を変更すると質問詳細の回答スタンプにも最新の表示名が反映される。
		apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"アリス"}`, http.StatusOK)
		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		wantRenamed := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: "アリス"}, Count: 2},
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
		}
		if len(detail.Answers) != 1 || len(detail.Answers[0].Reactions.Stamps) != 1 ||
			!slices.Equal(detail.Answers[0].Reactions.Stamps[0].Members, wantRenamed) {
			t.Fatalf("answer members after rename = %+v, want %+v", detail.Answers, wantRenamed)
		}

		// alice が取り消した後に付け直すと、その時点が最初に付けた日時になり bob の後ろに並ぶ。
		rDel := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, stampPath, alice, "", http.StatusOK))
		wantAfterDel := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
		}
		if len(rDel.Stamps) != 1 || !slices.Equal(rDel.Stamps[0].Members, wantAfterDel) {
			t.Fatalf("answer members after alice delete = %+v, want %+v", rDel.Stamps, wantAfterDel)
		}
		rReadd := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, stampPath, alice, "", http.StatusOK))
		wantAfterReadd := []handler.StampReactionMember{
			{Member: handler.MemberProfile{TraqID: bob, DisplayName: "ボブ"}, Count: 1},
			{Member: handler.MemberProfile{TraqID: alice, DisplayName: "アリス"}, Count: 1},
		}
		if len(rReadd.Stamps) != 1 || !slices.Equal(rReadd.Stamps[0].Members, wantAfterReadd) {
			t.Fatalf("answer members after alice re-add = %+v, want %+v", rReadd.Stamps, wantAfterReadd)
		}

		// 同時刻の部員は traqId 昇順でタイブレークされ、各自の count を保持する。
		if _, err := db.Exec(`INSERT INTO qa_answer_stamps (answer_id, stamp_id, created_at) VALUES (?, ?, '2026-12-15 02:00:00.000000')`, ans.ID, stampBLower); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO qa_answer_stamp_members (answer_id, stamp_id, traq_id, count, created_at)
			VALUES (?, ?, ?, 1, '2026-12-15 02:00:00.000000'),
			       (?, ?, ?, 2, '2026-12-15 02:00:00.000000'),
			       (?, ?, ?, 1, '2026-12-15 02:00:00.000000')`,
			ans.ID, stampBLower, carol,
			ans.ID, stampBLower, bob,
			ans.ID, stampBLower, alice); err != nil {
			t.Fatal(err)
		}
		tieDetail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		var tieMembers []handler.StampReactionMember
		for _, s := range tieDetail.Answers[0].Reactions.Stamps {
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
			t.Fatalf("same-timestamp answer members = %+v, want %+v", tieMembers, wantTie)
		}

		// 3 人の中から途中の bob が取り消すと、前後の alice・carol の順序と回数が維持される。
		rMidDel := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampBLower), bob, "", http.StatusOK))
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
