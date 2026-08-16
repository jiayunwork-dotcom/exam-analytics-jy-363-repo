package score

import (
	"math"
	"os"
	"testing"
)

// TestParseScores verifies error handling for missing files, malformed headers,
// and non-numeric score/full values. (category: error)
func TestParseScores(t *testing.T) {
	if _, err := ParseScores("/nonexistent/path/scores.csv"); err == nil {
		t.Fatal("expected error for missing file")
	}

	f, err := os.CreateTemp("", "bad-header-*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString("a,b,c\n1,2,3\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseScores(f.Name()); err == nil {
		t.Fatal("expected error for malformed header")
	}

	f2, err := os.CreateTemp("", "bad-num-*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f2.Name())
	if _, err := f2.WriteString("student,class,subject,question,score,full\nx,A,Math,q1,abc,10\n"); err != nil {
		t.Fatal(err)
	}
	if err := f2.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseScores(f2.Name()); err == nil {
		t.Fatal("expected error for non-numeric score")
	}
}

// TestOverall checks known mean/median/std on constructed ratios and that an
// empty input yields Stats{N:0} without panicking. (category: other)
func TestOverall(t *testing.T) {
	recs := []Record{
		{Student: "s1", Class: "A", Subject: "M", Question: "q1", Score: 10, Full: 20}, // 0.5
		{Student: "s2", Class: "A", Subject: "M", Question: "q1", Score: 30, Full: 30}, // 1.0
	}
	s := Overall(recs)
	if s.N != 2 {
		t.Fatalf("N = %d, want 2", s.N)
	}
	if math.Abs(s.Mean-0.75) > 1e-9 {
		t.Fatalf("Mean = %v, want 0.75", s.Mean)
	}
	if math.Abs(s.Median-0.75) > 1e-9 {
		t.Fatalf("Median = %v, want 0.75", s.Median)
	}
	if math.Abs(s.Std-0.25) > 1e-9 {
		t.Fatalf("Std = %v, want 0.25", s.Std)
	}
	if math.Abs(s.Min-0.5) > 1e-9 || math.Abs(s.Max-1.0) > 1e-9 {
		t.Fatalf("Min/Max = %v/%v, want 0.5/1.0", s.Min, s.Max)
	}

	empty := Overall(nil)
	if empty.N != 0 {
		t.Fatalf("empty Overall N = %d, want 0", empty.N)
	}
	empty2 := Overall([]Record{})
	if empty2.N != 0 {
		t.Fatalf("empty slice Overall N = %d, want 0", empty2.N)
	}
}

// TestBySubject verifies per-subject aggregation independence. (category: other)
func TestBySubjectNilInputEmptyMap(t *testing.T) {
	got := BySubject(nil)
	if got == nil {
		t.Fatal("BySubject(nil) = nil, want empty map")
	}
	if len(got) != 0 {
		t.Fatalf("len(BySubject(nil)) = %d, want 0", len(got))
	}
	got = BySubject([]Record{})
	if got == nil {
		t.Fatal("BySubject(empty) = nil, want empty map")
	}
	if len(got) != 0 {
		t.Fatalf("len(BySubject(empty)) = %d, want 0", len(got))
	}
}

func TestBySubject(t *testing.T) {
	recs := []Record{
		{Student: "s1", Subject: "Math", Score: 10, Full: 10},   // 1.0
		{Student: "s2", Subject: "Math", Score: 5, Full: 10},    // 0.5
		{Student: "s1", Subject: "Eng", Score: 4, Full: 10},     // 0.4
		{Student: "s3", Subject: "Eng", Score: 8, Full: 10},     // 0.8
	}
	m := BySubject(recs)
	if len(m) != 2 {
		t.Fatalf("subjects = %d, want 2", len(m))
	}
	if math.Abs(m["Math"].Mean-0.75) > 1e-9 {
		t.Fatalf("Math mean = %v, want 0.75", m["Math"].Mean)
	}
	if m["Math"].N != 2 {
		t.Fatalf("Math N = %d, want 2", m["Math"].N)
	}
	if math.Abs(m["Eng"].Mean-0.6) > 1e-9 {
		t.Fatalf("Eng mean = %v, want 0.6", m["Eng"].Mean)
	}
}
