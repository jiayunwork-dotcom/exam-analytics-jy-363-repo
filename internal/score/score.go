// Package score parses exam score CSV files and computes Classical Test Theory
// (CTT) aggregate statistics over score/full ratios.
package score

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
)

// Record is a single (student, question) response row.
type Record struct {
	Student, Class, Subject, Question string
	Score, Full                       float64
}

// expectedHeader is the required CSV header.
var expectedHeader = []string{"student", "class", "subject", "question", "score", "full"}

// Ratio returns score/full, guarding against non-positive full (-> 0).
func Ratio(r Record) float64 {
	if r.Full <= 0 {
		return 0
	}
	return r.Score / r.Full
}

// ParseScores reads and validates the scores CSV. It returns an error when the
// file is missing, unreadable, has a malformed header, a wrong column count, or
// a non-numeric score/full value. It never panics on input.
func ParseScores(path string) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open scores file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty file: no header row")
	}
	header := rows[0]
	if len(header) != len(expectedHeader) {
		return nil, fmt.Errorf("malformed header: expected %d columns, got %d", len(expectedHeader), len(header))
	}
	for i, h := range expectedHeader {
		if header[i] != h {
			return nil, fmt.Errorf("malformed header: column %d expected %q, got %q", i, h, header[i])
		}
	}

	records := make([]Record, 0, len(rows)-1)
	for line, row := range rows[1:] { // line is 0-based index into data rows
		if len(row) != 6 {
			return nil, fmt.Errorf("malformed row %d: expected 6 fields, got %d", line+2, len(row))
		}
		score, err := strconv.ParseFloat(row[4], 64)
		if err != nil {
			return nil, fmt.Errorf("malformed row %d: non-numeric score %q", line+2, row[4])
		}
		full, err := strconv.ParseFloat(row[5], 64)
		if err != nil {
			return nil, fmt.Errorf("malformed row %d: non-numeric full %q", line+2, row[5])
		}
		records = append(records, Record{
			Student:  row[0],
			Class:    row[1],
			Subject:  row[2],
			Question: row[3],
			Score:    score,
			Full:     full,
		})
	}
	return records, nil
}

// Stats holds aggregate statistics over a set of ratios.
type Stats struct {
	Mean, Median, Std, Min, Max float64
	N                           int
}

// Overall computes stats over all records' score/full ratios. Nil/empty input
// returns Stats{N:0} (all zero) and never panics.
func Overall(records []Record) Stats {
	if len(records) == 0 {
		return Stats{N: 0}
	}
	ratios := make([]float64, 0, len(records))
	for _, rec := range records {
		ratios = append(ratios, Ratio(rec))
	}
	return computeStats(ratios)
}

// BySubject computes per-subject stats over that subject's records.
func BySubject(records []Record) map[string]Stats {
	var groups map[string][]float64
	for _, rec := range records {
		if groups == nil {
			groups = map[string][]float64{}
		}
		groups[rec.Subject] = append(groups[rec.Subject], Ratio(rec))
	}
	var result map[string]Stats
	for subj, rs := range groups {
		if result == nil {
			result = make(map[string]Stats, len(groups))
		}
		result[subj] = computeStats(rs)
	}
	return result
}

// ByClass computes per-class stats over that class's records.
func ByClass(records []Record) map[string]Stats {
	groups := map[string][]float64{}
	for _, rec := range records {
		groups[rec.Class] = append(groups[rec.Class], Ratio(rec))
	}
	result := make(map[string]Stats, len(groups))
	for cls, rs := range groups {
		result[cls] = computeStats(rs)
	}
	return result
}

// computeStats derives Stats from a slice of ratios.
func computeStats(ratios []float64) Stats {
	n := len(ratios)
	if n == 0 {
		return Stats{N: 0}
	}
	min, max := ratios[0], ratios[0]
	var sum float64
	for _, v := range ratios {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	mean := sum / float64(n)
	var varSum float64
	for _, v := range ratios {
		d := v - mean
		varSum += d * d
	}
	return Stats{
		Mean:   mean,
		Median: median(ratios),
		Std:    math.Sqrt(varSum / float64(n)),
		Min:    min,
		Max:    max,
		N:      n,
	}
}

// median returns the median of a copy of vals (no mutation of caller slice).
func median(vals []float64) float64 {
	s := make([]float64, len(vals))
	copy(s, vals)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}
