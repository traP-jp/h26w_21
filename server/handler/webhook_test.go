package handler_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

type recordingNotifier struct {
	messages chan string
}

func (n *recordingNotifier) Notify(_ context.Context, message string) error {
	n.messages <- message
	return nil
}

func (n *recordingNotifier) next(t *testing.T) string {
	t.Helper()
	select {
	case message := <-n.messages:
		return message
	case <-time.After(5 * time.Second):
		t.Fatal("notification was not sent")
		return ""
	}
}

func TestTraQWebhookNotifier(t *testing.T) {
	const secret = "webhook-secret"
	const message = "こんにちは\n> 引用"
	var gotPath, gotType, gotSignature, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotPath, gotType, gotSignature, gotBody = r.URL.Path, r.Header.Get("Content-Type"), r.Header.Get("X-TRAQ-Signature"), string(body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	notifier := handler.NewTraQWebhookNotifier(server.URL+"/api/v3/", "webhook-id", secret, nil)
	if err := notifier.Notify(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(message))
	if gotPath != "/api/v3/webhooks/webhook-id" || gotType != "text/plain; charset=utf-8" || gotBody != message || gotSignature != hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("request = path %q, type %q, signature %q, body %q", gotPath, gotType, gotSignature, gotBody)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer failing.Close()
	if err := handler.NewTraQWebhookNotifier(failing.URL, "missing", "", nil).Notify(context.Background(), message); err == nil {
		t.Fatal("Notify succeeded for a 404 response")
	}
}

func TestWebhookNotificationsWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	notifier := &recordingNotifier{messages: make(chan string, 4)}
	e := echo.New()
	h := handler.New(db).WithNotifier(notifier, "https://qa.example.com/")
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)

	question := postQuestion(t, e, alice, `{"title":"Go の質問","body":"1 行目\r\n\r\n3 行目\n","category":"programming"}`)
	wantQuestion := fmt.Sprintf(":regional_indicator_q: %sさんが質問「**[#%d](https://qa.example.com/questions/%d)** Go の質問」を作成しました\n\n> 1 行目\n>\n> 3 行目", alice, question.ID, question.ID)
	if got := notifier.next(t); got != wantQuestion {
		t.Fatalf("question notification = %q, want %q", got, wantQuestion)
	}

	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", question.ID), bob, `{"body":"回答です\n2 行目"}`, http.StatusCreated)
	wantAnswer := fmt.Sprintf(":a: %sさんが%sさんの質問「**[#%d](https://qa.example.com/questions/%d)** Go の質問」に回答しました\n\n> 回答です\n> 2 行目", bob, alice, question.ID, question.ID)
	if got := notifier.next(t); got != wantAnswer {
		t.Fatalf("answer notification = %q, want %q", got, wantAnswer)
	}

	// 失敗した投稿では通知しない。
	apiRequest(t, e, http.MethodPost, "/api/questions/2147483647/answers", bob, `{"body":"回答"}`, http.StatusNotFound)
	select {
	case message := <-notifier.messages:
		t.Fatalf("unexpected notification: %q", message)
	case <-time.After(200 * time.Millisecond):
	}
}
