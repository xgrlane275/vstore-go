# vstore-go

vstore-go is a small file-backed vector store for learning how cosine search works. It keeps vectors in a JSONL file, so you can inspect the data with normal text tools. Everything is Go standard library.

## Quick start

```sh
git clone https://github.com/xgrlane275/vstore-go
cd vstore-go
go run . --file demo.jsonl put a a.json
go run . --file demo.jsonl query a.json
```

Create `a.json` and `b.json` as JSON arrays:

```json
[1, 0, 0]
```

```json
[0.9, 0.1, 0]
```

Sample query output:

```text
a 1.0000
b 0.9939
```

## Commands and flags

| Flag / command | Meaning |
| --- | --- |
| `--file path` | JSONL store path. Default `vectors.jsonl`. |
| `--limit n` | Max query results. Default `5`. |
| `put <id> <vec.json>` | Add or replace one vector. |
| `query <vec.json>` | Cosine search against stored vectors. |
| `list` | Print ids, dimensions, and values. |
| `delete <id>` | Remove a vector. Exits 1 if missing. |

Flags go before the command:

```sh
go run . --file demo.jsonl --limit 2 query a.json
```

The store skips vectors with a different dimension from the query. A zero vector cannot be scored with cosine similarity, so `query` exits with an error if the query is all zeros. `put` rejects NaN and infinite values.

## Tests

```sh
go test ./...
```

The tests use temporary files and do not need network access.
