// OpenAPI から生成した Go コードのコメントを日本語にする。
package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var translations = map[string]string{
	"Add Labeler to context.":                                               "コンテキストに Labeler を追加する。",
	"Add attributes from config.":                                           "設定で指定した属性を追加する。",
	"AllValues returns all QuestionStatus values.":                          "AllValues は QuestionStatus の全値を返す。",
	"Bits of fields which would be set are actually bits of missed fields.": "ここで立っているビットは、不足しているフィールドに対応する。",
	"Close in reverse order, to match defer behavior.":                      "defer と同じ挙動になるよう、逆順に閉じる。",
	"Create a task.": "タスクを作成する。",
	"Get feed rows joined across tasks/projects/members.": "tasks、projects、members の各テーブルを結合し、フィードの行を取得する。",
	"Get members.": "部員を取得する。",
	"Get returns value and boolean that denotes whether value was set.":                      "Get は値と、その値が設定されているかを示す真偽値を返す。",
	"If XOR result is not zero, result is not equal to expected, so some fields are missed.": "XOR の結果が 0 以外なら、期待したビットと一致せず、必須フィールドが不足している。",
	"Increment request counter.":             "リクエスト数を 1 増やす。",
	"Leaf node.":                             "葉ノード。",
	"Leaf parameter, slashes are prohibited": "末尾のパスパラメーターにスラッシュは使えない。",
	"Mask only required fields and check equality to mask using XOR.": "必須フィールドのビットだけを取り出し、XOR でマスクと一致するか確認する。",
	"Merged schema.": "統合したスキーマ。",
	"Or returns value if set, or given parameter if does not.": "Or は値が設定されていればその値を返し、未設定なら引数を返す。",
	"Recreate schema and seed sample data.":                    "スキーマを再作成し、サンプルデータを投入する。",
	"Reset bit.":                                               "ビットをクリアする。",
	"Reset the body to allow for downstream reading.":          "後続の処理でも読み取れるように本文を元に戻す。",
	"Reset unsets value.":                                      "Reset は値を未設定にする。",
	"Run stopwatch.":                                           "処理時間の計測を開始する。",
	"SetTo sets value to v.":                                   "SetTo は値に v を設定する。",
	"Span Status MUST be left unset if HTTP status code was in the 1xx, 2xx or 3xx ranges,":              "HTTP ステータスコードが 1xx、2xx、3xx のいずれかなら、原則としてスパンのステータスは設定しない。",
	"unless there was another error (e.g., network error receiving the response body; or 3xx codes with": "レスポンス本文の受信中にネットワークエラーが起きたり、3xx でリダイレクト回数の",
	"max redirects exceeded), in which case status MUST be set to Error.":                                "上限を超えたりした場合は、スパンのステータスを Error に設定する必要がある。",
	"Start a span for this request.":   "このリクエストのスパンを開始する。",
	"Track stage for error reporting.": "エラー報告に備えて処理段階を記録する。",
	"TraQ の固定アカウント名。.":                 "部員を識別する固定の traQ アカウント名。",
	"Try to use constant string.":      "定数文字列の使用を試みる。",
	"Use floating point division here for higher precision (instead of Millisecond method).": "精度を上げるため、Millisecond メソッドの代わりに浮動小数点数で除算する。",
	"Validate properties count.":               "プロパティ数を検証する。",
	"Validate required fields.":                "必須フィールドを検証する。",
	"Validate response.":                       "レスポンスを検証する。",
	"encodeFields encodes fields.":             "encodeFields は各フィールドをエンコードする。",
	"setDefaults set default value of fields.": "setDefaults は各フィールドの既定値を設定する。",
}

type commentPattern struct {
	pattern     *regexp.Regexp
	translation string
}

var patterns = []commentPattern{
	{regexp.MustCompile(`^(\w+) invokes (\w+) operation\.$`), `$1 は $2 オペレーションを呼び出す。`},
	{regexp.MustCompile(`^(\w+) implements (\w+) operation\.$`), `$1 は $2 オペレーションを実装する。`},
	{regexp.MustCompile(`^(\w+) handles (\w+) operation\.$`), `$1 は $2 オペレーションを処理する。`},
	{regexp.MustCompile(`^(\w+) implements (\w+\.\w+)\.$`), `$1 は $2 を実装する。`},
	{regexp.MustCompile(`^(\w+) is parameters of (\w+) operation\.$`), `$1 は $2 オペレーションのパラメーターを表す。`},
	{regexp.MustCompile(`^(Get\w+) returns the value of (\w+)\.$`), `$1 は $2 の値を返す。`},
	{regexp.MustCompile(`^(Set\w+) sets the value of (\w+)\.$`), `$1 は $2 の値を設定する。`},
	{regexp.MustCompile(`^Encode encodes (\w+) as json\.$`), `Encode は $1 を JSON にエンコードする。`},
	{regexp.MustCompile(`^Decode decodes (\w+) from json\.$`), `Decode は JSON から $1 をデコードする。`},
	{regexp.MustCompile(`^(NewOpt\w+) returns new (Opt\w+) with value set to v\.$`), `$1 は値に v を設定した新しい $2 を返す。`},
	{regexp.MustCompile(`^(Opt\w+) is optional (\w+)\.$`), `$1 は省略可能な $2 を表す。`},
	{regexp.MustCompile(`^IsSet returns true if (Opt\w+) was set\.$`), `IsSet は $1 に値が設定されていれば true を返す。`},
	{regexp.MustCompile(`^Encode ("\w+") parameter\.$`), `パラメーター $1 をエンコードする。`},
	{regexp.MustCompile(`^Decode path: (\w+)\.$`), `パスパラメーター $1 をデコードする。`},
	{regexp.MustCompile(`^Decode query: (\w+)\.$`), `クエリパラメーター $1 をデコードする。`},
	{regexp.MustCompile(`^Set default value for query: (\w+)\.$`), `クエリパラメーター $1 に既定値を設定する。`},
	{regexp.MustCompile(`^Ref: (#/\S+)$`), `参照先 $1`},
	{regexp.MustCompile(`^Code (\d{3})\.$`), `HTTP ステータスコード $1。`},
	{regexp.MustCompile(`^Prefix: ("[^"]*")$`), `接頭辞 $1`},
	{regexp.MustCompile(`^Param: ("\w+")$`), `パスパラメーター $1`},
	{regexp.MustCompile(`^Match until ("[^"]*")$`), `$1 まで照合する。`},
}

func main() {
	files, err := filepath.Glob("oas_*_gen.go")
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range files {
		if err := localizeFile(name); err != nil {
			log.Fatal(err)
		}
	}
}

func localizeFile(name string) error {
	source, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, name, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	var result bytes.Buffer
	last := 0
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if translated, ok := translateComment(comment.Text); ok {
				start := positions.Position(comment.Pos()).Offset
				result.Write(source[last:start])
				result.WriteString(translated)
				last = positions.Position(comment.End()).Offset
			}
		}
	}
	if last == 0 {
		return nil
	}
	result.Write(source[last:])
	return os.WriteFile(name, result.Bytes(), 0o644)
}

func translateComment(comment string) (string, bool) {
	message, ok := strings.CutPrefix(comment, "// ")
	if !ok {
		return comment, false
	}
	if translation, ok := translations[message]; ok {
		return "// " + translation, true
	}
	for _, pattern := range patterns {
		if pattern.pattern.MatchString(message) {
			return "// " + pattern.pattern.ReplaceAllString(message, pattern.translation), true
		}
	}
	return comment, false
}
