# diskguard

Small Go CLI that checks a mount's used space and exits non-zero when usage passes a threshold. Useful in cron jobs and pre-deploy checks.

go run . /var --max 85

Exit code 0 means below the limit. Exit code 1 means at or above it. The threshold is a percentage, so 85 fails at 85 percent used.

Build a binary with `go build -o diskguard .` and run `./diskguard /var --max 85`.

The default limit is 85 percent when `--max` is omitted.
