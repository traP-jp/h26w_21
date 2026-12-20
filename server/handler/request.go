package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v4"
)

const (
	maxDisplayNameLength = 32
	maxBioLength         = 1000
	maxTitleLength       = 120
	maxBodyLength        = 20000
	maxPageSize          = 100
	defaultPageSize      = 20
	// 本文 20,000 文字がすべて 4 バイト文字でも収まり、それ以上の巨大なボディは読まない。
	maxRequestBytes = 1 << 20
)

var (
	likeEscaper = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func badRequest(message string) error {
	return echo.NewHTTPError(http.StatusBadRequest, message)
}

func allowedJSONFields(t reflect.Type, allowed map[string]bool) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for field := range t.Fields() {
		if field.PkgPath != "" && !field.Anonymous {
			continue
		}
		tag := field.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name == "" && field.Anonymous {
			allowedJSONFields(field.Type, allowed)
			continue
		}
		if name == "" {
			name = field.Name
		}
		allowed[name] = true
	}
}

// bindJSON はリクエストボディの JSON オブジェクトを dst に読み込む。
// 次の場合は 400 を返す。
//   - JSON として読めない、またはオブジェクトでない（null を含む）
//   - いずれかの項目の値が null
//   - dst にない項目を含む（フィールド名は大文字・小文字を区別する）
func bindJSON(c echo.Context, dst any) error {
	raw, err := io.ReadAll(io.LimitReader(c.Request().Body, maxRequestBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxRequestBytes {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "Request body is too large")
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return badRequest("Request body must be a JSON object")
	}
	allowed := make(map[string]bool)
	allowedJSONFields(reflect.TypeOf(dst), allowed)
	for name, value := range fields {
		if !allowed[name] {
			return badRequest("Request body has an unknown field: " + name)
		}
		if string(bytes.TrimSpace(value)) == "null" {
			return badRequest(name + " must not be null")
		}
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return badRequest("Request body has an unknown or invalid field")
	}
	return nil
}

// checkText は、文字列が有効な UTF-8 かつ 1 文字以上 maxLength 文字以下で、空白以外の文字を含むか確認する。
// 文字数は Unicode のコードポイントで数える。
func checkText(name, value string, maxLength int) error {
	if !utf8.ValidString(value) {
		return badRequest(name + " must be valid UTF-8")
	}
	if utf8.RuneCountInString(value) > maxLength {
		return badRequest(name + " must be at most " + strconv.Itoa(maxLength) + " characters")
	}
	if strings.TrimSpace(value) == "" {
		return badRequest(name + " must contain a non-whitespace character")
	}
	return nil
}

// checkBody は、本文が有効な UTF-8 かつ 1 文字以上 maxBodyLength 文字以下か確認する。
// 空白文字のみで構成された文字列も許可する。文字数は Unicode のコードポイントで数える。
func checkBody(value string) error {
	if !utf8.ValidString(value) {
		return badRequest("body must be valid UTF-8")
	}
	if value == "" {
		return badRequest("body must not be empty")
	}
	if utf8.RuneCountInString(value) > maxBodyLength {
		return badRequest("body must be at most " + strconv.Itoa(maxBodyLength) + " characters")
	}
	return nil
}

// checkBio は、文字列が有効な UTF-8 かつ maxBioLength 文字以下か確認する。
// 空文字列や空白のみの文字列も許可する。文字数は Unicode のコードポイントで数える。
func checkBio(value string) error {
	if !utf8.ValidString(value) {
		return badRequest("bio must be valid UTF-8")
	}
	if utf8.RuneCountInString(value) > maxBioLength {
		return badRequest("bio must be at most " + strconv.Itoa(maxBioLength) + " characters")
	}
	return nil
}

// pathID はパスパラメーター name を、正の 32 ビット整数の ID として読み取る。
func pathID(c echo.Context, name string) (int32, error) {
	id, err := strconv.ParseInt(c.Param(name), 10, 32)
	if err != nil || id < 1 {
		return 0, badRequest(name + " must be an integer from 1 to " + strconv.Itoa(math.MaxInt32))
	}
	return int32(id), nil
}

// parseQueryParams は RawQuery をパースし、不正なパーセントエンコーディング等があれば 400 を返す。
func parseQueryParams(c echo.Context) (url.Values, error) {
	values, err := url.ParseQuery(c.Request().URL.RawQuery)
	if err != nil {
		return nil, badRequest("Invalid query string")
	}
	return values, nil
}

// queryInt はクエリパラメーター name を min 以上 max 以下の整数として読み取る。
// 指定がなければ fallback を返す。空文字や複数指定は 400 を返す。
func queryInt(params url.Values, name string, fallback, min, max int32) (int32, error) {
	values, ok := params[name]
	if !ok {
		return fallback, nil
	}
	if len(values) != 1 || values[0] == "" {
		return 0, badRequest(name + " must be an integer from " + strconv.Itoa(int(min)) + " to " + strconv.Itoa(int(max)) + ", specified once")
	}
	value, err := strconv.ParseInt(values[0], 10, 32)
	if err != nil || int32(value) < min || int32(value) > max {
		return 0, badRequest(name + " must be an integer from " + strconv.Itoa(int(min)) + " to " + strconv.Itoa(int(max)))
	}
	return int32(value), nil
}

// escapeLike は SQL の LIKE 句で '!' をエスケープ文字として使うために、'!', '%', '_' をエスケープする。
func escapeLike(s string) string {
	return likeEscaper.Replace(s)
}
