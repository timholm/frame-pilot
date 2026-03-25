package sampler

import (
	"fmt"
	"math"
)

// TemporalSampler selects frames at regular intervals across the video duration.
type TemporalSampler struct {
	FPS float64 // frames per second of the source video
}

// NewTemporalSampler creates a sampler for a video with the given FPS.
func NewTemporalSampler(fps float64) *TemporalSampler {
	if fps <= 0 {
		fps = 1
	}
	return &TemporalSampler{FPS: fps}
}

// UniformIndices returns n evenly-spaced frame indices from a video
// with totalFrames frames.
func UniformIndices(totalFrames, n int) []int {
	if n <= 0 || totalFrames <= 0 {
		return nil
	}
	if n >= totalFrames {
		indices := make([]int, totalFrames)
		for i := range indices {
			indices[i] = i
		}
		return indices
	}
	indices := make([]int, n)
	step := float64(totalFrames-1) / float64(n-1)
	for i := 0; i < n; i++ {
		indices[i] = int(math.Round(float64(i) * step))
	}
	return indices
}

// TimestampsToIndices converts a list of second-offsets to frame indices.
func (t *TemporalSampler) TimestampsToIndices(timestamps []float64, totalFrames int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(timestamps))
	for _, ts := range timestamps {
		idx := int(math.Round(ts * t.FPS))
		if idx < 0 {
			idx = 0
		}
		if idx >= totalFrames {
			idx = totalFrames - 1
		}
		if !seen[idx] {
			out = append(out, idx)
			seen[idx] = true
		}
	}
	return out
}

// Timestamps returns the wall-clock timestamp (seconds) for each frame index.
func (t *TemporalSampler) Timestamps(indices []int) []float64 {
	out := make([]float64, len(indices))
	for i, idx := range indices {
		out[i] = float64(idx) / t.FPS
	}
	return out
}

// TimeRangeIndices returns all frame indices within [startSec, endSec].
func (t *TemporalSampler) TimeRangeIndices(startSec, endSec float64, totalFrames int) ([]int, error) {
	if startSec > endSec {
		return nil, fmt.Errorf("startSec %.2f > endSec %.2f", startSec, endSec)
	}
	startIdx := int(math.Max(0, math.Floor(startSec*t.FPS)))
	endIdx := int(math.Min(float64(totalFrames-1), math.Ceil(endSec*t.FPS)))
	if startIdx > endIdx {
		return nil, nil
	}
	out := make([]int, 0, endIdx-startIdx+1)
	for i := startIdx; i <= endIdx; i++ {
		out = append(out, i)
	}
	return out, nil
}
