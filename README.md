# tui-fm

Terminal **file manager** built with [Bubble Tea](https://github.com/charmbracelet/bubbletea). Two-pane layout: directory listing on the left, file preview on the right.

## Features

- **Pane navigation** — `j`/`k` move, `l`/Enter open, `h` parent dir
- **Preview** — text files shown in the right pane (binary flagged)
- **Search** — `/` filters the current directory listing
- **Bulk rename** — Space to select, `r` then `find|replace` pattern

## Run

```bash
go build -o tui-fm ./cmd/tui-fm
./tui-fm ~
```

## Layout

```
cmd/tui-fm/       Entrypoint
internal/app/     Bubble Tea model (view/update)
internal/fm/      Filesystem helpers + rename logic
```

## Tests

```bash
go test ./...
```

## License

MIT — see [LICENSE](LICENSE).
