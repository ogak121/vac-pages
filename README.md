# vac-pages

Small CLI that runs an incremental or full SQLite vacuum and prints the page
counters before and after, so you can see what the file actually reclaimed.

## Quick start

```
go install github.com/ogak121/vac-pages@latest
vac app.db --pages 200
```

Or build from a checkout:

```
go build -o vac .
./vac app.db
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--pages N` | `0` | Free at most N pages with `PRAGMA incremental_vacuum(N)`. Zero runs a full `VACUUM`. |
| `--json` | `false` | Print the report as JSON instead of the text summary. |

The database path is the only positional argument. The tool shells out to the
`sqlite3` binary, so that has to be on `PATH`; it does not link SQLite itself.

## Sample run

```
$ vac app.db --pages 200
database: app.db
mode: incremental (200 pages)
pages: 4096 -> 4096
freelist: 812 -> 612
reclaimed: 200 pages (819200 bytes)
```

With `--json` the same run prints:

```
{
  "database": "app.db",
  "mode": "incremental",
  "pages_before": 4096,
  "pages_after": 4096,
  "free_before": 812,
  "free_after": 612,
  "reclaimed_pages": 200,
  "bytes_reclaimed": 819200
}
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Vacuum finished and the report was printed. |
| `1` | The `sqlite3` call or the report failed. |
| `2` | Bad usage, missing database path, or negative `--pages`. |

## How it works

`PRAGMA page_count`, `PRAGMA freelist_count` and `PRAGMA page_size` go out as one
query, then get parsed line by line with a `bufio.Scanner`. The vacuum runs as a
second statement and the counters are read again. `bytes_reclaimed` is the free
page delta times the page size, with a negative delta clamped to zero.

## Tests

```
go test ./...
```
