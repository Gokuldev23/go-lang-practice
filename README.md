# Go for Web Devs — Hands-On Path

A practical Go course for someone who already builds web apps. We skip the
"what is a loop" theory and focus on **how Go differs** from JS/Python/PHP,
then build a real CRUD API + frontend.

## Roadmap

| Phase | Folder | What you learn |
|-------|--------|----------------|
| 1. Basics | `1-basics/` | Go syntax, types, structs, slices/maps, error handling — mapped to concepts you know |
| 2. CRUD API (in-memory) | `2-crud-api/` | `net/http`, routing, JSON, REST handlers — data in a map |
| 3. Persistence | `2-crud-api/` | Swap the map for SQLite, no API changes |
| 4. Frontend | `2-crud-api/web/` | Vanilla HTML+JS talking to your API via `fetch()` |

## How to run anything

```bash
# Run a basics lesson (each folder is a standalone program):
go run ./1-basics/1-hello

# Run the API later:
cd 2-crud-api && go run .
```

## Mental model shifts coming from JS/Python

- **Compiled & statically typed** — errors caught before running, single binary output.
- **No exceptions** — errors are return values you check explicitly.
- **No classes** — `struct` + methods + interfaces instead.
- **Capitalization = visibility** — `Name` is exported (public), `name` is private.
- **Built-in concurrency** — goroutines & channels (we touch this later).
- **`gofmt`** — one official formatting style, no debates.
# go-lang-practice
