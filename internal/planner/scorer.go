package planner

import (
	"encoding/base64"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"sort"
	"strings"

	"bytes"
)

// Frame is the internal representation of a video frame during planning.
type Frame struct {
	Index        int
	TimestampSec float64
	Data         []byte  // raw JPEG/PNG bytes; may be nil for test frames
	MediaType    string
	Caption      string

	// Computed scores (populated by Score).
	MotionScore    float64
	NoveltyScore   float64
	QueryScore     float64
	CompositeScore float64
}

// ScorerConfig controls how each scoring component is weighted.
type ScorerConfig struct {
	MotionWeight    float64
	DiversityWeight float64
	TemporalWeight  float64
}

// DefaultScorerConfig returns sensible defaults.
func DefaultScorerConfig() ScorerConfig {
	return ScorerConfig{
		MotionWeight:    0.5,
		DiversityWeight: 0.3,
		TemporalWeight:  0.2,
	}
}

// Scorer computes relevance scores for frames relative to a query.
type Scorer struct {
	cfg ScorerConfig
}

// NewScorer creates a Scorer with the given config.
func NewScorer(cfg ScorerConfig) *Scorer {
	return &Scorer{cfg: cfg}
}

// Score assigns composite scores to all frames in place and returns a
// sorted copy (highest score first) of their indices.
func (s *Scorer) Score(frames []Frame, query string) []int {
	if len(frames) == 0 {
		return nil
	}

	// Decode image thumbnails for pixel-based scoring.
	thumbs := decodeAll(frames)

	// Compute individual score components.
	s.computeMotionScores(frames, thumbs)
	s.computeNoveltyScores(frames, thumbs)
	s.computeQueryScores(frames, query)

	// Composite = weighted sum, all components normalized to [0,1].
	for i := range frames {
		frames[i].CompositeScore =
			s.cfg.MotionWeight*frames[i].MotionScore +
				s.cfg.DiversityWeight*frames[i].NoveltyScore +
				s.cfg.TemporalWeight*temporalScore(i, len(frames))
		// Add query score as a strong override — if a frame matches the query it should surface.
		frames[i].CompositeScore += frames[i].QueryScore * 0.4
	}

	// Return indices sorted by composite score descending.
	indices := make([]int, len(frames))
	for i := range indices {
		indices[i] = i
	}
	sort.Slice(indices, func(a, b int) bool {
		return frames[indices[a]].CompositeScore > frames[indices[b]].CompositeScore
	})
	return indices
}

// computeMotionScores assigns a motion score to each frame based on
// pixel difference from its temporal neighbours.
func (s *Scorer) computeMotionScores(frames []Frame, thumbs [][]uint8) {
	n := len(frames)
	diffs := make([]float64, n)
	for i := 1; i < n; i++ {
		if thumbs[i-1] != nil && thumbs[i] != nil {
			diffs[i] = pixelDiff(thumbs[i-1], thumbs[i])
		}
	}
	// Normalize.
	normalizeInPlace(diffs)
	for i := range frames {
		frames[i].MotionScore = diffs[i]
	}
}

// computeNoveltyScores assigns a novelty score measuring how different
// each frame is from already-selected candidates.
func (s *Scorer) computeNoveltyScores(frames []Frame, thumbs [][]uint8) {
	n := len(frames)
	if n == 0 {
		return
	}
	scores := make([]float64, n)
	for i := range frames {
		if thumbs[i] == nil {
			scores[i] = 0.5
			continue
		}
		// Novelty = mean distance to all other frames (approximation).
		total := 0.0
		count := 0
		for j := range frames {
			if i == j || thumbs[j] == nil {
				continue
			}
			total += pixelDiff(thumbs[i], thumbs[j])
			count++
		}
		if count > 0 {
			scores[i] = total / float64(count)
		}
	}
	normalizeInPlace(scores)
	for i := range frames {
		frames[i].NoveltyScore = scores[i]
	}
}

