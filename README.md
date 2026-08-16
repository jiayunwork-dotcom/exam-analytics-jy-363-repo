# exam-analytics

教育考试成绩多维分析与学情诊断 (Exam score multi-dimensional analysis & learning diagnosis).

A pure-Go standard-library module that imports student exam scores from CSV and
computes Classical Test Theory (CTT) statistics, per-subject / per-class stats,
item analysis (difficulty, discrimination, score-band rates), and learning
diagnosis (student profiles, weak subjects, progress across exams, at-risk
students).

It is intended as a gold reference ("题源") for training data: it always compiles,
passes `go vet` / `go test`, and never panics on malformed input (it returns
errors instead).

## Data format

Input is a CSV with header:

```
student,class,subject,question,score,full
```

Each row is one (student, question) response. `score`/`full` are parsed as floats;
`ratio = score / full` (guarded: `full <= 0` yields ratio `0`).

## CLI usage

```
exam-analytics -scores <path> [-classA <name> -classB <name>] [-threshold <float>]
```

- `-scores`   (required) path to the scores CSV. Missing -> prints usage to stderr, exit 2.
- `-classA -classB` (optional) two class names to compare (mean/median).
- `-threshold` (optional, default 0.6) ratio threshold for weak subjects & at-risk.

Exit codes:
- `0` happy path (prints overall stats, per-subject stats, item analysis, weak subjects, at-risk list).
- `1` bad / unreadable / malformed input.
- `2` missing required `-scores` flag.

## Example

```
go run . -scores example/scores.csv
go run . -scores example/scores.csv -classA A -classB B -threshold 0.6
```

See `example/scores.csv` for a sample dataset (>=3 students, >=2 classes,
>=2 subjects, >=3 questions, including low scores so weak/at-risk is meaningful).

## Packages

- `internal/score`    — `ParseScores`, `Overall`, `BySubject`, `ByClass`, `Stats`.
- `internal/item`     — `AnalyzeItem`, `ItemStat` (difficulty / discrimination / band rate).
- `internal/diagnose` — `StudentProfile`, `WeakSubjects`, `Progress`, `AtRisk`.

## Build / verify

```
export GOTOOLCHAIN=local CGO_ENABLED=0
go vet ./...
go build ./...
go test ./...
go run . -scores example/scores.csv
```
