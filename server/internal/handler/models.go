package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

// レスポンスの JSON。形は openapi/openapi.yaml の components/schemas に合わせる。
// 埋め込んだ struct の項目は、JSON では同じ階層に並ぶ。

type MemberProfile struct {
	DisplayName string `json:"displayName"`
	TraqID      string `json:"traqId"`
}

type QuestionListItem struct {
	ID        int32         `json:"id"`
	Title     string        `json:"title"`
	Status    string        `json:"status"`
	Author    MemberProfile `json:"author"`
	CreatedAt string        `json:"createdAt"`
	UpdatedAt string        `json:"updatedAt"`
}

type Question struct {
	QuestionListItem
	Body string `json:"body"`
}

type QuestionDetail struct {
	Question
	Answers     []AnswerDetail      `json:"answers"`
	Permissions QuestionPermissions `json:"permissions"`
}

type QuestionPermissions struct {
	CanEdit         bool `json:"canEdit"`
	CanChangeStatus bool `json:"canChangeStatus"`
}

type QuestionPage struct {
	Items      []QuestionListItem `json:"items"`
	Page       int32              `json:"page"`
	PageSize   int32              `json:"pageSize"`
	TotalCount int32              `json:"totalCount"`
}

type Answer struct {
	ID         int32         `json:"id"`
	QuestionID int32         `json:"questionId"`
	Body       string        `json:"body"`
	Author     MemberProfile `json:"author"`
	CreatedAt  string        `json:"createdAt"`
	UpdatedAt  string        `json:"updatedAt"`
}

type AnswerDetail struct {
	Answer
	Permissions AnswerPermissions `json:"permissions"`
}

type AnswerPermissions struct {
	CanEdit bool `json:"canEdit"`
}

const (
	statusOpen   = "open"
	statusClosed = "closed"
)

// timestampLayout は UTC の RFC 3339 形式で、小数秒をマイクロ秒まで出す。
const timestampLayout = "2006-01-02T15:04:05.000000Z07:00"

func formatTimestamp(t time.Time) string {
	return t.UTC().Format(timestampLayout)
}

// DB から読んだ行。表示名は qa_profiles に未登録なら traQ ID になる。

type questionRow struct {
	ID          int32     `db:"id"`
	AuthorID    string    `db:"author_id"`
	DisplayName string    `db:"display_name"`
	Title       string    `db:"title"`
	Body        string    `db:"body"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (q questionRow) listItem() QuestionListItem {
	return QuestionListItem{
		ID:        q.ID,
		Title:     q.Title,
		Status:    q.Status,
		Author:    MemberProfile{DisplayName: q.DisplayName, TraqID: q.AuthorID},
		CreatedAt: formatTimestamp(q.CreatedAt),
		UpdatedAt: formatTimestamp(q.UpdatedAt),
	}
}

func (q questionRow) question() Question {
	return Question{QuestionListItem: q.listItem(), Body: q.Body}
}

type answerRow struct {
	ID          int32     `db:"id"`
	QuestionID  int32     `db:"question_id"`
	AuthorID    string    `db:"author_id"`
	DisplayName string    `db:"display_name"`
	Body        string    `db:"body"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (a answerRow) answer() Answer {
	return Answer{
		ID:         a.ID,
		QuestionID: a.QuestionID,
		Body:       a.Body,
		Author:     MemberProfile{DisplayName: a.DisplayName, TraqID: a.AuthorID},
		CreatedAt:  formatTimestamp(a.CreatedAt),
		UpdatedAt:  formatTimestamp(a.UpdatedAt),
	}
}

const selectQuestions = `
	SELECT q.id, q.author_id, COALESCE(p.display_name, q.author_id) AS display_name,
		q.title, q.body, q.status, q.created_at, q.updated_at
	FROM qa_questions q LEFT JOIN qa_profiles p ON p.traq_id = q.author_id`

const selectAnswers = `
	SELECT a.id, a.question_id, a.author_id, COALESCE(p.display_name, a.author_id) AS display_name,
		a.body, a.created_at, a.updated_at
	FROM qa_answers a LEFT JOIN qa_profiles p ON p.traq_id = a.author_id`

func readQuestion(ctx context.Context, tx *sqlx.Tx, id int32) (questionRow, error) {
	var row questionRow
	err := tx.GetContext(ctx, &row, selectQuestions+` WHERE q.id = ?`, id)
	return row, notFoundIfNoRows(err, "Question not found")
}

func readAnswer(ctx context.Context, tx *sqlx.Tx, id int32) (answerRow, error) {
	var row answerRow
	err := tx.GetContext(ctx, &row, selectAnswers+` WHERE a.id = ?`, id)
	return row, notFoundIfNoRows(err, "Answer not found")
}

func notFoundIfNoRows(err error, message string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, message)
	}
	return err
}