// computeQueryScores scores frames by keyword overlap between caption and query.
func (s *Scorer) computeQueryScores(frames []Frame, query string) {
	if query == "" {
		return
	}
	qTokens := tokenize(query)
	for i, f := range frames {
		if f.Caption == "" {
			continue
		}
		cTokens := tokenize(f.Caption)
		overlap := 0
		for _, qt := range qTokens {
			for _, ct := range cTokens {
				if qt == ct {
					overlap++
					break
				}
			}
		}
		if len(qTokens) > 0 {
			frames[i].QueryScore = float64(overlap) / float64(len(qTokens))
		}
	}
}

// temporalScore returns a uniform temporal coverage score for position i out of n.
// Frames in the middle get a slight boost to ensure temporal coverage.
func temporalScore(i, n int) float64 {
	if n <= 1 {
		return 1.0
	}
	pos := float64(i) / float64(n-1) // 0..1
	// Triangle: peaks at 0 and 1, valley in middle → promotes end-caps.
	// Invert: prefer distributed temporal positions.
	_ = pos
	return 1.0 // treat all positions equally; let motion/novelty differentiate
}

// TopK returns the first k indices from the sorted list, clamped to len.
func TopK(sorted []int, k int) []int {
	if k <= 0 || len(sorted) == 0 {
		return nil
	}
	if k > len(sorted) {
		k = len(sorted)
	}
	return sorted[:k]
}

// ---- image utilities --------------------------------------------------------

const thumbW, thumbH = 16, 16

func decodeAll(frames []Frame) [][]uint8 {
	out := make([][]uint8, len(frames))
	for i, f := range frames {
		if len(f.Data) == 0 {
			// Try base64-decoding in case Data contains raw bytes that are base64.
			continue
		}
		out[i] = imageToThumb(f.Data)
	}
	return out
}

// imageToThumb decodes an image and returns a flat 16×16 grayscale pixel array.
func imageToThumb(data []byte) []uint8 {
	// If the data looks like base64, decode it first.
	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err == nil && len(decoded) > 0 {
		data = decoded
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	bounds := img.Bounds()
	srcW := bounds.Max.X - bounds.Min.X
	srcH := bounds.Max.Y - bounds.Min.Y
	if srcW == 0 || srcH == 0 {
		return nil
	}

	thumb := make([]uint8, thumbW*thumbH)
	for ty := 0; ty < thumbH; ty++ {
		for tx := 0; tx < thumbW; tx++ {
			sx := bounds.Min.X + tx*srcW/thumbW
			sy := bounds.Min.Y + ty*srcH/thumbH
			c := img.At(sx, sy)
			gray := color.GrayModel.Convert(c).(color.Gray)
			thumb[ty*thumbW+tx] = gray.Y
		}
	}
	return thumb
}

// pixelDiff returns the mean absolute pixel difference between two thumbnails.
func pixelDiff(a, b []uint8) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	total := 0.0
	for i := range a {
		d := float64(a[i]) - float64(b[i])
		total += math.Abs(d)
	}
	return total / float64(len(a)) / 255.0 // normalize to [0,1]
}

func normalizeInPlace(vals []float64) {
	min, max := vals[0], vals[0]
	for _, v := range vals {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	r := max - min
	if r == 0 {
		return
	}
	for i := range vals {
		vals[i] = (vals[i] - min) / r
	}
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	words := strings.FieldsFunc(s, func(r rune) bool {
		return !('a' <= r && r <= 'z') && !('0' <= r && r <= '9')
	})
	// Remove stop words.
	stop := map[string]bool{
		"the": true, "a": true, "an": true, "is": true, "in": true,
		"on": true, "at": true, "to": true, "of": true, "and": true,
		"or": true, "it": true, "this": true, "that": true,
	}
	out := words[:0]
	for _, w := range words {
		if !stop[w] && len(w) > 1 {
			out = append(out, w)
		}
	}
	return out
}
