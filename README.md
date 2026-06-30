# jmerge-cli

Merge JSONL shards by key. The newest record wins based on `updated_at`, or the later line when no timestamp is present.

```sh
go run . parts/*.jsonl --key id
```

Output is sorted by key and written as JSONL to stdout. Use `--out merged.jsonl` to write a file and `--time-field ts` to compare a different timestamp field.

Test with:

```sh
go test ./...
```
