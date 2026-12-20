package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	// DefaultVectorSearchMinScore はベクトル検索でヒット扱いとする類似度の下限既定値（緩め）。
	DefaultVectorSearchMinScore = 0.4

	defaultVectorRequestInterval = 250 * time.Millisecond
	defaultVectorPollInterval    = 30 * time.Second
	defaultVectorInitialBackoff  = 2 * time.Second
	defaultVectorMaxBackoff      = 5 * time.Minute
	defaultQueryCacheSize        = 128
	defaultMaxConcurrentQueries  = 2
	defaultQueryQueueTimeout     = 10 * time.Second
	defaultQueryEmbedTimeout     = 30 * time.Second
)

// VectorIndexConfig はベクトル検索およびバックグラウンド生成の動作設定。
// MinScore は 0.0 も有効値のため自動補完されない。既定値を使う場合は DefaultVectorSearchMinScore を指定する。
// RequestInterval に負値を指定するとバックグラウンド同期時の連続呼び出し間隔を無効化できる（テスト用）。
type VectorIndexConfig struct {
	MinScore             float64
	RequestInterval      time.Duration
	PollInterval         time.Duration
	InitialBackoff       time.Duration
	MaxBackoff           time.Duration
	QueryCacheSize       int
	MaxConcurrentQueries int
}

func (c VectorIndexConfig) withDefaults() VectorIndexConfig {
	if c.RequestInterval < 0 {
		c.RequestInterval = 0
	} else if c.RequestInterval == 0 {
		c.RequestInterval = defaultVectorRequestInterval
	}
	if c.PollInterval <= 0 {
		c.PollInterval = defaultVectorPollInterval
	}
	if c.InitialBackoff <= 0 {
		c.InitialBackoff = defaultVectorInitialBackoff
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = defaultVectorMaxBackoff
	}
	if c.QueryCacheSize <= 0 {
		c.QueryCacheSize = defaultQueryCacheSize
	}
	if c.MaxConcurrentQueries <= 0 {
		c.MaxConcurrentQueries = defaultMaxConcurrentQueries
	}
	return c
}

type cachedQuestionVector struct {
	hash   string
	vector []uint16
}

type cachedAnswerVector struct {
	questionID int32
	hash       string
	vector     []uint16
}

type inFlightQuery struct {
	done chan struct{}
	vec  []float32
	err  error
}

// VectorIndex は質問・回答の埋め込みベクトルを MySQL に永続化しつつインメモリで保持し、
// バックグラウンドで直列に非同期生成・更新を行う。
type VectorIndex struct {
	db        *sqlx.DB
	embedder  Embedder
	namespace string
	cfg       VectorIndexConfig

	syncMu                sync.Mutex
	skippedQuestionHashes map[int32]string
	skippedAnswerHashes   map[int32]string

	mu              sync.RWMutex
	questionVectors map[int32]cachedQuestionVector
	answerVectors   map[int32]cachedAnswerVector
	questionAnswers map[int32]map[int32]struct{}

	queryMu         sync.Mutex
	queryCache      map[string][]float32
	queryCacheOrder []string
	queryInFlight   map[string]*inFlightQuery
	querySem        chan struct{}

	notifyCh chan struct{}
}

// NewVectorIndex は VectorIndex を作成する。embedder が nil の場合はベクトル検索不可として扱う。
func NewVectorIndex(db *sqlx.DB, embedder Embedder, cfg VectorIndexConfig) *VectorIndex {
	resolved := cfg.withDefaults()
	ns := ""
	if embedder != nil {
		ns = embedderNamespace(embedder)
	}
	return &VectorIndex{
		db:                    db,
		embedder:              embedder,
		namespace:             ns,
		cfg:                   resolved,
		skippedQuestionHashes: make(map[int32]string),
		skippedAnswerHashes:   make(map[int32]string),
		questionVectors:       make(map[int32]cachedQuestionVector),
		answerVectors:   make(map[int32]cachedAnswerVector),
		questionAnswers: make(map[int32]map[int32]struct{}),
		queryCache:      make(map[string][]float32),
		queryInFlight:   make(map[string]*inFlightQuery),
		querySem:        make(chan struct{}, resolved.MaxConcurrentQueries),
		notifyCh:        make(chan struct{}, 1),
	}
}

