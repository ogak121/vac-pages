package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

type report struct {
	Database       string `json:"database"`
	Mode           string `json:"mode"`
	PagesBefore    int    `json:"pages_before"`
	PagesAfter     int    `json:"pages_after"`
	FreeBefore     int    `json:"free_before"`
	FreeAfter      int    `json:"free_after"`
	ReclaimedPages int    `json:"reclaimed_pages"`
	BytesReclaimed int    `json:"bytes_reclaimed"`
}

func buildReport(db string, pages int, before, after Stats) report {
	mode := "full"
	if pages > 0 {
		mode = "incremental"
	}
	return report{
		Database:       db,
		Mode:           mode,
		PagesBefore:    before.PageCount,
		PagesAfter:     after.PageCount,
		FreeBefore:     before.FreelistCount,
		FreeAfter:      after.FreelistCount,
		ReclaimedPages: Reclaimed(before, after),
		BytesReclaimed: BytesReclaimed(before, after),
	}
}

func runWith(r Runner, db string, pages int, asJSON bool, out io.Writer) error {
	before, err := ReadStats(r, db)
	if err != nil {
		return err
	}
	if err := Vacuum(r, db, pages); err != nil {
		return err
	}
	after, err := ReadStats(r, db)
	if err != nil {
		return err
	}
	rep := buildReport(db, pages, before, after)
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}
	label := "full"
	if pages > 0 {
		label = fmt.Sprintf("incremental (%d pages)", pages)
	}
	fmt.Fprintf(out, "database: %s\n", rep.Database)
	fmt.Fprintf(out, "mode: %s\n", label)
	fmt.Fprintf(out, "pages: %d -> %d\n", rep.PagesBefore, rep.PagesAfter)
	fmt.Fprintf(out, "freelist: %d -> %d\n", rep.FreeBefore, rep.FreeAfter)
	fmt.Fprintf(out, "reclaimed: %d pages (%d bytes)\n", rep.ReclaimedPages, rep.BytesReclaimed)
	return nil
}

func main() {
	pages := flag.Int("pages", 0, "free at most this many pages (0 runs a full VACUUM)")
	asJSON := flag.Bool("json", false, "print the report as JSON")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: vac <app.db> [--pages N] [--json]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *pages < 0 {
		fmt.Fprintln(os.Stderr, "vac: --pages must be zero or positive")
		os.Exit(2)
	}
	if err := runWith(execRunner{}, flag.Arg(0), *pages, *asJSON, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "vac:", err)
		os.Exit(1)
	}
}
