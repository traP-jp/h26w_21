package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// embedding-server の /v1/embeddings/text が受け付ける最大文字数（Unicode コードポイント数）。
	maxEmbeddingInputRunes = 8192
	// FakeEmbedder が生成する次元数。
	fakeEmbeddingDimensions = 64
	// Embedding API のレスポンス最大サイズ（4096 次元 float JSON でも十分収まる上限）。
	maxEmbeddingResponseBytes = 4 << 20
	// エラーログに含めるレスポンス本文の最大文字数。
	maxEmbeddingErrorBodyRunes = 512
)

// Embedder はテキストを正規化済みの埋め込みベクトルに変換する。
type Embedder interface {
	EmbedText(ctx context.Context, text string) ([]float32, error)
}

// retryAfterError は Retry-After を伴う一時的なエラーを表す。
type retryAfterError struct {
	retryAfter time.Duration
	err        error
}

func (e *retryAfterError) Error() string {
	return e.err.Error()
}

func (e *retryAfterError) Unwrap() error {
	return e.err
}

// nonRetryableError は同じ入力で再試行しても成功しない恒久的なエラーを表す。
type nonRetryableError struct {
	err error
}

func (e *nonRetryableError) Error() string {
	return e.err.Error()
}

func (e *nonRetryableError) Unwrap() error {
	return e.err
}

func isNonRetryableError(err error) bool {
	var target *nonRetryableError
	return errors.As(err, &target)
}

// HTTPEmbedder は部内 embedding-server のテキスト専用エンドポイント（POST /v1/embeddings/text）を呼び出す。
// 画像・マルチモーダルエンドポイントは一切呼び出さない。
type HTTPEmbedder struct {
	endpoint string
	apiKey   string
	client   *http.Client
}

// NewHTTPEmbedder は baseURL 配下の /v1/embeddings/text を使う Embedder を返す。
func NewHTTPEmbedder(baseURL, apiKey string, httpClient *http.Client) *HTTPEmbedder {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &HTTPEmbedder{
		endpoint: trimmed + "/v1/embeddings/text",
		apiKey:   strings.TrimSpace(apiKey),
		client:   httpClient,
	}
}

type embeddingTextRequest struct {
	Text string `json:"text"`
}

type embeddingTextResponse struct {
	Vector []float32 `json:"vector"`
}

func (e *HTTPEmbedder) EmbedText(ctx context.Context, text string) ([]float32, error) {
	input := truncateRunes(strings.TrimSpace(text), maxEmbeddingInputRunes)
	if input == "" {
		return nil, &nonRetryableError{err: errors.New("embedding text must not be empty")}
	}
	payload, err := json.Marshal(embeddingTextRequest{Text: input})
	if err != nil {
		return nil, fmt.Errorf("marshal embedding request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request embedding api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxEmbeddingResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read embedding response: %w", err)
	}
	if len(body) > maxEmbeddingResponseBytes {
		return nil, errors.New("embedding response exceeded size limit")
	}

	if resp.StatusCode != http.StatusOK {
		errBody := strings.TrimSpace(string(body))
		if utf8.RuneCountInString(errBody) > maxEmbeddingErrorBodyRunes {
			errBody = truncateRunes(errBody, maxEmbeddingErrorBodyRunes) + "..."
		}
		baseErr := fmt.Errorf("embedding api returned status %d: %s", resp.StatusCode, errBody)
		switch resp.StatusCode {
		case http.StatusServiceUnavailable, http.StatusTooManyRequests:
			if d := parseRetryAfter(resp.Header.Get("Retry-After")); d > 0 {
				return nil, &retryAfterError{retryAfter: d, err: baseErr}
			}
			return nil, baseErr
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			return nil, &nonRetryableError{err: baseErr}
		default:
			return nil, baseErr
		}
	}

	var decoded embeddingTextResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, fmt.Errorf("decode embedding response: %w", err)
	}
	return normalizeVector(decoded.Vector)
}

const maxParsedRetryAfter = 24 * time.Hour

func parseRetryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if secs, err := strconv.ParseInt(raw, 10, 64); err == nil && secs > 0 {
		if secs >= int64(maxParsedRetryAfter/time.Second) {
			return maxParsedRetryAfter
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(raw); err == nil {
		if d := time.Until(t); d > 0 {
			if d > maxParsedRetryAfter {
				return maxParsedRetryAfter
			}
			return d
		}
	}
	return 0
}

// FakeEmbedder はローカル開発や検証用の決定的な Embedder。
// 文字 n-gram のハッシュを正規化ベクトルへ投影するため、同じ語彙を共有する文章同士の類似度が高くなる。
type FakeEmbedder struct {
	dims int
}

// NewFakeEmbedder は指定次元数（0 以下なら既定値）の FakeEmbedder を返す。
func NewFakeEmbedder(dims int) *FakeEmbedder {
	if dims <= 0 {
		dims = fakeEmbeddingDimensions
	}
	return &FakeEmbedder{dims: dims}
}

func (f *FakeEmbedder) EmbedText(_ context.Context, text string) ([]float32, error) {
	input := strings.ToLower(truncateRunes(strings.TrimSpace(text), maxEmbeddingInputRunes))
	if input == "" {
		return nil, &nonRetryableError{err: errors.New("embedding text must not be empty")}
	}
	vec := make([]float32, f.dims)
	runes := []rune(input)
	addFeature := func(feature string, weight float32) {
		h := fnv.New64a()
		_, _ = h.Write([]byte(feature))
		sum := h.Sum64()
		idx := int(sum % uint64(f.dims))
		if (sum>>63)&1 == 0 {
			vec[idx] += weight
		} else {
			vec[idx] -= weight
		}
	}
	for i, r := range runes {
		addFeature("u:"+string(r), 0.5)
		if i+1 < len(runes) {
			addFeature("b:"+string(runes[i:i+2]), 1.0)
		}
	}
	return normalizeVector(vec)
}

func questionEmbeddingText(title, body string) string {
	return truncateRunes(strings.TrimSpace(title+"\n\n"+body), maxEmbeddingInputRunes)
}

func answerEmbeddingText(body string) string {
	return truncateRunes(strings.TrimSpace(body), maxEmbeddingInputRunes)
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}

func embedderNamespace(e Embedder) string {
	var raw string
	switch v := e.(type) {
	case *HTTPEmbedder:
		raw = "http:" + v.endpoint
	case *FakeEmbedder:
		raw = "fake:" + strconv.Itoa(v.dims)
	default:
		raw = fmt.Sprintf("%T", e)
	}
	if len(raw) <= 128 && isASCII(raw) {
		return raw
	}
	sum := sha256.Sum256([]byte(raw))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func embeddingContentHash(namespace, text string) string {
	sum := sha256.Sum256([]byte(namespace + "\x00" + text))
	return hex.EncodeToString(sum[:])
}

func normalizeVector(v []float32) ([]float32, error) {
	if len(v) == 0 {
		return nil, &nonRetryableError{err: errors.New("embedding vector is empty")}
	}
	var sumSq float64
	for _, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return nil, &nonRetryableError{err: errors.New("embedding vector contains NaN or Inf")}
		}
		sumSq += float64(x) * float64(x)
	}
	norm := math.Sqrt(sumSq)
	if norm == 0 {
		return nil, &nonRetryableError{err: errors.New("embedding vector has zero norm")}
	}
	out := make([]float32, len(v))
	inv := 1.0 / norm
	for i, x := range v {
		out[i] = float32(float64(x) * inv)
	}
	return out, nil
}

// float16Table は IEEE 754 binary16 から float32 への O(1) 変換テーブル。
var float16Table [65536]float32

func init() {
	for i := range len(float16Table) {
		float16Table[i] = float16ToFloat32(uint16(i))
	}
}

func float32ToFloat16(f float32) uint16 {
	bits := math.Float32bits(f)
	sign := uint16((bits >> 16) & 0x8000)
	exp := int((bits >> 23) & 0xff)
	frac := bits & 0x007fffff

	switch {
	case exp == 0xff:
		// Inf or NaN
		if frac != 0 {
			return sign | 0x7e00
		}
		return sign | 0x7c00
	case exp > 142:
		// Overflow -> Inf
		return sign | 0x7c00
	case exp < 113:
		// Subnormal or underflow to zero
		if exp < 102 {
			return sign
		}
		mant := frac | 0x00800000
		shift := uint(126 - exp)
		// round to nearest even
		roundBit := uint32(1) << (shift - 1)
		stickyMask := roundBit - 1
		halfMant := mant >> shift
		if (mant&roundBit) != 0 && ((mant&stickyMask) != 0 || (halfMant&1) != 0) {
			halfMant++
		}
		return sign | uint16(halfMant)
	default:
		halfExp := uint16(exp - 112)
		halfFrac := frac >> 13
		rem := frac & 0x1fff
		if rem > 0x1000 || (rem == 0x1000 && (halfFrac&1) != 0) {
			halfFrac++
			if halfFrac == 0x400 {
				halfFrac = 0
				halfExp++
				if halfExp >= 31 {
					return sign | 0x7c00
				}
			}
		}
		return sign | (halfExp << 10) | uint16(halfFrac)
	}
}

func float16ToFloat32(h uint16) float32 {
	sign := uint32(h&0x8000) << 16
	exp := uint32((h >> 10) & 0x1f)
	frac := uint32(h & 0x03ff)

	switch exp {
	case 0:
		if frac == 0 {
			return math.Float32frombits(sign)
		}
		// Subnormal
		exp = 127 - 14
		for (frac & 0x0400) == 0 {
			frac <<= 1
			exp--
		}
		frac &= 0x03ff
		return math.Float32frombits(sign | (exp << 23) | (frac << 13))
	case 0x1f:
		// Inf or NaN
		return math.Float32frombits(sign | 0x7f800000 | (frac << 13))
	default:
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	}
}

func encodeFloat16Vector(v []float32) []byte {
	buf := make([]byte, len(v)*2)
	for i, x := range v {
		binary.LittleEndian.PutUint16(buf[i*2:], float32ToFloat16(x))
	}
	return buf
}

func decodeFloat16Vector(raw []byte, dims int) ([]uint16, error) {
	if dims <= 0 || len(raw) != dims*2 {
		return nil, fmt.Errorf("invalid float16 vector byte length %d for dims %d", len(raw), dims)
	}
	out := make([]uint16, dims)
	for i := range dims {
		out[i] = binary.LittleEndian.Uint16(raw[i*2:])
	}
	return out, nil
}

func dotFloat32Float16(query []float32, target []uint16) (float64, bool) {
	if len(query) == 0 || len(query) != len(target) {
		return 0, false
	}
	var sum float64
	for i, q := range query {
		sum += float64(q) * float64(float16Table[target[i]])
	}
	return sum, true
}
