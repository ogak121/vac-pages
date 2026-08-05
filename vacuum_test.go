package main

import (
	"bytes"
	"strings"
	"testing"
)

type fakeRunner struct {
	outputs []string
	calls   [][]string
}

func (f *fakeRunner) Run(name string, args ...string) (string, error) {
	call := append([]string{name}, args...)
	f.calls = append(f.calls, call)
	if len(f.outputs) == 0 {
		return "", nil
	}
	out := f.outputs[0]
	f.outputs = f.outputs[1:]
	return out, nil
}

func TestParsePragma(t *testing.T) {
	stats, err := ParsePragma("4096\n812\n4096\n")
	if err != nil {
		t.Fatalf("ParsePragma returned error: %v", err)
	}
	if stats.PageCount != 4096 || stats.FreelistCount != 812 || stats.PageSize != 4096 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestParsePragmaRejectsText(t *testing.T) {
	if _, err := ParsePragma("4096\nnot-a-number\n4096\n"); err == nil {
		t.Fatal("expected an error for non-numeric input")
	}
}

func TestParsePragmaWrongCount(t *testing.T) {
	if _, err := ParsePragma("4096\n812\n"); err == nil {
		t.Fatal("expected an error for a short pragma reply")
	}
}

func TestVacuumStatements(t *testing.T) {
	incremental := &fakeRunner{}
	if err := Vacuum(incremental, "app.db", 200); err != nil {
		t.Fatalf("Vacuum returned error: %v", err)
	}
	got := incremental.calls[0]
	if len(got) != 3 || got[2] != "PRAGMA incremental_vacuum(200);" {
		t.Fatalf("unexpected incremental call: %v", got)
	}

	full := &fakeRunner{}
	if err := Vacuum(full, "app.db", 0); err != nil {
		t.Fatalf("Vacuum returned error: %v", err)
	}
	if got := full.calls[0]; got[2] != "VACUUM;" {
		t.Fatalf("unexpected full call: %v", got)
	}
}

func TestRunWithText(t *testing.T) {
	r := &fakeRunner{outputs: []string{"40\n12\n4096\n", "", "40\n2\n4096\n"}}
	var buf bytes.Buffer
	if err := runWith(r, "app.db", 10, false, &buf); err != nil {
		t.Fatalf("runWith returned error: %v", err)
	}
	text := buf.String()
	if !strings.Contains(text, "reclaimed: 10 pages (40960 bytes)") {
		t.Fatalf("unexpected report text: %q", text)
	}
	if len(r.calls) != 3 {
		t.Fatalf("expected 3 sqlite3 calls, got %d", len(r.calls))
	}
}

func TestRunWithJSON(t *testing.T) {
	r := &fakeRunner{outputs: []string{"40\n12\n4096\n", "", "40\n2\n4096\n"}}
	var buf bytes.Buffer
	if err := runWith(r, "app.db", 10, true, &buf); err != nil {
		t.Fatalf("runWith returned error: %v", err)
	}
	text := buf.String()
	if !strings.Contains(text, "\"bytes_reclaimed\": 40960") {
		t.Fatalf("unexpected json report: %q", text)
	}
	if !strings.Contains(text, "\"mode\": \"incremental\"") {
		t.Fatalf("missing mode in json report: %q", text)
	}
}
