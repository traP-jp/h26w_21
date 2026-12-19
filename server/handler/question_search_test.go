package handler_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestQuestionSearchValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	var fiftyOneDistinctTags, fiftyOneDuplicateTags []string
	for i := 0; i < 51; i++ {
		fiftyOneDistinctTags = append(fiftyOneDistinctTags, fmt.Sprintf("tag=t%02d", i))
		fiftyOneDuplicateTags = append(fiftyOneDuplicateTags, "tag=Vue")
	}
	for _, query := range []string{
		"fullText=", "fullText=%20%E3%80%80", "fullText=" + strings.Repeat("a", 501), "fullText=a&fullText=b",
		"author=", "author=@alice", "author=alice&author=bob", "author=" + strings.Repeat("a", 33),
		"tag", "tag=", "tag=%20Vue", "tag=%23Vue", "tag=&tag=Vue", "tag=Vue&tag=",
		"tag=Vue&tag=%20Go", "tag=Vue&tag=Go%20", "tag=Vue&tag=%23Go", "tag=Vue&tag=Go%0A",
		"tag=Vue&tag=" + strings.Repeat("a", 33),
		strings.Join(fiftyOneDistinctTags, "&"),
		strings.Join(fiftyOneDuplicateTags, "&"),
		"status=", "status=reopened", "status=open&status=closed",
		"unanswered=", "unanswered=1", "unanswered=0", "unanswered=TRUE", "unanswered=False", "unanswered=true&unanswered=false",
	} {
		apiRequest(t, e, http.MethodGet, "/api/questions?"+query, alice, "", http.StatusBadRequest)
	}
}

