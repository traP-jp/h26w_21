package handler

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultWebhookHTTPTimeout = 10 * time.Second
	// maxWebhookQuoteLength は通知に引用する本文の最大文字数。traQ のメッセージの上限（10000 文字）に収める。
	maxWebhookQuoteLength = 3000
)

// Notifier は、質問や回答の投稿をチャンネルなどに知らせる。
type Notifier interface {
	Notify(ctx context.Context, message string) error
}

// TraQWebhookNotifier は traQ の Webhook にメッセージを送る。
// secret を指定すると、本文の HMAC-SHA1 を X-TRAQ-Signature に付ける。
type TraQWebhookNotifier struct {
	endpoint string
	secret   string
	client   *http.Client
}

func NewTraQWebhookNotifier(apiBaseURL, webhookID, secret string, client *http.Client) *TraQWebhookNotifier {
	if client == nil {
		client = &http.Client{Timeout: defaultWebhookHTTPTimeout}
	}
	return &TraQWebhookNotifier{
		endpoint: strings.TrimRight(strings.TrimSpace(apiBaseURL), "/") + "/webhooks/" + strings.TrimSpace(webhookID),
		secret:   strings.TrimSpace(secret),
		client:   client,
	}
}

func (n *TraQWebhookNotifier) Notify(ctx context.Context, message string) error {
	body := []byte(message)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	if n.secret != "" {
		mac := hmac.New(sha1.New, []byte(n.secret))
		mac.Write(body)
		req.Header.Set("X-TRAQ-Signature", hex.EncodeToString(mac.Sum(nil)))
	}
	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("traQ webhook returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	return nil
}

// WithNotifier は、質問と回答の投稿を notifier に知らせるようにする。
// appBaseURL は通知に載せる質問へのリンクの起点（例: https://example.trap.show）。
func (h *Handler) WithNotifier(notifier Notifier, appBaseURL string) *Handler {
	h.notifier = notifier
	h.appBaseURL = strings.TrimRight(strings.TrimSpace(appBaseURL), "/")
	return h
}

// sendNotification はメッセージを別の goroutine で送る。投稿のレスポンスを待たせず、送れなくても投稿は成功のままにする。
func (h *Handler) sendNotification(message string) {
	if h.notifier == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), defaultWebhookHTTPTimeout)
		defer cancel()
		if err := h.notifier.Notify(ctx, message); err != nil {
			log.Printf("webhook: failed to send notification: %v", err)
		}
	}()
}

func (h *Handler) questionLink(id int32, title string) string {
	number := strconv.Itoa(int(id))
	url := h.appBaseURL + "/questions/" + number
	return "「**[#" + number + "](" + url + ")** " + title + "」"
}

func (h *Handler) notifyQuestionCreated(q Question) {
	if h.notifier == nil {
		return
	}
	h.sendNotification(":regional_indicator_q: " + q.Author.TraqID + "さんが質問" +
		h.questionLink(q.ID, q.Title) + "を作成しました\n\n" + quoteMarkdown(q.Body))
}

func (h *Handler) notifyAnswerCreated(answerAuthorID, questionAuthorID string, questionID int32, questionTitle, answerBody string) {
	if h.notifier == nil {
		return
	}
	h.sendNotification(":a: " + answerAuthorID + "さんが" + questionAuthorID + "さんの質問" +
		h.questionLink(questionID, questionTitle) + "に回答しました\n\n" + quoteMarkdown(answerBody))
}

// quoteMarkdown は本文のすべての行の先頭に「> 」を付けて引用にする。長すぎる本文は末尾を省く。
func quoteMarkdown(body string) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.TrimRight(body, " \t\n")
	if utf8.RuneCountInString(body) > maxWebhookQuoteLength {
		body = string([]rune(body)[:maxWebhookQuoteLength]) + "…"
	}
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if line == "" {
			lines[i] = ">"
		} else {
			lines[i] = "> " + line
		}
	}
	return strings.Join(lines, "\n")
}
