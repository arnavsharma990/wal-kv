# wal-kv

A tiny key-value store persisted through an append-only write-ahead log,
in one Go package with no dependencies.

Every mutation is framed as `[length][crc32][payload]` and appended to the
log before it is applied in memory. Opening the store replays the log, so
the on-disk file is the source of truth.

## Usage

```go
store, err := wal.OpenStore("data.wal")
if err != nil {
	log.Fatal(err)
}
defer store.Close()

store.Put("user:1", "arnav")
value, ok := store.Get("user:1")
```

## Layout

- `wal.go` - record framing, log writer and reader
- `store.go` - key value store on top of the log
- `*_test.go` - tests