func TestQuestionSearchAndSortWithMySQL(t *testing.T) {
	t.Run("fullText, author, tag, status, unanswered, and unansweredCount", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		// q1: タイトルと質問本文に跨る検索対象、programming、タグ Vue・TypeScript、open、回答2件（複数回答一致でも1件集計）
		q1 := postQuestion(t, e, "alice", `{"title":"Vue の型定義","body":"コンポーネントの設計方法とパス確認","category":"programming","tags":["Vue","TypeScript"]}`)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q1.ID), "bob", `{"body":"TypeScript の interface を使います"}`, http.StatusCreated)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q1.ID), "carol", `{"body":"TypeScript 補足"}`, http.StatusCreated)

		// q2: 質問本文と回答本文に語が分かれている、大文字小文字別のタグ vue、closed、回答1件
		q2 := postQuestion(t, e, "Alice", `{"title":"開発環境の構築","body":"vue の導入とバスの話 100%_!","category":"programming","tags":["vue"]}`)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q2.ID), "alice", `{"body":"別の回答: TypeScript を入れましょう"}`, http.StatusCreated)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/close", q2.ID), "Alice", "", http.StatusOK)

		// q3: open、未回答
		q3 := postQuestion(t, e, "alice", `{"title":"未回答の質問","body":"誰か教えてください","category":"relationship","tags":["Go"]}`)
		// q4: closed、未回答
		q4 := postQuestion(t, e, "bob", `{"title":"自己完結した質問","body":"自己解決しました","category":"other","tags":[]}`)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/close", q4.ID), "bob", "", http.StatusOK)

		// 表示名を変更しても fullText は表示名や traQ ID やカテゴリ名やタグ名にマッチしない
		apiRequest(t, e, http.MethodPatch, "/api/me", "bob", `{"displayName":"VueMaster"}`, http.StatusOK)

		// 全角・半角スペース混合、質問本文＋回答本文を横断する AND 検索
		got := listQuestionIDs(t, e, "/api/questions?fullText="+url.QueryEscape("  vue\u3000TypeScript  "))
		if !slices.Equal(got.ids, []int32{q2.ID, q1.ID}) || got.total != 2 || got.unansweredCount != 1 {
			t.Fatalf("fullText 'vue　TypeScript' = %+v", got)
		}

		// カテゴリ名・タグ名・投稿者情報は fullText 対象外（q3 は category=relationship, tag=Go, author=alice; q4 は bob 表示名 VueMaster）
		for _, word := range []string{"relationship", "VueMaster", "alice"} {
			res := listQuestionIDs(t, e, "/api/questions?fullText="+url.QueryEscape(word))
			if len(res.ids) != 0 || res.total != 0 || res.unansweredCount != 1 {
				t.Fatalf("fullText=%q unexpectedly matched %+v", word, res)
			}
		}

		// 濁点区別（パス vs バス）、ひらがな/カタカナ同一視（ぱす -> パス）、LIKE ワイルドカードリテラル
		dakuten := listQuestionIDs(t, e, "/api/questions?fullText="+url.QueryEscape("パス"))
		if !slices.Equal(dakuten.ids, []int32{q1.ID}) {
			t.Fatalf("fullText=パス = %+v", dakuten)
		}
		kana := listQuestionIDs(t, e, "/api/questions?fullText="+url.QueryEscape("ぱす"))
		if !slices.Equal(kana.ids, []int32{q1.ID}) {
			t.Fatalf("fullText=ぱす = %+v", kana)
		}
		wildcard := listQuestionIDs(t, e, "/api/questions?fullText="+url.QueryEscape("100%_!"))
		if !slices.Equal(wildcard.ids, []int32{q2.ID}) {
			t.Fatalf("fullText=100%%_! = %+v", wildcard)
		}

		// 500文字境界
		maxFullText := strings.Repeat("a", 500)
		res500 := listQuestionIDs(t, e, "/api/questions?fullText="+maxFullText)
		if res500.total != 0 {
			t.Fatalf("500-char fullText total = %d", res500.total)
		}

		// author: 大文字小文字区別、回答者は含めない
		authorAlice := listQuestionIDs(t, e, "/api/questions?author=alice")
		if !slices.Equal(authorAlice.ids, []int32{q3.ID, q1.ID}) {
			t.Fatalf("author=alice = %+v", authorAlice)
		}
		authorBob := listQuestionIDs(t, e, "/api/questions?author=bob")
		if !slices.Equal(authorBob.ids, []int32{q4.ID}) {
			t.Fatalf("author=bob = %+v", authorBob)
		}
		authorMissing := listQuestionIDs(t, e, "/api/questions?author=no_such_user")
		if len(authorMissing.ids) != 0 || authorMissing.total != 0 || authorMissing.unansweredCount != 1 {
			t.Fatalf("author=no_such_user = %+v", authorMissing)
		}

		// tag: 大文字小文字区別
		tagUpper := listQuestionIDs(t, e, "/api/questions?tag=Vue")
		if !slices.Equal(tagUpper.ids, []int32{q1.ID}) {
			t.Fatalf("tag=Vue = %+v", tagUpper)
		}
		tagLower := listQuestionIDs(t, e, "/api/questions?tag=vue")
		if !slices.Equal(tagLower.ids, []int32{q2.ID}) {
			t.Fatalf("tag=vue = %+v", tagLower)
		}

		// status と unanswered の独立性および併用
		openOnly := listQuestionIDs(t, e, "/api/questions?status=open")
		if !slices.Equal(openOnly.ids, []int32{q3.ID, q1.ID}) {
			t.Fatalf("status=open = %+v", openOnly)
		}
		closedOnly := listQuestionIDs(t, e, "/api/questions?status=closed")
		if !slices.Equal(closedOnly.ids, []int32{q4.ID, q2.ID}) {
			t.Fatalf("status=closed = %+v", closedOnly)
		}
		unansweredAll := listQuestionIDs(t, e, "/api/questions?unanswered=true")
		if !slices.Equal(unansweredAll.ids, []int32{q4.ID, q3.ID}) || unansweredAll.unansweredCount != 1 {
			t.Fatalf("unanswered=true = %+v", unansweredAll)
		}
		unansweredOpen := listQuestionIDs(t, e, "/api/questions?status=open&unanswered=true")
		if !slices.Equal(unansweredOpen.ids, []int32{q3.ID}) {
			t.Fatalf("status=open&unanswered=true = %+v", unansweredOpen)
		}
		answeredOnly := listQuestionIDs(t, e, "/api/questions?unanswered=false")
		if !slices.Equal(answeredOnly.ids, []int32{q2.ID, q1.ID}) {
			t.Fatalf("unanswered=false = %+v", answeredOnly)
		}

		// 複合条件 + 一覧項目内の tags（順序保持）および answerCount の検証
		combinedPage := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?fullText=vue&author=alice&category=programming&tag=TypeScript&status=open&unanswered=false&sort=updated", alice, "", http.StatusOK))
		if len(combinedPage.Items) != 1 || combinedPage.Total != 1 || combinedPage.UnansweredCount != 1 ||
			combinedPage.Items[0].ID != q1.ID ||
			combinedPage.Items[0].Body != q1.Body ||
			!slices.Equal(combinedPage.Items[0].Tags, []string{"Vue", "TypeScript"}) ||
			combinedPage.Items[0].Stamps == nil || len(combinedPage.Items[0].Stamps) != 0 ||
			combinedPage.Items[0].AnswerCount != 2 {
			t.Fatalf("combined = %+v", combinedPage)
		}
	})

	t.Run("multiple tag AND search", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		q1 := postQuestion(t, e, alice, `{"title":"Vue + TS + Go","body":"body1","category":"programming","tags":["Vue","TypeScript","Go"]}`)
		q2 := postQuestion(t, e, bob, `{"title":"Vue + TS","body":"body2","category":"programming","tags":["Vue","TypeScript"]}`)
		q3 := postQuestion(t, e, alice, `{"title":"Vue + lowercase go","body":"body3","category":"programming","tags":["Vue","go"]}`)
		q4 := postQuestion(t, e, bob, `{"title":"Go only","body":"body4","category":"relationship","tags":["Go"]}`)

		var fiftyTags, fiftyTagParams, fiftyDuplicateParams []string
		for i := 0; i < 50; i++ {
			name := fmt.Sprintf("t%02d", i)
			fiftyTags = append(fiftyTags, fmt.Sprintf("%q", name))
			fiftyTagParams = append(fiftyTagParams, "tag="+name)
			fiftyDuplicateParams = append(fiftyDuplicateParams, "tag=Go")
		}
		q5 := postQuestion(t, e, alice, `{"title":"50 tags","body":"body5","category":"programming","tags":[`+strings.Join(fiftyTags, ",")+`]}`)

		// 複数タグ AND 検索（順序に依存しない）
		vueAndTS := listQuestionIDs(t, e, "/api/questions?tag=Vue&tag=TypeScript")
		if !slices.Equal(vueAndTS.ids, []int32{q2.ID, q1.ID}) || vueAndTS.total != 2 {
			t.Fatalf("tag=Vue&tag=TypeScript = %+v", vueAndTS)
		}
		allThree := listQuestionIDs(t, e, "/api/questions?tag=Go&tag=Vue&tag=TypeScript")
		if !slices.Equal(allThree.ids, []int32{q1.ID}) || allThree.total != 1 {
			t.Fatalf("tag=Go&tag=Vue&tag=TypeScript = %+v", allThree)
		}

		// 大文字・小文字を区別した AND 検索
		caseSensitive := listQuestionIDs(t, e, "/api/questions?tag=Vue&tag=go")
		if !slices.Equal(caseSensitive.ids, []int32{q3.ID}) || caseSensitive.total != 1 {
			t.Fatalf("tag=Vue&tag=go = %+v", caseSensitive)
		}

		// 同一タグの重複指定は重複を除去して正常に検索する
		duplicated := listQuestionIDs(t, e, "/api/questions?tag=Vue&tag=Vue&tag=TypeScript")
		if !slices.Equal(duplicated.ids, []int32{q2.ID, q1.ID}) || duplicated.total != 2 {
			t.Fatalf("duplicated tags = %+v", duplicated)
		}

		// 該当なし
		missing := listQuestionIDs(t, e, "/api/questions?tag=Vue&tag=Rust")
		if len(missing.ids) != 0 || missing.total != 0 {
			t.Fatalf("tag=Vue&tag=Rust = %+v", missing)
		}

		// 上限境界: 50 個のユニークなタグ / 50 個の重複タグ
		maxDistinct := listQuestionIDs(t, e, "/api/questions?"+strings.Join(fiftyTagParams, "&"))
		if !slices.Equal(maxDistinct.ids, []int32{q5.ID}) || maxDistinct.total != 1 {
			t.Fatalf("50 distinct tags = %+v", maxDistinct)
		}
		maxDup := listQuestionIDs(t, e, "/api/questions?"+strings.Join(fiftyDuplicateParams, "&"))
		if !slices.Equal(maxDup.ids, []int32{q4.ID, q1.ID}) || maxDup.total != 2 {
			t.Fatalf("50 duplicate tags = %+v", maxDup)
		}

		// 他フィルタ（author・category・fullText）との併用
		combined := listQuestionIDs(t, e, "/api/questions?tag=Vue&tag=TypeScript&author="+alice+"&category=programming&fullText=body1")
		if !slices.Equal(combined.ids, []int32{q1.ID}) || combined.total != 1 {
			t.Fatalf("combined multiple tags = %+v", combined)
		}
	})

	t.Run("sort=updated and sort=answers with tie breakers", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)

		q1 := postQuestion(t, e, alice, `{"title":"q1","body":"b1","category":"programming"}`)
		q2 := postQuestion(t, e, bob, `{"title":"q2","body":"b2","category":"programming"}`)
		q3 := postQuestion(t, e, carol, `{"title":"q3","body":"b3","category":"programming"}`)

		// q1 に回答 2 件、q2 に回答 1 件、q3 は 0 件
		a1 := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q1.ID), bob, `{"body":"a1"}`, http.StatusCreated))
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q1.ID), carol, `{"body":"a2"}`, http.StatusCreated)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q2.ID), alice, `{"body":"a3"}`, http.StatusCreated)

		// q3 のカテゴリ変更・タグ変更・クローズでは lastActivityAt が変わらないので updated 順は q2 -> q1 -> q3 のまま
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d", q3.ID), carol, `{"category":"relationship"}`, http.StatusOK)
		apiRequest(t, e, http.MethodPut, fmt.Sprintf("/api/questions/%d/tags", q3.ID), alice, `{"tags":["Go"]}`, http.StatusOK)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/close", q3.ID), carol, "", http.StatusOK)

		updatedOrder := listQuestionIDs(t, e, "/api/questions?sort=updated")
		if !slices.Equal(updatedOrder.ids, []int32{q2.ID, q1.ID, q3.ID}) {
			t.Fatalf("updated order = %v, want [%d %d %d]", updatedOrder.ids, q2.ID, q1.ID, q3.ID)
		}

		// q1 の回答を編集すると q1 が updated 最上位に上がる
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/answers/%d", a1.ID), bob, `{"body":"a1-edited"}`, http.StatusOK)
		updatedOrder = listQuestionIDs(t, e, "/api/questions?sort=updated")
		if !slices.Equal(updatedOrder.ids, []int32{q1.ID, q2.ID, q3.ID}) {
			t.Fatalf("updated order after answer edit = %v", updatedOrder.ids)
		}

		// q3（クローズ済み）の本文を編集すると q3 が updated 最上位に上がる
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d", q3.ID), carol, `{"body":"b3-edited"}`, http.StatusOK)
		updatedOrder = listQuestionIDs(t, e, "/api/questions?sort=updated")
		if !slices.Equal(updatedOrder.ids, []int32{q3.ID, q1.ID, q2.ID}) {
			t.Fatalf("updated order after question body edit = %v", updatedOrder.ids)
		}

		// answers 順: q1(2), q2(1), q3(0)
		answersOrder := listQuestionIDs(t, e, "/api/questions?sort=answers")
		if !slices.Equal(answersOrder.ids, []int32{q1.ID, q2.ID, q3.ID}) {
			t.Fatalf("answers order = %v", answersOrder.ids)
		}

		// 同回答数のタイブレーク（createdAt 降順）: q2(1) に同数になるよう q3 に回答 1 件を追加 -> q3(1), q2(1) は作成が新しい q3 が先
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q3.ID), alice, `{"body":"a4"}`, http.StatusCreated)
		answersOrder = listQuestionIDs(t, e, "/api/questions?sort=answers")
		if !slices.Equal(answersOrder.ids, []int32{q1.ID, q3.ID, q2.ID}) {
			t.Fatalf("answers order tie-break = %v", answersOrder.ids)
		}
	})
}

type listSummary struct {
	ids             []int32
	total           int32
	unansweredCount int32
}

func listQuestionIDs(t *testing.T, e *echo.Echo, path string) listSummary {
	t.Helper()
	page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
	var ids []int32
	for _, item := range page.Items {
		ids = append(ids, item.ID)
	}
	return listSummary{ids: ids, total: page.Total, unansweredCount: page.UnansweredCount}
}
