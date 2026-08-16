package diagnose

import (
	"math"
	"testing"

	"exam-analytics/internal/score"
)

// TestWeakSubjects checks nil-safety (nil input -> nil), empty profile -> empty
// map, and correct weak-subject selection. (category: nil/slice)
func TestWeakSubjects(t *testing.T) {
	if WeakSubjects(nil, 0.6) != nil {
		t.Fatal("nil input should return nil")
	}
	empty := WeakSubjects(map[string]map[string]float64{}, 0.6)
	if len(empty) != 0 {
		t.Fatal("empty profile should return empty map")
	}
	profiles := map[string]map[string]float64{
		"s1": {"Math": 0.5, "Eng": 0.9}, // Math below 0.6
		"s2": {"Math": 0.8, "Eng": 0.7}, // none below 0.6
	}
	weak := WeakSubjects(profiles, 0.6)
	if len(weak["s1"]) != 1 || weak["s1"][0] != "Math" {
		t.Fatalf("s1 weak = %v, want [Math]", weak["s1"])
	}
	if _, ok := weak["s2"]; ok {
		t.Fatalf("s2 should have no weak subjects, got %v", weak["s2"])
	}
}

// TestProgress verifies delta of overall mean ratio and nil-safety. (category: other)
func TestProgress(t *testing.T) {
	before := []score.Record{{Student: "s1", Subject: "M", Score: 5, Full: 10}} // 0.5
	after := []score.Record{{Student: "s1", Subject: "M", Score: 8, Full: 10}}  // 0.8
	p := Progress(before, after)
	if math.Abs(p["s1"]-0.3) > 1e-9 {
		t.Fatalf("Progress[s1] = %v, want 0.3", p["s1"])
	}

	empty := Progress(nil, nil)
	if len(empty) != 0 {
		t.Fatalf("nil Progress len = %d, want 0", len(empty))
	}
}
