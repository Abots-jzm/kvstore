# kvstore

A simple persistent key-value store written in Go for CSCE 4350
("Build Your Own Database"). Commands are read from STDIN, replies are
written to STDOUT, and every write is appended to `data.db`.

## Build and run

Requires Go 1.23 or newer.

```sh
go build -o kvstore.exe .    # or: go build -o kvstore .
./kvstore.exe                # interactive, shows a "> " prompt
printf 'SET a 1\nGET a\n' | ./kvstore.exe   # piped, no prompt
```

The data file defaults to `data.db` in the current directory; use
`-db path` to choose another file.

## Commands

| Command | Reply |
| --- | --- |
| `SET key value` | `OK` |
| `GET key` | the value, or an empty line if missing |
| `DEL key [key ...]` | number of keys removed |
| `EXISTS key [key ...]` | number of keys that exist |
| `MSET k1 v1 [k2 v2 ...]` | `OK` |
| `MGET k1 [k2 ...]` | one line per key (empty line if missing) |
| `EXPIRE key seconds` | `1` if the TTL was set, `0` if the key is missing |
| `TTL key` | seconds left, `-1` if no expiry, `-2` if missing |
| `RANGE start end` | matching keys in order, then `END` (`""` = open end) |
| `BEGIN` / `COMMIT` / `ABORT` | `OK` |
| `HSET hash field value` | `1` if the field is new, else `0` |
| `HGET hash field` | the value, or an empty line |
| `HGETALL hash` | field and value on alternating lines |
| `LPUSH key value [...]` / `RPUSH key value [...]` | new list length |
| `LPOP key` / `RPOP key` | the removed element, or an empty line |
| `LRANGE key start stop` | elements, one per line (negative indexes count from the end) |
| `INCR key` / `DECR key` | the new value |
| `FLUSHDB` | `OK` |
| `EXIT` | ends the program |

Commands are case-insensitive. Values containing spaces can be quoted:
`SET greeting "hello world"`. Errors are printed as `ERR <message>`.

## Design

```
main.go               entry point: opens data.db, runs the command loop
internal/cli          reads lines, dispatches commands, formats replies
internal/store        typed values, TTLs, transactions, persistence
internal/index        sorted-slice index (no built-in maps)
internal/protocol     tokenizer shared by user input and the log format
```

**Index.** Keys live in a slice kept sorted by key. Lookups use binary
search, and setting an existing key replaces its value (last write wins).
Because the keys are sorted, `RANGE` is a binary search to the start key
followed by a forward scan. Hash fields use the same index type.

**Persistence.** `data.db` is an append-only log with one record per line:
a timestamp followed by the operation, e.g.
`1796599558216 "SET" "a" "1"`. Each record is written and fsynced before
the change is applied in memory. On startup the log is replayed from the
beginning to rebuild the index. Records carry their own timestamp so that
replay checks key expiry exactly as it was when the command ran, and
`EXPIRE` is stored as an absolute deadline so restarts don't reset TTLs.
A torn last line from a crash is ignored.

**Expiry.** Expired keys are removed lazily, the next time they are read.

**Transactions.** After `BEGIN`, changes are applied in memory right away
(so reads see them) but their log records are held back. `COMMIT` writes
them as one block between `TXBEGIN`/`TXEND` markers; replay skips a block
without its end marker. `ABORT` restores a snapshot taken at `BEGIN`.

## Testing

```sh
go test ./...                 # unit tests
golangci-lint run ./...       # lint (config in .golangci.yml)
```

GitHub Actions runs formatting checks, golangci-lint, `go vet`, the tests
with the race detector, and a small restart smoke test on every push.

### Gradebot

Build the binary first, then run the grader from the project directory:

```sh
go build -o kvstore.exe .
gradebot project1 --dir . --run "./kvstore.exe"
```