// Available はベクトル検索が利用可能かを返す。
func (v *VectorIndex) Available() bool {
	return v != nil && v.embedder != nil
}

// Notify はバックグラウンドワーカーに未処理の質問・回答を確認するよう非ブロッキング通知する。
func (v *VectorIndex) Notify() {
	if v == nil || v.embedder == nil {
		return
	}
	select {
	case v.notifyCh <- struct{}{}:
	default:
	}
}

type questionEmbeddingRow struct {
	QuestionID  int32  `db:"question_id"`
	ContentHash string `db:"content_hash"`
	Dimensions  uint16 `db:"dimensions"`
	Embedding   []byte `db:"embedding"`
}

type answerEmbeddingRow struct {
	AnswerID    int32  `db:"answer_id"`
	QuestionID  int32  `db:"question_id"`
	ContentHash string `db:"content_hash"`
	Dimensions  uint16 `db:"dimensions"`
	Embedding   []byte `db:"embedding"`
}

// LoadFromDB は MySQL に保存済みの全ベクトルをインメモリキャッシュへ読み込む。
func (v *VectorIndex) LoadFromDB(ctx context.Context) error {
	if v == nil || v.db == nil {
		return nil
	}
	var qRows []questionEmbeddingRow
	if err := v.db.SelectContext(ctx, &qRows, `
		SELECT question_id, content_hash, dimensions, embedding
		FROM qa_question_embeddings
		WHERE embedder_id = ?`, v.namespace); err != nil {
		return fmt.Errorf("load question embeddings: %w", err)
	}
	var aRows []answerEmbeddingRow
	if err := v.db.SelectContext(ctx, &aRows, `
		SELECT answer_id, question_id, content_hash, dimensions, embedding
		FROM qa_answer_embeddings
		WHERE embedder_id = ?`, v.namespace); err != nil {
		return fmt.Errorf("load answer embeddings: %w", err)
	}

	nextQuestions := make(map[int32]cachedQuestionVector, len(qRows))
	for _, row := range qRows {
		vec, err := decodeFloat16Vector(row.Embedding, int(row.Dimensions))
		if err != nil {
			log.Printf("vector index: skipping invalid question embedding %d: %v", row.QuestionID, err)
			continue
		}
		nextQuestions[row.QuestionID] = cachedQuestionVector{hash: row.ContentHash, vector: vec}
	}

	nextAnswers := make(map[int32]cachedAnswerVector, len(aRows))
	nextQuestionAnswers := make(map[int32]map[int32]struct{})
	for _, row := range aRows {
		vec, err := decodeFloat16Vector(row.Embedding, int(row.Dimensions))
		if err != nil {
			log.Printf("vector index: skipping invalid answer embedding %d: %v", row.AnswerID, err)
			continue
		}
		nextAnswers[row.AnswerID] = cachedAnswerVector{
			questionID: row.QuestionID,
			hash:       row.ContentHash,
			vector:     vec,
		}
		if nextQuestionAnswers[row.QuestionID] == nil {
			nextQuestionAnswers[row.QuestionID] = make(map[int32]struct{})
		}
		nextQuestionAnswers[row.QuestionID][row.AnswerID] = struct{}{}
	}

	v.mu.Lock()
	v.questionVectors = nextQuestions
	v.answerVectors = nextAnswers
	v.questionAnswers = nextQuestionAnswers
	v.mu.Unlock()
	return nil
}

