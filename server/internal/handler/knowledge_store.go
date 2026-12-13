package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/cp-20/web-mini-template/server/internal/gen/openapi"
)

type storedPost struct {
	ID          openapi.PostId   `db:"id"`
	AuthorID    string           `db:"author_id"`
	DisplayName string           `db:"display_name"`
	Body        openapi.PostBody `db:"body"`
	CreatedAt   time.Time        `db:"created_at"`
	UpdatedAt   time.Time        `db:"updated_at"`
}

func (p storedPost) author() openapi.MemberProfile {
	return openapi.MemberProfile{TraqId: p.AuthorID, DisplayName: openapi.DisplayName(p.DisplayName)}
}

type storedQuestion struct {
	storedPost
	Title         openapi.QuestionTitle  `db:"title"`
	Status        openapi.QuestionStatus `db:"status"`
	Interested    bool                   `db:"interested"`
	InterestCount openapi.InterestCount  `db:"interest_count"`
}

func (q storedQuestion) listItem() openapi.QuestionListItem {
	return openapi.QuestionListItem{
		ID: q.ID, Title: q.Title, Status: q.Status, Author: q.author(),
		CreatedAt: openapi.UtcTimestamp(q.CreatedAt.UTC()), UpdatedAt: openapi.UtcTimestamp(q.UpdatedAt.UTC()),
		Interested: openapi.Interested(q.Interested), InterestCount: q.InterestCount,
	}
}

func (q storedQuestion) response() *openapi.Question {
	item := q.listItem()
	return &openapi.Question{
		ID: item.ID, Title: item.Title, Status: item.Status, Author: item.Author,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, Body: q.Body,
		Interested: item.Interested, InterestCount: item.InterestCount,
	}
}

type storedAnswer struct {
	storedPost
	QuestionID openapi.PostId `db:"question_id"`
}

func (a storedAnswer) response() *openapi.Answer {
	return &openapi.Answer{
		ID: a.ID, QuestionId: a.QuestionID, Body: a.Body, Author: a.author(),
		CreatedAt: openapi.UtcTimestamp(a.CreatedAt.UTC()), UpdatedAt: openapi.UtcTimestamp(a.UpdatedAt.UTC()),
	}
}

const questionColumns = `
	q.id, q.author_id, q.title, q.status, q.created_at, q.updated_at,
	COALESCE(p.display_name, q.author_id) AS display_name,
	(SELECT COUNT(*) FROM qa_question_interests i WHERE i.question_id = q.id) AS interest_count,
	EXISTS (SELECT 1 FROM qa_question_interests i WHERE i.question_id = q.id AND i.traq_id = ?) AS interested`

const answersWithProfile = `
	SELECT a.id, a.question_id, a.author_id, a.body, a.created_at, a.updated_at,
		COALESCE(p.display_name, a.author_id) AS display_name
	FROM qa_answers a LEFT JOIN qa_profiles p ON p.traq_id = a.author_id`

func readQuestion(ctx context.Context, tx *sqlx.Tx, id openapi.PostId, viewerID string) (storedQuestion, error) {
	var question storedQuestion
	err := tx.GetContext(ctx, &question, `
		SELECT `+questionColumns+`, q.body
		FROM qa_questions q LEFT JOIN qa_profiles p ON p.traq_id = q.author_id
		WHERE q.id = ?`, viewerID, id)
	return question, knowledgePostError(err, "Question not found")
}

func readAnswer(ctx context.Context, tx *sqlx.Tx, id openapi.PostId) (storedAnswer, error) {
	var answer storedAnswer
	err := tx.GetContext(ctx, &answer, answersWithProfile+` WHERE a.id = ?`, id)
	return answer, knowledgePostError(err, "Answer not found")
}

func knowledgePostError(err error, notFoundMessage string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, notFoundMessage)
	}
	return err
}

func inTransaction[T any](ctx context.Context, db *sqlx.DB, options *sql.TxOptions, run func(*sqlx.Tx) (T, error)) (T, error) {
	var empty T
	tx, err := db.BeginTxx(ctx, options)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	result, err := run(tx)
	if err != nil {
		return empty, err
	}
	if err := tx.Commit(); err != nil {
		return empty, err
	}
	return result, nil
}

var knowledgeReadSnapshot = sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
