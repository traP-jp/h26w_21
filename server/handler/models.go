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

type MemberProfileDetail struct {
	DisplayName string `json:"displayName"`
	TraqID      string `json:"traqId"`
	Bio         string `json:"bio"`
}

type QuestionListItem struct {
	ID             int32         `json:"id"`
	Title          string        `json:"title"`
	Status         string        `json:"status"`
	Category       string        `json:"category"`
	Tags           []string      `json:"tags"`
	AnswerCount    int32         `json:"answerCount"`
	Author         MemberProfile `json:"author"`
	CreatedAt      string        `json:"createdAt"`
	UpdatedAt      string        `json:"updatedAt"`
	LastActivityAt string        `json:"lastActivityAt"`
	Interested     bool          `json:"interested"`
	InterestCount  int32         `json:"interestCount"`
}

type Question struct {
	ID             int32           `json:"id"`
	Title          string          `json:"title"`
	Body           string          `json:"body"`
	Status         string          `json:"status"`
	Category       string          `json:"category"`
	Tags           []string        `json:"tags"`
	AnswerCount    int32           `json:"answerCount"`
	Author         MemberProfile   `json:"author"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
	LastActivityAt string          `json:"lastActivityAt"`
	Interested     bool            `json:"interested"`
	InterestCount  int32           `json:"interestCount"`
	Stamps         []StampReaction `json:"stamps"`
}

type QuestionDetail struct {
	Question
	Answers     []AnswerDetail      `json:"answers"`
	Permissions QuestionPermissions `json:"permissions"`
}

type ClosedQuestion struct {
	Question
	Permissions QuestionPermissions `json:"permissions"`
}

type QuestionPermissions struct {
	IsAuthor bool `json:"isAuthor"`
	CanClose bool `json:"canClose"`
}

type QuestionPage struct {
	Items           []Question `json:"items"`
	Page            int32      `json:"page"`
	PageSize        int32      `json:"pageSize"`
	Total           int32      `json:"total"`
	UnansweredCount int32      `json:"unansweredCount"`
}

type QuestionReactions struct {
	Interested    bool            `json:"interested"`
	InterestCount int32           `json:"interestCount"`
	Stamps        []StampReaction `json:"stamps"`
}

type StampReactionMember struct {
	Member MemberProfile `json:"member"`
	Count  int32         `json:"count"`
}

type StampReaction struct {
	StampID string                `json:"stampId"`
	Count   int32                 `json:"count"`
	Stamped bool                  `json:"stamped"`
	Members []StampReactionMember `json:"members"`
}

type AnswerReactions struct {
	Hearted bool            `json:"hearted"`
	Stamps  []StampReaction `json:"stamps"`
}

type Answer struct {
	ID         int32           `json:"id"`
	QuestionID int32           `json:"questionId"`
	Body       string          `json:"body"`
	Author     MemberProfile   `json:"author"`
	CreatedAt  string          `json:"createdAt"`
	UpdatedAt  string          `json:"updatedAt"`
	Reactions  AnswerReactions `json:"reactions"`
}

type AnswerDetail struct {
	Answer
	Permissions AnswerPermissions `json:"permissions"`
}

type AnswerPermissions struct {
	IsAuthor bool `json:"isAuthor"`
}

type FileMeta struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	MIME        string          `json:"mime"`
	Size        int64           `json:"size"`
	Uploader    MemberProfile   `json:"uploader"`
	CreatedAt   string          `json:"createdAt"`
	Permissions FilePermissions `json:"permissions"`
}

type FilePermissions struct {
	CanDelete bool `json:"canDelete"`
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
	ID             int32           `db:"id"`
	AuthorID       string          `db:"author_id"`
	DisplayName    string          `db:"display_name"`
	Title          string          `db:"title"`
	Body           string          `db:"body"`
	Category       string          `db:"category"`
	Status         string          `db:"status"`
	CreatedAt      time.Time       `db:"created_at"`
	UpdatedAt      time.Time       `db:"updated_at"`
	LastActivityAt time.Time       `db:"last_activity_at"`
	AnswerCount    int32           `db:"answer_count"`
	Interested     bool            `db:"interested"`
	InterestCount  int32           `db:"interest_count"`
	Tags           []string        `db:"-"`
	Stamps         []StampReaction `db:"-"`
}

func (q questionRow) question() Question {
	tags := q.Tags
	if tags == nil {
		tags = []string{}
	}
	stamps := q.Stamps
	if stamps == nil {
		stamps = []StampReaction{}
	}
	return Question{
		ID:             q.ID,
		Title:          q.Title,
		Body:           q.Body,
		Status:         q.Status,
		Category:       q.Category,
		Tags:           tags,
		AnswerCount:    q.AnswerCount,
		Author:         MemberProfile{DisplayName: q.DisplayName, TraqID: q.AuthorID},
		CreatedAt:      formatTimestamp(q.CreatedAt),
		UpdatedAt:      formatTimestamp(q.UpdatedAt),
		LastActivityAt: formatTimestamp(q.LastActivityAt),
		Interested:     q.Interested,
		InterestCount:  q.InterestCount,
		Stamps:         stamps,
	}
}

type answerRow struct {
	ID          int32     `db:"id"`
	QuestionID  int32     `db:"question_id"`
	AuthorID    string    `db:"author_id"`
	DisplayName string    `db:"display_name"`
	Body        string    `db:"body"`
	Hearted     bool      `db:"hearted"`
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
		Reactions:  AnswerReactions{Hearted: a.Hearted, Stamps: []StampReaction{}},
	}
}

const questionColumns = `q.id, q.author_id, COALESCE(p.display_name, q.author_id) AS display_name,
		q.title, q.body, q.category, q.status, q.created_at, q.updated_at, q.last_activity_at,
		(SELECT COUNT(*) FROM qa_answers a WHERE a.question_id = q.id) AS answer_count,
		(SELECT COUNT(*) FROM qa_question_interests i WHERE i.question_id = q.id) AS interest_count,
		EXISTS (SELECT 1 FROM qa_question_interests i WHERE i.question_id = q.id AND i.traq_id = ?) AS interested`

const questionsWithProfile = `
	FROM qa_questions q LEFT JOIN qa_profiles p ON p.traq_id = q.author_id`

const selectAnswers = `
	SELECT a.id, a.question_id, a.author_id, COALESCE(p.display_name, a.author_id) AS display_name,
		a.body, a.hearted, a.created_at, a.updated_at
	FROM qa_answers a LEFT JOIN qa_profiles p ON p.traq_id = a.author_id`

func dbNow(ctx context.Context, tx *sqlx.Tx) (time.Time, error) {
	var now time.Time
	err := tx.GetContext(ctx, &now, `SELECT UTC_TIMESTAMP(6)`)
	return now, err
}

func readQuestion(ctx context.Context, tx *sqlx.Tx, id int32, viewerID string) (questionRow, error) {
	var row questionRow
	err := tx.GetContext(ctx, &row, `SELECT `+questionColumns+questionsWithProfile+` WHERE q.id = ?`, viewerID, id)
	if err != nil {
		return row, notFoundIfNoRows(err, "Question not found")
	}
	tagsByQuestion, err := loadQuestionTags(ctx, tx, []int32{id})
	if err != nil {
		return row, err
	}
	row.Tags = tagsByQuestion[id]
	stampsByQuestion, err := loadQuestionStamps(ctx, tx, []int32{id}, viewerID)
	if err != nil {
		return row, err
	}
	row.Stamps = stampsByQuestion[id]
	return row, nil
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