// Start はバックグラウンドで単一ワーカーを起動し、未生成・更新済みの質問と回答を順次ベクトル化する。
// 返されるチャネルはワーカーの goroutine が終了したときに閉じられる。
func (v *VectorIndex) Start(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	if !v.Available() || v.db == nil {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		backoff := v.cfg.InitialBackoff
		// 起動直後に一度確認する。
		v.Notify()
		ticker := time.NewTicker(v.cfg.PollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-v.notifyCh:
			case <-ticker.C:
			}

			updated, err := v.SyncOnce(ctx)
			if err == nil {
				backoff = v.cfg.InitialBackoff
				continue
			}
			if updated > 0 {
				backoff = v.cfg.InitialBackoff
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				if ctx.Err() != nil {
					return
				}
			}

			wait := backoff
			var retryErr *retryAfterError
			if errors.As(err, &retryErr) && retryErr.retryAfter > wait {
				wait = retryErr.retryAfter
			}
			if wait > v.cfg.MaxBackoff {
				wait = v.cfg.MaxBackoff
			}
			log.Printf("vector index: sync error (retrying in %s): %v", wait, err)
			backoff *= 2
			if backoff > v.cfg.MaxBackoff {
				backoff = v.cfg.MaxBackoff
			}

			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				v.Notify()
			}
		}
	}()
	return done
}

type pendingQuestionSource struct {
	ID           int32     `db:"id"`
	Title        string    `db:"title"`
	Body         string    `db:"body"`
	UpdatedAt    time.Time `db:"updated_at"`
	ExistingHash string    `db:"existing_hash"`
}

type pendingAnswerSource struct {
	ID           int32     `db:"id"`
	QuestionID   int32     `db:"question_id"`
	Body         string    `db:"body"`
	UpdatedAt    time.Time `db:"updated_at"`
	ExistingHash string    `db:"existing_hash"`
}

