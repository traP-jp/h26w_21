package handler

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

const (
	maxTagLength             = 32
	maxQuestionTags          = 50
	maxSuggestionQueryLength = 32
	maxSuggestionLimit       = 50
	defaultSuggestionLimit   = 10
)

type TagList struct {
	Items []string `json:"items"`
}

type AuthorList struct {
	Items []MemberProfile `json:"items"`
}

func validateTag(tag string) error {
	if !utf8.ValidString(tag) {
		return badRequest("tag must be valid UTF-8")
	}
	runeLen := utf8.RuneCountInString(tag)
	if runeLen < 1 || runeLen > maxTagLength {
		return badRequest("tag must be between 1 and 32 characters")
	}
	if strings.HasPrefix(tag, "#") {
		return badRequest("tag must not start with #")
	}
	if strings.TrimSpace(tag) != tag {
		return badRequest("tag must not have leading or trailing whitespace")
	}
	if strings.ContainsAny(tag, "\r\n\u0085\u2028\u2029") {
		return badRequest("tag must not contain line breaks")
	}
	return nil
}

func validateTags(raw []*string) ([]string, error) {
	if len(raw) > maxQuestionTags {
		return nil, badRequest("tags must contain at most 50 items")
	}
	tags := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		if item == nil {
			return nil, badRequest("tags must not contain null")
		}
		if err := validateTag(*item); err != nil {
			return nil, err
		}
		if seen[*item] {
			return nil, badRequest("tags must not contain duplicates")
		}
		seen[*item] = true
		tags = append(tags, *item)
	}
	return tags, nil
}

func querySuggestionText(params url.Values, required bool) (string, bool, error) {
	values, ok := params["query"]
	if !ok {
		if required {
			return "", false, badRequest("query is required")
		}
		return "", false, nil
	}
	if len(values) != 1 {
		return "", false, badRequest("query must be specified once")
	}
	if err := checkText("query", values[0], maxSuggestionQueryLength); err != nil {
		return "", false, err
	}
	return strings.TrimSpace(values[0]), true, nil
}

func querySuggestionLimit(params url.Values, fallback int32, hasFallback bool) (int32, bool, error) {
	if _, ok := params["limit"]; !ok {
		return fallback, hasFallback, nil
	}
	limit, err := queryInt(params, "limit", fallback, 1, maxSuggestionLimit)
	if err != nil {
		return 0, false, err
	}
	return limit, true, nil
}

// ListTags は GET /api/tags。使用中のタグ一覧または入力補完候補を返す。
func (h *Handler) ListTags(c echo.Context) error {
	params, err := parseQueryParams(c)
	if err != nil {
		return err
	}
	queryText, hasQuery, err := querySuggestionText(params, false)
	if err != nil {
		return err
	}
	limit, hasLimit, err := querySuggestionLimit(params, defaultSuggestionLimit, hasQuery)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	var rows []string
	if hasQuery {
		if err := h.db.SelectContext(ctx, &rows, `
			SELECT DISTINCT tag
			FROM qa_question_tags
			ORDER BY tag ASC`); err != nil {
			return err
		}
		needle := normalizeFullText(queryText)
		items := make([]string, 0, min(len(rows), int(limit)))
		for _, tag := range rows {
			if strings.Contains(normalizeFullText(tag), needle) {
				items = append(items, tag)
				if int32(len(items)) >= limit {
					break
				}
			}
		}
		return c.JSON(http.StatusOK, TagList{Items: items})
	}
	if hasLimit {
		err = h.db.SelectContext(ctx, &rows, `
			SELECT DISTINCT tag
			FROM qa_question_tags
			ORDER BY tag ASC
			LIMIT ?`, limit)
	} else {
		err = h.db.SelectContext(ctx, &rows, `
			SELECT DISTINCT tag
			FROM qa_question_tags
			ORDER BY tag ASC`)
	}
	if err != nil {
		return err
	}
	if rows == nil {
		rows = []string{}
	}
	return c.JSON(http.StatusOK, TagList{Items: rows})
}

