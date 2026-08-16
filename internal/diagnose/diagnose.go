// Package diagnose builds student/learning profiles and flags weak or at-risk
// students from exam score records. All functions are nil-safe.
package diagnose

import (
	"sort"

	"exam-analytics/internal/score"
)

// StudentProfile returns profile[student][subject] = mean score/full ratio for
// that student+subject.
func StudentProfile(records []score.Record) map[string]map[string]float64 {
	acc := map[string]map[string][]float64{}
	for _, rec := range records {
		if acc[rec.Student] == nil {
			acc[rec.Student] = map[string][]float64{}
		}
		acc[rec.Student][rec.Subject] = append(acc[rec.Student][rec.Subject], score.Ratio(rec))
	}
	result := make(map[string]map[string]float64, len(acc))
	for st, subs := range acc {
		result[st] = map[string]float64{}
		for subj, rs := range subs {
			result[st][subj] = mean(rs)
		}
	}
	return result
}

// WeakSubjects returns, for each student, the subjects whose ratio < threshold.
// Nil input returns nil; an empty profile returns an empty map.
func WeakSubjects(profiles map[string]map[string]float64, threshold float64) map[string][]string {
	if profiles == nil {
		return nil
	}
	result := map[string][]string{}
	for st, subs := range profiles {
		var weak []string
		for subj, r := range subs {
			if r < threshold {
				weak = append(weak, subj)
			}
		}
		sort.Strings(weak)
		if len(weak) > 0 {
			result[st] = weak
		}
	}
	return result
}

// Progress returns, per student, the delta of overall mean ratio (after - before).
// Nil-safe: nil/empty inputs yield an empty map.
func Progress(before, after []score.Record) map[string]float64 {
	students := map[string]bool{}
	for _, rec := range before {
		students[rec.Student] = true
	}
	for _, rec := range after {
		students[rec.Student] = true
	}
	result := make(map[string]float64, len(students))
	for st := range students {
		result[st] = studentMean(after, st) - studentMean(before, st)
	}
	return result
}

// AtRisk returns students whose overall mean ratio < threshold, sorted ascending.
// Nil-safe: empty input returns an empty slice.
func AtRisk(records []score.Record, threshold float64) []string {
	acc := map[string][]float64{}
	for _, rec := range records {
		acc[rec.Student] = append(acc[rec.Student], score.Ratio(rec))
	}
	var atRisk []string
	for st, rs := range acc {
		if mean(rs) < threshold {
			atRisk = append(atRisk, st)
		}
	}
	sort.Strings(atRisk)
	return atRisk
}

// studentMean returns the mean ratio of a student's records (0 if none).
func studentMean(records []score.Record, st string) float64 {
	var rs []float64
	for _, rec := range records {
		if rec.Student == st {
			rs = append(rs, score.Ratio(rec))
		}
	}
	return mean(rs)
}

// mean returns the arithmetic mean; empty input returns 0.
func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var s float64
	for _, v := range vals {
		s += v
	}
	return s / float64(len(vals))
}