// SyncOnce は未生成または内容が変わった質問・回答を直列で 1 件ずつベクトル化して DB とキャッシュへ反映する。
// まず未処理の ID のみを取得し、各レコードの MEDIUMTEXT（body）は 1 件ずつ読み出すことで
// 初回バックフィルやプロバイダ切替時にも大量の本文をメモリへ一括ロードしない。
func (v *VectorIndex) SyncOnce(ctx context.Context) (int, error) {
	if !v.Available() || v.db == nil {
		return 0, nil
	}
	v.syncMu.Lock()
	defer v.syncMu.Unlock()

	var questionIDs []int32
	if err := v.db.SelectContext(ctx, &questionIDs, `
		SELECT q.id
		FROM qa_questions q
		LEFT JOIN qa_question_embeddings e ON e.question_id = q.id
		WHERE e.question_id IS NULL OR e.source_updated_at <> q.updated_at OR e.embedder_id <> ?
		ORDER BY q.id ASC`, v.namespace); err != nil {
		return 0, fmt.Errorf("select question ids for embedding: %w", err)
	}

	updated := 0
	for _, qid := range questionIDs {
		if ctx.Err() != nil {
			return updated, ctx.Err()
		}
		var q pendingQuestionSource
		if err := v.db.GetContext(ctx, &q, `
			SELECT q.id, q.title, q.body, q.updated_at, COALESCE(e.content_hash, '') AS existing_hash
			FROM qa_questions q
			LEFT JOIN qa_question_embeddings e ON e.question_id = q.id
			WHERE q.id = ?`, qid); err != nil {
			return updated, fmt.Errorf("select question %d for embedding: %w", qid, err)
		}
		text := questionEmbeddingText(q.Title, q.Body)
		hash := embeddingContentHash(v.namespace, text)
		if v.skippedQuestionHashes[q.ID] == hash {
			continue
		}
		if q.ExistingHash == hash {
			// カテゴリ・タグ変更等で q.updated_at だけ変わった場合は API を呼ばず source_updated_at のみ同期する。
			if _, err := v.db.ExecContext(ctx, `
				UPDATE qa_question_embeddings SET source_updated_at = ? WHERE question_id = ?`,
				q.UpdatedAt, q.ID); err != nil {
				return updated, fmt.Errorf("touch question embedding %d: %w", q.ID, err)
			}
			if !v.hasCachedQuestion(q.ID, hash) {
				if err := v.loadSingleQuestionFromDB(ctx, q.ID); err != nil {
					log.Printf("vector index: load cached question embedding %d: %v", q.ID, err)
				}
			}
			continue
		}
		if updated > 0 && v.cfg.RequestInterval > 0 {
			if err := sleepContext(ctx, v.cfg.RequestInterval); err != nil {
				return updated, err
			}
		}
		vec, err := v.embedder.EmbedText(ctx, text)
		if err != nil {
			if isNonRetryableError(err) {
				v.skippedQuestionHashes[q.ID] = hash
				log.Printf("vector index: skipping non-retryable question %d: %v", q.ID, err)
				continue
			}
			return updated, fmt.Errorf("embed question %d: %w", q.ID, err)
		}
		delete(v.skippedQuestionHashes, q.ID)
		raw := encodeFloat16Vector(vec)
		if _, err := v.db.ExecContext(ctx, `
			INSERT INTO qa_question_embeddings (question_id, embedder_id, source_updated_at, content_hash, dimensions, embedding, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, UTC_TIMESTAMP(6)) AS new_row
			ON DUPLICATE KEY UPDATE
				embedder_id = new_row.embedder_id,
				source_updated_at = new_row.source_updated_at,
				content_hash = new_row.content_hash,
				dimensions = new_row.dimensions,
				embedding = new_row.embedding,
				updated_at = new_row.updated_at`,
			q.ID, v.namespace, q.UpdatedAt, hash, len(vec), raw); err != nil {
			return updated, fmt.Errorf("save question embedding %d: %w", q.ID, err)
		}
		v.putQuestionVector(q.ID, hash, vec)
		updated++
	}

	var answerIDs []int32
	if err := v.db.SelectContext(ctx, &answerIDs, `
		SELECT a.id
		FROM qa_answers a
		LEFT JOIN qa_answer_embeddings e ON e.answer_id = a.id
		WHERE e.answer_id IS NULL OR e.source_updated_at <> a.updated_at OR e.embedder_id <> ?
		ORDER BY a.id ASC`, v.namespace); err != nil {
		return updated, fmt.Errorf("select answer ids for embedding: %w", err)
	}

	for _, aid := range answerIDs {
		if ctx.Err() != nil {
			return updated, ctx.Err()
		}
		var a pendingAnswerSource
		if err := v.db.GetContext(ctx, &a, `
			SELECT a.id, a.question_id, a.body, a.updated_at, COALESCE(e.content_hash, '') AS existing_hash
			FROM qa_answers a
			LEFT JOIN qa_answer_embeddings e ON e.answer_id = a.id
			WHERE a.id = ?`, aid); err != nil {
			return updated, fmt.Errorf("select answer %d for embedding: %w", aid, err)
		}
		text := answerEmbeddingText(a.Body)
		hash := embeddingContentHash(v.namespace, text)
		if v.skippedAnswerHashes[a.ID] == hash {
			continue
		}
		if text == "" {
			if err := v.deleteAnswerEmbedding(ctx, a.ID); err != nil {
				return updated, fmt.Errorf("delete empty answer embedding %d: %w", a.ID, err)
			}
			v.skippedAnswerHashes[a.ID] = hash
			continue
		}
		if a.ExistingHash == hash {
			if _, err := v.db.ExecContext(ctx, `
				UPDATE qa_answer_embeddings SET source_updated_at = ? WHERE answer_id = ?`,
				a.UpdatedAt, a.ID); err != nil {
				return updated, fmt.Errorf("touch answer embedding %d: %w", a.ID, err)
			}
			if !v.hasCachedAnswer(a.ID, hash) {
				if err := v.loadSingleAnswerFromDB(ctx, a.ID); err != nil {
					log.Printf("vector index: load cached answer embedding %d: %v", a.ID, err)
				}
			}
			continue
		}
		if updated > 0 && v.cfg.RequestInterval > 0 {
			if err := sleepContext(ctx, v.cfg.RequestInterval); err != nil {
				return updated, err
			}
		}
		vec, err := v.embedder.EmbedText(ctx, text)
		if err != nil {
			if isNonRetryableError(err) {
				v.skippedAnswerHashes[a.ID] = hash
				log.Printf("vector index: skipping non-retryable answer %d: %v", a.ID, err)
				continue
			}
			return updated, fmt.Errorf("embed answer %d: %w", a.ID, err)
		}
		delete(v.skippedAnswerHashes, a.ID)
		raw := encodeFloat16Vector(vec)
		if _, err := v.db.ExecContext(ctx, `
			INSERT INTO qa_answer_embeddings (answer_id, question_id, embedder_id, source_updated_at, content_hash, dimensions, embedding, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, UTC_TIMESTAMP(6)) AS new_row
			ON DUPLICATE KEY UPDATE
				question_id = new_row.question_id,
				embedder_id = new_row.embedder_id,
				source_updated_at = new_row.source_updated_at,
				content_hash = new_row.content_hash,
				dimensions = new_row.dimensions,
				embedding = new_row.embedding,
				updated_at = new_row.updated_at`,
			a.ID, a.QuestionID, v.namespace, a.UpdatedAt, hash, len(vec), raw); err != nil {
			return updated, fmt.Errorf("save answer embedding %d: %w", a.ID, err)
		}
		v.putAnswerVector(a.ID, a.QuestionID, hash, vec)
		updated++
	}

	return updated, nil
}

