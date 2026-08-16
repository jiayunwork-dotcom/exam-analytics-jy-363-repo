// Package item performs item analysis: difficulty, discrimination, and score-band
// rates per question, following a Classical Test Theory (CTT) approach.
package item

import (
	"sort"

	"exam-analytics/internal/score"
)

// ItemStat holds item-analysis results for one question.
type ItemStat struct {
	Question       string
	Difficulty     float64 // mean(score/full) over all records, clamped to [0,1]
	Discrimination float64 // mean(ratio|top) - mean(ratio|bottom); 0 if a group is empty
	BandRate       map[string]float64
}

// AnalyzeItem returns one ItemStat per distinct question, in deterministic
// (ascending question) order. Students are split into top/bottom groups by their
// TOTAL overall ratio: top 27% vs bottom 27% when >=8 students, otherwise top
// half vs bottom half. An empty record set returns an empty (non-nil) slice.
func AnalyzeItem(records []score.Record) []ItemStat {
	byQ := map[string][]score.Record{}
	for _, rec := range records {
		byQ[rec.Question] = append(byQ[rec.Question], rec)
	}

	// Build student -> overall mean ratio from ALL their records.
	studentRatios := map[string][]float64{}
	for _, rec := range records {
		studentRatios[rec.Student] = append(studentRatios[rec.Student], score.Ratio(rec))
	}
	studentRatio := map[string]float64{}
	students := make([]string, 0, len(studentRatios))
	for st, rs := range studentRatios {
		studentRatio[st] = mean(rs)
		students = append(students, st)
	}
	sort.Slice(students, func(i, j int) bool {
		return studentRatio[students[i]] < studentRatio[students[j]]
	})

	topSet, bottomSet := splitGroups(students)

	questions := make([]string, 0, len(byQ))
	for q := range byQ {
		questions = append(questions, q)
	}
	sort.Strings(questions)

	result := make([]ItemStat, 0, len(questions))
	for _, q := range questions {
		recs := byQ[q]
		var total float64
		counts := map[string]float64{"0": 0, "low": 0, "mid": 0, "full": 0}
		var topRatios, bottomRatios []float64
		for _, rec := range recs {
			r := score.Ratio(rec)
			total += r
			switch {
			case r == 0:
				counts["0"]++
			case r < 0.6:
				counts["low"]++
			case r < 1.0:
				counts["mid"]++
			default: // r == 1.0 (r cannot exceed 1 for valid score<=full)
				counts["full"]++
			}
			if topSet[rec.Student] {
				topRatios = append(topRatios, r)
			}
			if bottomSet[rec.Student] {
				bottomRatios = append(bottomRatios, r)
			}
		}
		n := float64(len(recs))

		difficulty := 0.0
		if n > 0 {
			difficulty = total / n
		}
		if difficulty < 0 {
			difficulty = 0
		}
		if difficulty > 1 {
			difficulty = 1
		}

		disc := 0.0
		if len(topRatios) > 0 && len(bottomRatios) > 0 {
			disc = mean(topRatios) - mean(bottomRatios)
		}

		bandRate := map[string]float64{}
		for k, c := range counts {
			if n > 0 {
				bandRate[k] = c / n
			} else {
				bandRate[k] = 0
			}
		}

		result = append(result, ItemStat{
			Question:       q,
			Difficulty:     difficulty,
			Discrimination: disc,
			BandRate:       bandRate,
		})
	}
	return result
}

// splitGroups returns two sets (top, bottom) of students based on overall ratio.
func splitGroups(students []string) (map[string]bool, map[string]bool) {
	n := len(students)
	top := map[string]bool{}
	bottom := map[string]bool{}
	if n == 0 {
		return top, bottom
	}
	var k int
	if n >= 8 {
		k = int(float64(n) * 0.27)
		if k < 1 {
			k = 1
		}
	} else {
		k = n / 2
		if k < 1 {
			k = 1
		}
	}
	for _, st := range students[n-k:] {
		top[st] = true
	}
	for _, st := range students[:k] {
		bottom[st] = true
	}
	return top, bottom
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
