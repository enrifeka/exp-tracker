@AGENTS.md

## Claude Code

- Before finishing a change, run `go test ./...`. If `frontend/src` changed, also run
  `cd frontend && npm run build`.
- To see the UI, start the server on a test DB (never `expenses.db`), e.g.
  `go run . -addr 127.0.0.1:8099 -db /tmp/demo.db`, and open it in the browser pane.
- Reply to the user in Albanian.