// EmbedQuery は検索クエリをベクトル化する。
// 同一クエリは直近キャッシュと進行中リクエストの合流（singleflight）で重複呼び出しを防ぎ、
// セマフォ（待機上限付き）で Embedding API への同時検索リクエスト数も制限する。
func (v *VectorIndex) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
	if !v.Available() {
		return nil, errors.New("vector search is not configured")
	}

	for {
		v.queryMu.Lock()
		if cached, ok := v.queryCache[query]; ok {
			v.queryMu.Unlock()
			return cached, nil
		}
		if flight, ok := v.queryInFlight[query]; ok {
			v.queryMu.Unlock()
			select {
			case <-flight.done:
				// 先頭リクエストがセマフォ待機中にキャンセルされた場合は、自身が未キャンセルなら再試行する。
				if errors.Is(flight.err, context.Canceled) && ctx.Err() == nil {
					continue
				}
				return flight.vec, flight.err
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		flight := &inFlightQuery{done: make(chan struct{})}
		v.queryInFlight[query] = flight
		v.queryMu.Unlock()

		var vec []float32
		var err error
		func() {
			defer func() {
				flight.vec = vec
				flight.err = err
				v.queryMu.Lock()
				delete(v.queryInFlight, query)
				if err == nil {
					v.putQueryCacheLocked(query, vec)
				}
				v.queryMu.Unlock()
				close(flight.done)
			}()

			queueTimer := time.NewTimer(defaultQueryQueueTimeout)
			defer queueTimer.Stop()
			select {
			case v.querySem <- struct{}{}:
				defer func() { <-v.querySem }()
			case <-queueTimer.C:
				err = errors.New("vector search queue timed out")
				return
			case <-ctx.Done():
				err = ctx.Err()
				return
			}

			// 先頭リクエストの切断が singleflight で合流した他のリクエストへ波及しないよう、
			// キャンセルを切り離した上限付きコンテキストで上流 API を呼び出す。
			callCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultQueryEmbedTimeout)
			defer cancel()
			vec, err = v.embedder.EmbedText(callCtx, query)
		}()
		return vec, err
	}
}

func (v *VectorIndex) putQueryCacheLocked(query string, vec []float32) {
	if _, exists := v.queryCache[query]; exists {
		return
	}
	if len(v.queryCacheOrder) >= v.cfg.QueryCacheSize {
		evict := v.queryCacheOrder[0]
		delete(v.queryCache, evict)
		copy(v.queryCacheOrder, v.queryCacheOrder[1:])
		v.queryCacheOrder[len(v.queryCacheOrder)-1] = query
	} else {
		v.queryCacheOrder = append(v.queryCacheOrder, query)
	}
	v.queryCache[query] = vec
}

// ScoreQuestions は candidateIDs の各質問について、質問本体と全回答ベクトルの最大類似度を計算し、
// MinScore 以上の質問だけを返す。
func (v *VectorIndex) ScoreQuestions(queryVec []float32, candidateIDs []int32) map[int32]float64 {
	scores := make(map[int32]float64)
	if v == nil || len(queryVec) == 0 || len(candidateIDs) == 0 {
		return scores
	}

	v.mu.RLock()
	defer v.mu.RUnlock()

	for _, qid := range candidateIDs {
		best := -2.0
		matched := false
		if qv, ok := v.questionVectors[qid]; ok {
			if s, ok := dotFloat32Float16(queryVec, qv.vector); ok {
				best = s
				matched = true
			}
		}
		if answerIDs, ok := v.questionAnswers[qid]; ok {
			for aid := range answerIDs {
				av, exists := v.answerVectors[aid]
				if !exists {
					continue
				}
				if s, ok := dotFloat32Float16(queryVec, av.vector); ok {
					if !matched || s > best {
						best = s
						matched = true
					}
				}
			}
		}
		if matched && best >= v.cfg.MinScore {
			scores[qid] = best
		}
	}
	return scores
}

