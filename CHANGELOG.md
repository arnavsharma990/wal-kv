# Changelog

## v0.1.0

- Length + CRC framed write-ahead log with a replay reader that tolerates a
  truncated tail.
- Key value store with put, get and tombstoned deletes.
- Optional fsync on write and log compaction with directory fsync.
