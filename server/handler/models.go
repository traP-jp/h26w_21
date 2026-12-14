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
	ID            int32         `json:"id"`
	Title         string        `json:"title"`
	Category      string        `json:"category"`
	Status        string        `json:"status"`
	Author        MemberProfile `json:"author"`
	CreatedAt     string        `json:"createdAt"`
	UpdatedAt     string        `json:"updatedAt"`
	Interested    bool          `json:"interested"`
	InterestCount int32         `json:"interestCount"`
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

type QuestionStatusUpdate struct {
	Question
	Permissions QuestionPermissions `json:"permissions"`
}

type QuestionPermissions struct {
	CanEdit         bool `json:"canEdit"`
	CanChangeStatus bool `json:"canChangeStatus"`
}

type QuestionPage struct {
	Items    []QuestionListItem `json:"items"`
	Page     int32              `json:"page"`
	PageSize int32              `json:"pageSize"`
	Total    int32              `json:"total"`
}

type QuestionInterest struct {
	ID            int32 `json:"id"`
	Interested    bool  `json:"interested"`
	InterestCount int32 `json:"interestCount"`
}

type InterestedMembers struct {
	Items []MemberProfile `json:"items"`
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
	ID            int32     `db:"id"`
	AuthorID      string    `db:"author_id"`
	DisplayName   string    `db:"display_name"`
	Title         string    `db:"title"`
	Body          string    `db:"body"`
	Category      string    `db:"category"`
	Status        string    `db:"status"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
	Interested    bool      `db:"interested"`
	InterestCount int32     `db:"interest_count"`
}

func (q questionRow) listItem() QuestionListItem {
	return QuestionListItem{
		ID:            q.ID,
		Title:         q.Title,
		Category:      q.Category,
		Status:        q.Status,
		Author:        MemberProfile{DisplayName: q.DisplayName, TraqID: q.AuthorID},
		CreatedAt:     formatTimestamp(q.CreatedAt),
		UpdatedAt:     formatTimestamp(q.UpdatedAt),
		Interested:    q.Interested,
		InterestCount: q.InterestCount,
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

const questionColumns = `q.id, q.author_id, COALESCE(p.display_name, q.author_id) AS display_name,
		q.title, q.category, q.status, q.created_at, q.updated_at,
		(SELECT COUNT(*) FROM qa_question_interests i WHERE i.question_id = q.id) AS interest_count,
		EXISTS (SELECT 1 FROM qa_question_interests i WHERE i.question_id = q.id AND i.traq_id = ?) AS interested`

const questionsWithProfile = `
	FROM qa_questions q LEFT JOIN qa_profiles p ON p.traq_id = q.author_id`

const selectAnswers = `
	SELECT a.id, a.question_id, a.author_id, COALESCE(p.display_name, a.author_id) AS display_name,
		a.body, a.created_at, a.updated_at
	FROM qa_answers a LEFT JOIN qa_profiles p ON p.traq_id = a.author_id`

func readQuestion(ctx context.Context, tx *sqlx.Tx, id int32, viewerID string) (questionRow, error) {
	var row questionRow
	err := tx.GetContext(ctx, &row, `SELECT `+questionColumns+`, q.body`+questionsWithProfile+` WHERE q.id = ?`, viewerID, id)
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
