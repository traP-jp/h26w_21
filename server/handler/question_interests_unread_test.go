package handler_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestQuestionAutoInterestAndMembersOrderWithMySQL(t *testing.T) {
	t.Run("auto interest on create, profile displayName, ordering, and re-add", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"Alice"}`, http.StatusOK)
		apiRequest(t, e, http.MethodPatch, "/api/me", bob, `{"displayName":"Bob"}`, http.StatusOK)

		q := postQuestion(t, e, alice, `{"title":"自動気になる","body":"本文","category":"programming"}`)
		wantAlice := handler.MemberProfile{TraqID: alice, DisplayName: "Alice"}
		wantBob := handler.MemberProfile{TraqID: bob, DisplayName: "Bob"}
		wantCarol := handler.MemberProfile{TraqID: carol, DisplayName: carol}

		if !q.Interested || q.InterestCount != 1 || q.UnreadCount != 0 || !slices.Equal(q.InterestedMembers, []handler.MemberProfile{wantAlice}) {
			t.Fatalf("created question interest = %+v", q)
		}

		qPath := fmt.Sprintf("/api/questions/%d", q.ID)
		// 他者視点では interested=false, unreadCount=0 だが interestedMembers は公開される
		bobView := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		if bobView.Interested || bobView.InterestCount != 1 || bobView.UnreadCount != 0 || !slices.Equal(bobView.InterestedMembers, []handler.MemberProfile{wantAlice}) {
			t.Fatalf("bob detail view = %+v", bobView)
		}

		// bob -> carol の順に追加すると [alice, bob, carol]
		rBob := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/interest", bob, "", http.StatusOK))
		if !rBob.Interested || rBob.InterestCount != 2 || rBob.UnreadCount != 0 || !slices.Equal(rBob.InterestedMembers, []handler.MemberProfile{wantAlice, wantBob}) {
			t.Fatalf("after bob interest = %+v", rBob)
		}
		rCarol := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/interest", carol, "", http.StatusOK))
		if !rCarol.Interested || rCarol.InterestCount != 3 || !slices.Equal(rCarol.InterestedMembers, []handler.MemberProfile{wantAlice, wantBob, wantCarol}) {
			t.Fatalf("after carol interest = %+v", rCarol)
		}

		// 質問者本人（alice）が外して付け直すと末尾に並ぶ
		rAliceDel := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, qPath+"/interest", alice, "", http.StatusOK))
		if rAliceDel.Interested || rAliceDel.InterestCount != 2 || rAliceDel.UnreadCount != 0 || !slices.Equal(rAliceDel.InterestedMembers, []handler.MemberProfile{wantBob, wantCarol}) {
			t.Fatalf("after alice delete interest = %+v", rAliceDel)
		}
		rAliceReadd := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/interest", alice, "", http.StatusOK))
		if !rAliceReadd.Interested || rAliceReadd.InterestCount != 3 || !slices.Equal(rAliceReadd.InterestedMembers, []handler.MemberProfile{wantBob, wantCarol, wantAlice}) {
			t.Fatalf("after alice re-add interest = %+v", rAliceReadd)
		}

		// GET /api/questions（一覧）にも interestedMembers と unreadCount が含まれる
		page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions", alice, "", http.StatusOK))
		if len(page.Items) != 1 || !slices.Equal(page.Items[0].InterestedMembers, []handler.MemberProfile{wantBob, wantCarol, wantAlice}) || page.Items[0].UnreadCount != 0 {
			t.Fatalf("list page interest = %+v", page.Items)
		}
	})

	t.Run("same timestamp tie-break by traqId", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		q := postQuestion(t, e, alice, `{"title":"同時刻タイブレーク","body":"本文","category":"programming"}`)
		qPath := fmt.Sprintf("/api/questions/%d", q.ID)
		assertInterest(t, e, http.MethodDelete, q.ID, alice, 0)

		if _, err := db.Exec(`
			INSERT INTO qa_question_interests (question_id, traq_id, created_at, last_read_answer_id)
			VALUES (?, ?, '2026-12-15 01:00:00.000000', 0),
			       (?, ?, '2026-12-15 01:00:00.000000', 0),
			       (?, ?, '2026-12-15 01:00:00.000000', 0)`,
			q.ID, carol, q.ID, alice, q.ID, bob); err != nil {
			t.Fatal(err)
		}

		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		var ids []string
		for _, m := range detail.InterestedMembers {
			ids = append(ids, m.TraqID)
		}
		if !slices.Equal(ids, []string{alice, bob, carol}) {
			t.Fatalf("same-timestamp interestedMembers = %v, want [%s %s %s]", ids, alice, bob, carol)
		}
	})
}

func TestQuestionUnreadAndReadWithMySQL(t *testing.T) {
	t.Run("unread counting, self-answer exclusion, edits, idempotent interest, and explicit read", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		apiRequest(t, e, http.MethodPost, "/api/questions/2147483647/read", alice, "", http.StatusNotFound)

		q := postQuestion(t, e, alice, `{"title":"未読管理テスト","body":"本文","category":"programming"}`)
		qPath := fmt.Sprintf("/api/questions/%d", q.ID)

		// bob が回答を 1 件投稿 -> alice の未読は 1、bob は未登録なので 0
		a1 := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, qPath+"/answers", bob, `{"body":"最初の回答"}`, http.StatusCreated))
		aliceDetail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		if aliceDetail.UnreadCount != 1 {
			t.Fatalf("alice unreadCount after bob answer = %d, want 1", aliceDetail.UnreadCount)
		}
		// GET だけでは既読にならない
		aliceDetailAgain := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		if aliceDetailAgain.UnreadCount != 1 {
			t.Fatalf("alice unreadCount after second GET = %d, want 1", aliceDetailAgain.UnreadCount)
		}

		// bob が後から「気になる」を付けると、既存回答 a1 は既読扱いで unreadCount=0 から始まる
		bobInterest := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/interest", bob, "", http.StatusOK))
		if !bobInterest.Interested || bobInterest.UnreadCount != 0 {
			t.Fatalf("bob interest after existing answer = %+v", bobInterest)
		}

		// alice が自己回答を投稿 -> alice 自身の未読は 1 のまま、bob の未読は 1 に増える
		apiRequest(t, e, http.MethodPost, qPath+"/answers", alice, `{"body":"自己回答"}`, http.StatusCreated)
		aliceAfterSelf := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		if aliceAfterSelf.UnreadCount != 1 {
			t.Fatalf("alice unreadCount after self answer = %d, want 1", aliceAfterSelf.UnreadCount)
		}
		bobAfterAlice := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		if bobAfterAlice.UnreadCount != 1 {
			t.Fatalf("bob unreadCount after alice answer = %d, want 1", bobAfterAlice.UnreadCount)
		}

		// 既存回答の編集や質問の編集・タグ変更・クローズ・スタンプでは未読数は増えない
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/answers/%d", a1.ID), bob, `{"body":"編集後の回答"}`, http.StatusOK)
		apiRequest(t, e, http.MethodPatch, qPath, alice, `{"title":"未読管理テスト・改"}`, http.StatusOK)
		apiRequest(t, e, http.MethodPut, qPath+"/tags", carol, `{"tags":["Go"]}`, http.StatusOK)
		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, qPath+"/close", alice, "", http.StatusOK))
		apiRequest(t, e, http.MethodPost, qPath+"/stamps/"+stampALower, carol, "", http.StatusOK)

		if closed.UnreadCount != 1 {
			t.Fatalf("alice unreadCount after edits/close = %d, want 1", closed.UnreadCount)
		}

		// 既に「気になる」を付けている状態で POST /interest を再送しても、未読数と並び順を維持する
		aliceRepeat := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/interest", alice, "", http.StatusOK))
		if !aliceRepeat.Interested || aliceRepeat.UnreadCount != 1 || len(aliceRepeat.InterestedMembers) != 2 || aliceRepeat.InterestedMembers[0].TraqID != alice {
			t.Fatalf("alice repeat interest = %+v", aliceRepeat)
		}

		// carol（interested=false）が POST /read を呼んでも 200 no-op で interested=false, unreadCount=0
		carolRead := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/read", carol, "", http.StatusOK))
		if carolRead.Interested || carolRead.UnreadCount != 0 || carolRead.InterestCount != 2 {
			t.Fatalf("carol read on uninterested question = %+v", carolRead)
		}

		// alice が POST /read を呼ぶと alice の未読のみ 0 になり、bob の未読は 1 のまま、質問の日時も維持される
		aliceRead := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/read", alice, "", http.StatusOK))
		if !aliceRead.Interested || aliceRead.UnreadCount != 0 || len(aliceRead.Stamps) != 1 {
			t.Fatalf("alice read response = %+v", aliceRead)
		}
		aliceAfterRead := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		if aliceAfterRead.UnreadCount != 0 || aliceAfterRead.UpdatedAt != closed.UpdatedAt || aliceAfterRead.LastActivityAt != closed.LastActivityAt {
			t.Fatalf("alice detail after read = %+v", aliceAfterRead)
		}
		bobStillUnread := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		if bobStillUnread.UnreadCount != 1 {
			t.Fatalf("bob unreadCount after alice read = %d, want 1", bobStillUnread.UnreadCount)
		}

		// 既読後に carol が新しく回答すると、alice は 1、bob は 2 になる
		apiRequest(t, e, http.MethodPost, qPath+"/answers", carol, `{"body":"新着回答"}`, http.StatusCreated)
		aliceAfterNew := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, alice, "", http.StatusOK))
		bobAfterNew := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, qPath, bob, "", http.StatusOK))
		if aliceAfterNew.UnreadCount != 1 || bobAfterNew.UnreadCount != 2 {
			t.Fatalf("unreadCounts after carol answer = (alice=%d, bob=%d), want (1, 2)", aliceAfterNew.UnreadCount, bobAfterNew.UnreadCount)
		}

		// bob が「気になる」を外すと unreadCount=0 になり、付け直しても 0 から再開する
		bobRemoved := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, qPath+"/interest", bob, "", http.StatusOK))
		if bobRemoved.Interested || bobRemoved.UnreadCount != 0 {
			t.Fatalf("bob removed interest = %+v", bobRemoved)
		}
		bobReadded := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, qPath+"/interest", bob, "", http.StatusOK))
		if !bobReadded.Interested || bobReadded.UnreadCount != 0 {
			t.Fatalf("bob re-added interest = %+v", bobReadded)
		}
	})
}

func TestMyInterestsListWithMySQL(t *testing.T) {
	t.Run("empty, ordering by unread then lastActivityAt, pagination, and totalUnreadCount", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		empty := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests", alice, "", http.StatusOK))
		if empty.Items == nil || len(empty.Items) != 0 || empty.Page != 1 || empty.PageSize != 20 || empty.Total != 0 || empty.TotalUnreadCount != 0 {
			t.Fatalf("empty my interests = %+v", empty)
		}

		// 4 件の質問を作成。qUninterested は bob が作成し alice は気になるを付けない。
		qReadOld := postQuestion(t, e, alice, `{"title":"既読・古い","body":"本文1","category":"programming"}`)
		qUnreadOlder := postQuestion(t, e, alice, `{"title":"未読・古め","body":"本文2","category":"programming"}`)
		qUnreadNewer := postQuestion(t, e, alice, `{"title":"未読・新しめ","body":"本文3","category":"programming"}`)
		qReadNewest := postQuestion(t, e, alice, `{"title":"既読・最新活動","body":"本文4","category":"programming"}`)
		qUninterested := postQuestion(t, e, bob, `{"title":"未登録の質問","body":"本文5","category":"programming"}`)

		// スタンプを付けて Question 型（body + stamps）で返ることも検証する
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/stamps/%s", qUnreadNewer.ID, stampALower), bob, "", http.StatusOK)

		// qUnreadOlder に bob が 2 件回答（未読 2）
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", qUnreadOlder.ID), bob, `{"body":"回答1"}`, http.StatusCreated)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", qUnreadOlder.ID), bob, `{"body":"回答2"}`, http.StatusCreated)
		// qUnreadNewer に carol が 1 件回答（未読 1、lastActivityAt が qUnreadOlder より新しい）
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", qUnreadNewer.ID), carol, `{"body":"回答3"}`, http.StatusCreated)
		// qReadNewest に alice が自己回答（未読 0 だが lastActivityAt は最新）
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", qReadNewest.ID), alice, `{"body":"自己回答"}`, http.StatusCreated)
		// qUninterested に carol が回答（bob の未読にはなるが alice には無関係）
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", qUninterested.ID), carol, `{"body":"他人の質問への回答"}`, http.StatusCreated)

		// 期待順: [qUnreadNewer (未読1), qUnreadOlder (未読2), qReadNewest (未読0・新), qReadOld (未読0・古)]
		// total=4, totalUnreadCount=3
		page1 := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests?page=1&pageSize=2", alice, "", http.StatusOK))
		if page1.Page != 1 || page1.PageSize != 2 || page1.Total != 4 || page1.TotalUnreadCount != 3 || len(page1.Items) != 2 {
			t.Fatalf("page1 = %+v", page1)
		}
		if page1.Items[0].ID != qUnreadNewer.ID || page1.Items[0].UnreadCount != 1 || page1.Items[0].Body != "本文3" || len(page1.Items[0].Stamps) != 1 {
			t.Fatalf("page1.Items[0] = %+v", page1.Items[0])
		}
		if page1.Items[1].ID != qUnreadOlder.ID || page1.Items[1].UnreadCount != 2 {
			t.Fatalf("page1.Items[1] = %+v", page1.Items[1])
		}

		// ページ 2 でも totalUnreadCount は全ページ合計の 3
		page2 := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests?page=2&pageSize=2", alice, "", http.StatusOK))
		if page2.Page != 2 || page2.PageSize != 2 || page2.Total != 4 || page2.TotalUnreadCount != 3 || len(page2.Items) != 2 {
			t.Fatalf("page2 = %+v", page2)
		}
		if page2.Items[0].ID != qReadNewest.ID || page2.Items[0].UnreadCount != 0 || page2.Items[1].ID != qReadOld.ID || page2.Items[1].UnreadCount != 0 {
			t.Fatalf("page2 items = %+v", page2.Items)
		}

		// 最終ページ超過でも 200 で items=[], total=4, totalUnreadCount=3
		page3 := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests?page=3&pageSize=2", alice, "", http.StatusOK))
		if page3.Items == nil || len(page3.Items) != 0 || page3.Total != 4 || page3.TotalUnreadCount != 3 {
			t.Fatalf("out-of-range page3 = %+v", page3)
		}

		// qUnreadNewer を既読にすると、未読ありは qUnreadOlder のみになり、totalUnreadCount は 2 に減る
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/read", qUnreadNewer.ID), alice, "", http.StatusOK)
		afterRead := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests", alice, "", http.StatusOK))
		var ids []int32
		for _, item := range afterRead.Items {
			ids = append(ids, item.ID)
		}
		if afterRead.Total != 4 || afterRead.TotalUnreadCount != 2 || !slices.Equal(ids, []int32{qUnreadOlder.ID, qReadNewest.ID, qUnreadNewer.ID, qReadOld.ID}) {
			t.Fatalf("afterRead = total:%d totalUnread:%d ids:%v", afterRead.Total, afterRead.TotalUnreadCount, ids)
		}

		// bob 視点では自分が作成した qUninterested のみ（未読 1）が返る
		bobInterests := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests", bob, "", http.StatusOK))
		if bobInterests.Total != 1 || bobInterests.TotalUnreadCount != 1 || len(bobInterests.Items) != 1 || bobInterests.Items[0].ID != qUninterested.ID {
			t.Fatalf("bob interests = %+v", bobInterests)
		}
	})

	t.Run("tie-break by createdAt and id when lastActivityAt is equal", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		qOldCreated := postQuestion(t, e, alice, `{"title":"古い作成日時","body":"本文1","category":"programming"}`)
		qSameA := postQuestion(t, e, alice, `{"title":"同作成日時A","body":"本文2","category":"programming"}`)
		qSameB := postQuestion(t, e, alice, `{"title":"同作成日時B","body":"本文3","category":"programming"}`)

		// すべて同じ last_activity_at に揃え、qSameA と qSameB は created_at も同一にする
		if _, err := db.Exec(`UPDATE qa_questions SET created_at = '2026-12-15 01:00:00.000000', last_activity_at = '2026-12-15 03:00:00.000000' WHERE id = ?`, qOldCreated.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE qa_questions SET created_at = '2026-12-15 02:00:00.000000', last_activity_at = '2026-12-15 03:00:00.000000' WHERE id IN (?, ?)`, qSameA.ID, qSameB.ID); err != nil {
			t.Fatal(err)
		}

		got := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests", alice, "", http.StatusOK))
		var ids []int32
		for _, item := range got.Items {
			ids = append(ids, item.ID)
		}
		// created_at 降順 -> id 降順なので [qSameB, qSameA, qOldCreated]
		if !slices.Equal(ids, []int32{qSameB.ID, qSameA.ID, qOldCreated.ID}) {
			t.Fatalf("tie-break order = %v, want [%d %d %d]", ids, qSameB.ID, qSameA.ID, qOldCreated.ID)
		}
	})

	t.Run("vector search returns interestedMembers and unreadCount", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		embedder := &stubEmbedder{
			fn: func(string) ([]float32, error) {
				return []float32{1, 0, 0}, nil
			},
		}
		index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{
			MinScore:        0.2,
			RequestInterval: -1,
		})
		e := testRouterWithVectorIndex(db, index)

		q := postQuestion(t, e, alice, `{"title":"ベクトル検索と未読","body":"本文","category":"programming"}`)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/interest", q.ID), bob, "", http.StatusOK)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q.ID), carol, `{"body":"新着回答"}`, http.StatusCreated)
		if _, err := index.SyncOnce(context.Background()); err != nil {
			t.Fatalf("SyncOnce: %v", err)
		}

		wantMembers := []handler.MemberProfile{
			{TraqID: alice, DisplayName: alice},
			{TraqID: bob, DisplayName: bob},
		}
		for _, path := range []string{"/api/questions?vectorQuery=test&sort=relevance", "/api/questions?vectorQuery=test&sort=newest"} {
			page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
			if len(page.Items) != 1 || page.Items[0].ID != q.ID || !page.Items[0].Interested || page.Items[0].UnreadCount != 1 || !slices.Equal(page.Items[0].InterestedMembers, wantMembers) {
				t.Fatalf("%s vector page = %+v", path, page.Items)
			}
		}
	})
}
