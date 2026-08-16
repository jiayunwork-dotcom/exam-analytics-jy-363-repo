// Command exam-analytics is a CLI that reads exam scores CSV and prints CTT
// overall/per-subject stats, item analysis, weak subjects, and the at-risk list.
package main

import (
	"flag"
	"fmt"
	"os"

	"exam-analytics/internal/diagnose"
	"exam-analytics/internal/item"
	"exam-analytics/internal/score"
)

func main() {
	scoresPath := flag.String("scores", "", "path to scores CSV")
	classA := flag.String("classA", "", "class A name for comparison")
	classB := flag.String("classB", "", "class B name for comparison")
	threshold := flag.Float64("threshold", 0.6, "ratio threshold for weak/at-risk")
	flag.Parse()

	if *scoresPath == "" {
		fmt.Fprintln(os.Stderr, "usage: exam-analytics -scores <path> [-classA <name> -classB <name>] [-threshold <float>]")
		os.Exit(2)
	}

	records, err := score.ParseScores(*scoresPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	ov := score.Overall(records)
	fmt.Println("=== Overall Stats ===")
	fmt.Printf("N=%d Mean=%.4f Median=%.4f Std=%.4f Min=%.4f Max=%.4f\n",
		ov.N, ov.Mean, ov.Median, ov.Std, ov.Min, ov.Max)

	fmt.Println("=== Per-Subject Stats ===")
	for subj, s := range score.BySubject(records) {
		fmt.Printf("  %s: N=%d Mean=%.4f Median=%.4f Std=%.4f Min=%.4f Max=%.4f\n",
			subj, s.N, s.Mean, s.Median, s.Std, s.Min, s.Max)
	}

	fmt.Println("=== Item Analysis ===")
	for _, it := range item.AnalyzeItem(records) {
		fmt.Printf("  Q%s: Difficulty=%.4f Discrimination=%.4f BandRate=%v\n",
			it.Question, it.Difficulty, it.Discrimination, it.BandRate)
	}

	profiles := diagnose.StudentProfile(records)
	weak := diagnose.WeakSubjects(profiles, *threshold)
	fmt.Println("=== Weak Subjects (ratio < threshold) ===")
	if len(weak) == 0 {
		fmt.Println("  (none)")
	}
	for st, subs := range weak {
		fmt.Printf("  %s: %v\n", st, subs)
	}

	atRisk := diagnose.AtRisk(records, *threshold)
	fmt.Println("=== At-Risk Students ===")
	if len(atRisk) == 0 {
		fmt.Println("  (none)")
	} else {
		fmt.Printf("  %v\n", atRisk)
	}

	if *classA != "" && *classB != "" {
		byClass := score.ByClass(records)
		fmt.Println("=== Class Comparison ===")
		printClass(*classA, byClass[*classA])
		printClass(*classB, byClass[*classB])
	}

	os.Exit(0)
}

func printClass(name string, s score.Stats) {
	if s.N == 0 {
		fmt.Printf("  %s: not found\n", name)
		return
	}
	fmt.Printf("  %s: N=%d Mean=%.4f Median=%.4f Std=%.4f\n", name, s.N, s.Mean, s.Median, s.Std)
}
