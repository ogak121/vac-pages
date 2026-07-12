package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Runner runs an external command and returns its combined output.
type Runner interface {
	Run(name string, args ...string) (string, error)
}

// execRunner shells out to the sqlite3 binary that is already on PATH.
type execRunner struct{}

func (execRunner) Run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}

// Stats holds the page counters reported by SQLite.
type Stats struct {
	PageCount     int
	FreelistCount int
	PageSize      int
}

// ParsePragma reads the three integer lines produced by the stats query.
func ParsePragma(out string) (Stats, error) {
	values := make([]int, 0, 3)
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return Stats{}, fmt.Errorf("parse pragma value %q: %w", line, err)
		}
		values = append(values, n)
	}
	if err := scanner.Err(); err != nil {
		return Stats{}, err
	}
	if len(values) != 3 {
		return Stats{}, fmt.Errorf("expected 3 pragma values, got %d", len(values))
	}
	return Stats{PageCount: values[0], FreelistCount: values[1], PageSize: values[2]}, nil
}

const statsQuery = "PRAGMA page_count; PRAGMA freelist_count; PRAGMA page_size;"

// ReadStats asks the sqlite3 shell for the current page counters.
func ReadStats(r Runner, db string) (Stats, error) {
	out, err := r.Run("sqlite3", db, statsQuery)
	if err != nil {
		return Stats{}, fmt.Errorf("read stats: %w", err)
	}
	return ParsePragma(out)
}

// Vacuum runs an incremental vacuum when pages is positive, otherwise a full one.
func Vacuum(r Runner, db string, pages int) error {
	stmt := "VACUUM;"
	if pages > 0 {
		stmt = fmt.Sprintf("PRAGMA incremental_vacuum(%d);", pages)
	}
	if _, err := r.Run("sqlite3", db, stmt); err != nil {
		return fmt.Errorf("vacuum: %w", err)
	}
	return nil
}

// Reclaimed reports how many free pages the vacuum removed.
func Reclaimed(before, after Stats) int {
	diff := before.FreelistCount - after.FreelistCount
	if diff < 0 {
		return 0
	}
	return diff
}

// BytesReclaimed converts the reclaimed page count into bytes.
func BytesReclaimed(before, after Stats) int {
	return Reclaimed(before, after) * before.PageSize
}
