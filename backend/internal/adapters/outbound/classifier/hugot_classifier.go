package classifier

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/knights-analytics/hugot"
	"github.com/knights-analytics/hugot/pipelines"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

const defaultModelName = "paraphrase-multilingual-MiniLM-L12-v2"

// HugotClassifier runs pure-Go GoMLX embeddings via hugot v0.9.1 (CGO_ENABLED=0).
// If the model directory is absent, ScoreIntent/SameThread gracefully return ErrModelNotLoaded.
type HugotClassifier struct {
	mu       sync.RWMutex
	session  *hugot.Session
	pipeline *pipelines.FeatureExtractionPipeline
	modelDir string
	loaded   bool
}

var _ ports.ClassifierGateway = (*HugotClassifier)(nil)

// NewHugotClassifier attempts to load the local model from modelDir using pure-Go GoMLX.
// Missing model files are NOT fatal: the classifier returns domain.ErrModelNotLoaded on calls.
func NewHugotClassifier(modelDir string) *HugotClassifier {
	c := &HugotClassifier{modelDir: modelDir}
	if modelDir == "" {
		return c
	}
	candidate := modelDir
	if info, err := os.Stat(filepath.Join(modelDir, defaultModelName)); err == nil && info.IsDir() {
		candidate = filepath.Join(modelDir, defaultModelName)
	}
	if _, err := os.Stat(candidate); err != nil {
		return c
	}
	session, err := hugot.NewGoSession(context.Background())
	if err != nil {
		return c
	}
	config := hugot.FeatureExtractionConfig{
		ModelPath: candidate,
		Name:      "concierge-embeddings",
	}
	pipe, err := hugot.NewPipeline(session, config)
	if err != nil {
		_ = session.Destroy()
		return c
	}
	c.session = session
	c.pipeline = pipe
	c.loaded = true
	return c
}

// IsLoaded reports whether the local ML model is active.
func (c *HugotClassifier) IsLoaded() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.loaded
}

// Close releases GoMLX session resources.
func (c *HugotClassifier) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loaded = false
	c.pipeline = nil
	if c.session != nil {
		err := c.session.Destroy()
		c.session = nil
		return err
	}
	return nil
}

// ScoreIntent computes cosine similarity between text and the rule's keyword query.
func (c *HugotClassifier) ScoreIntent(ctx context.Context, text string, ruleKeywords []string) (float64, error) {
	if !c.IsLoaded() {
		return 0, domain.ErrModelNotLoaded
	}
	query := strings.Join(ruleKeywords, " ")
	if strings.TrimSpace(query) == "" || strings.TrimSpace(text) == "" {
		return 0, nil
	}
	return c.SameThread(ctx, text, query)
}

// SameThread computes cosine similarity between two message texts.
func (c *HugotClassifier) SameThread(ctx context.Context, textA, textB string) (float64, error) {
	c.mu.RLock()
	pipe := c.pipeline
	loaded := c.loaded
	c.mu.RUnlock()
	if !loaded || pipe == nil {
		return 0, domain.ErrModelNotLoaded
	}
	res, err := pipe.RunPipeline(ctx, []string{textA, textB})
	if err != nil {
		return 0, fmt.Errorf("hugot pipeline: %w", err)
	}
	if len(res.Embeddings) < 2 {
		return 0, fmt.Errorf("hugot returned %d embeddings, expected 2", len(res.Embeddings))
	}
	return cosineSimilarity(res.Embeddings[0], res.Embeddings[1]), nil
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