func (v *VectorIndex) loadSingleQuestionFromDB(ctx context.Context, id int32) error {
	var row questionEmbeddingRow
	if err := v.db.GetContext(ctx, &row, `
		SELECT question_id, content_hash, dimensions, embedding
		FROM qa_question_embeddings WHERE question_id = ?`, id); err != nil {
		return err
	}
	vec, err := decodeFloat16Vector(row.Embedding, int(row.Dimensions))
	if err != nil {
		return err
	}
	v.mu.Lock()
	v.questionVectors[row.QuestionID] = cachedQuestionVector{hash: row.ContentHash, vector: vec}
	v.mu.Unlock()
	return nil
}

func (v *VectorIndex) loadSingleAnswerFromDB(ctx context.Context, id int32) error {
	var row answerEmbeddingRow
	if err := v.db.GetContext(ctx, &row, `
		SELECT answer_id, question_id, content_hash, dimensions, embedding
		FROM qa_answer_embeddings WHERE answer_id = ?`, id); err != nil {
		return err
	}
	vec, err := decodeFloat16Vector(row.Embedding, int(row.Dimensions))
	if err != nil {
		return err
	}
	v.mu.Lock()
	v.answerVectors[row.AnswerID] = cachedAnswerVector{
		questionID: row.QuestionID,
		hash:       row.ContentHash,
		vector:     vec,
	}
	if v.questionAnswers[row.QuestionID] == nil {
		v.questionAnswers[row.QuestionID] = make(map[int32]struct{})
	}
	v.questionAnswers[row.QuestionID][row.AnswerID] = struct{}{}
	v.mu.Unlock()
	return nil
}

func (v *VectorIndex) hasCachedQuestion(id int32, hash string) bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	qv, ok := v.questionVectors[id]
	return ok && qv.hash == hash
}

func (v *VectorIndex) hasCachedAnswer(id int32, hash string) bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	av, ok := v.answerVectors[id]
	return ok && av.hash == hash
}

func (v *VectorIndex) putQuestionVector(id int32, hash string, vec []float32) {
	encoded := make([]uint16, len(vec))
	for i, x := range vec {
		encoded[i] = float32ToFloat16(x)
	}
	v.mu.Lock()
	v.questionVectors[id] = cachedQuestionVector{hash: hash, vector: encoded}
	v.mu.Unlock()
}

func (v *VectorIndex) putAnswerVector(id, questionID int32, hash string, vec []float32) {
	encoded := make([]uint16, len(vec))
	for i, x := range vec {
		encoded[i] = float32ToFloat16(x)
	}
	v.mu.Lock()
	v.answerVectors[id] = cachedAnswerVector{
		questionID: questionID,
		hash:       hash,
		vector:     encoded,
	}
	if v.questionAnswers[questionID] == nil {
		v.questionAnswers[questionID] = make(map[int32]struct{})
	}
	v.questionAnswers[questionID][id] = struct{}{}
	v.mu.Unlock()
}

func (v *VectorIndex) deleteAnswerEmbedding(ctx context.Context, id int32) error {
	if _, err := v.db.ExecContext(ctx, `DELETE FROM qa_answer_embeddings WHERE answer_id = ?`, id); err != nil {
		return err
	}
	v.mu.Lock()
	if prev, ok := v.answerVectors[id]; ok {
		delete(v.answerVectors, id)
		if answers := v.questionAnswers[prev.questionID]; answers != nil {
			delete(answers, id)
			if len(answers) == 0 {
				delete(v.questionAnswers, prev.questionID)
			}
		}
	}
	v.mu.Unlock()
	return nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
