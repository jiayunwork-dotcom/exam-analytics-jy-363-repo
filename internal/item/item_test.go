package item

import (
	"math"
	"testing"

	"exam-analytics/internal/score"
)

// TestAnalyzeItem checks that difficulty stays within [0,1], that discrimination
// has the correct (positive) sign on a constructed top/bottom split, and that
// BandRate always contains all four keys. (category: other)
func TestAnalyzeItem(t *testing.T) {
	// 4 students, n<8 -> top half vs bottom half by overall ratio.
	// q1 establishes ordering; q2 reinforces it.
	recs := []score.Record{
		{Student: "s1", Subject: "M", Question: "q1", Score: 10, Full: 10}, // ratio 1.0, overall top
		{Student: "s1", Subject: "M", Question: "q2", Score: 10, Full: 10},
		{Student: "s2", Subject: "M", Question: "q1", Score: 9, Full: 10}, // 0.9, overall top
		{Student: "s2", Subject: "M", Question: "q2", Score: 9, Full: 10},
		{Student: "s3", Subject: "M", Question: "q1", Score: 1, Full: 10}, // 0.1, overall bottom
		{Student: "s3", Subject: "M", Question: "q2", Score: 1, Full: 10},
		{Student: "s4", Subject: "M", Question: "q1", Score: 0, Full: 10}, // 0.0, overall bottom
		{Student: "s4", Subject: "M", Question: "q2", Score: 0, Full: 10},
	}

	stats := AnalyzeItem(recs)
	if len(stats) != 2 {
		t.Fatalf("items = %d, want 2", len(stats))
	}

	q1 := stats[1] // sorted ascending: q1, q2
	if q1.Question != "q1" {
		q1 = stats[0]
		if q1.Question != "q1" {
			t.Fatalf("q1 not found")
		}
	}

	if q1.Difficulty < 0 || q1.Difficulty > 1 {
		t.Fatalf("Difficulty = %v, must be within [0,1]", q1.Difficulty)
	}
	// Difficulty = mean of (1.0, 0.9, 0.1, 0.0) = 0.5
	if math.Abs(q1.Difficulty-0.5) > 1e-9 {
		t.Fatalf("Difficulty = %v, want 0.5", q1.Difficulty)
	}
	// Top group q1 ratios (s1=1.0, s2=0.9) mean 0.95; bottom (s3=0.1, s4=0.0) mean 0.05.
	if q1.Discrimination <= 0 {
		t.Fatalf("Discrimination = %v, want > 0", q1.Discrimination)
	}
	if math.Abs(q1.Discrimination-0.90) > 1e-9 {
		t.Fatalf("Discrimination = %v, want 0.90", q1.Discrimination)
	}
	for _, k := range []string{"0", "low", "mid", "full"} {
		if _, ok := q1.BandRate[k]; !ok {
			t.Fatalf("BandRate missing key %q", k)
		}
	}
	// Band rates should sum to 1.0
	var sum float64
	for _, v := range q1.BandRate {
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-9 {
		t.Fatalf("BandRate sum = %v, want 1.0", sum)
	}
}