// ListAuthors は GET /api/authors。質問を投稿した部員から入力補完候補を返す。
func (h *Handler) ListAuthors(c echo.Context) error {
	params, err := parseQueryParams(c)
	if err != nil {
		return err
	}
	queryText, _, err := querySuggestionText(params, true)
	if err != nil {
		return err
	}
	limit, _, err := querySuggestionLimit(params, defaultSuggestionLimit, true)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	var rows []struct {
		TraqID      string `db:"traq_id"`
		DisplayName string `db:"display_name"`
	}
	err = h.db.SelectContext(ctx, &rows, `
		SELECT authors.traq_id, COALESCE(p.display_name, authors.traq_id) AS display_name
		FROM (SELECT DISTINCT author_id AS traq_id FROM qa_questions) authors
		LEFT JOIN qa_profiles p ON p.traq_id = authors.traq_id
		ORDER BY authors.traq_id ASC`)
	if err != nil {
		return err
	}
	needle := normalizeFullText(queryText)
	items := make([]MemberProfile, 0, min(len(rows), int(limit)))
	for _, row := range rows {
		if strings.Contains(normalizeFullText(row.TraqID), needle) || strings.Contains(normalizeFullText(row.DisplayName), needle) {
			items = append(items, MemberProfile{TraqID: row.TraqID, DisplayName: row.DisplayName})
			if int32(len(items)) >= limit {
				break
			}
		}
	}
	return c.JSON(http.StatusOK, AuthorList{Items: items})
}

type replaceQuestionTagsRequest struct {
	Tags *[]*string `json:"tags"`
}

// ReplaceQuestionTags は PUT /api/questions/:questionId/tags。質問のタグを置き換える。
func (h *Handler) ReplaceQuestionTags(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	var req replaceQuestionTagsRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	if req.Tags == nil {
		return badRequest("tags is required")
	}
	nextTags, err := validateTags(*req.Tags)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var saved questionRow
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var existingID int32
		if err := tx.GetContext(ctx, &existingID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, id); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		var currentTags []string
		if err := tx.SelectContext(ctx, &currentTags, `
			SELECT tag FROM qa_question_tags WHERE question_id = ? ORDER BY position ASC`, id); err != nil {
			return err
		}
		if !slices.Equal(currentTags, nextTags) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM qa_question_tags WHERE question_id = ?`, id); err != nil {
				return err
			}
			if err := insertQuestionTags(ctx, tx, id, nextTags); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE qa_questions SET updated_at = UTC_TIMESTAMP(6) WHERE id = ?`, id); err != nil {
				return err
			}
		}
		saved, err = readQuestion(ctx, tx, id, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, saved.question())
}

func insertQuestionTags(ctx context.Context, tx *sqlx.Tx, questionID int32, tags []string) error {
	if len(tags) == 0 {
		return nil
	}
	placeholders := make([]string, 0, len(tags))
	args := make([]any, 0, len(tags)*3)
	for i, tag := range tags {
		placeholders = append(placeholders, `(?, ?, ?)`)
		args = append(args, questionID, i, tag)
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO qa_question_tags (question_id, position, tag) VALUES `+strings.Join(placeholders, `, `), args...)
	return err
}

func loadQuestionTags(ctx context.Context, tx *sqlx.Tx, questionIDs []int32) (map[int32][]string, error) {
	result := make(map[int32][]string, len(questionIDs))
	if len(questionIDs) == 0 {
		return result, nil
	}
	query, args, err := sqlx.In(`
		SELECT question_id, tag FROM qa_question_tags
		WHERE question_id IN (?)
		ORDER BY question_id ASC, position ASC`, questionIDs)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		QuestionID int32  `db:"question_id"`
		Tag        string `db:"tag"`
	}
	if err := tx.SelectContext(ctx, &rows, tx.Rebind(query), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.QuestionID] = append(result[row.QuestionID], row.Tag)
	}
	return result, nil
}
