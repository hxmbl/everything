# Working on everything

[`main.go`](main.go) walks inputs and handles exit status. Flags are in `internal/cli`; inclusion and file classification are in `internal/ignore` and `internal/classify`; output setup and formatting are in `internal/output`. Keep JSON and JSONL stdout free of diagnostics. A reported input skip is not a write failure: a failed write or flush must produce a non-zero exit with the original error still visible. Use synthetic files in a temp directory rather than dumping a real working tree.

## Verify

Use the Go version in `go.mod`. For format changes, start with `go test ./internal/output`. For writer-error propagation, run `go test ./internal/output -run '^TestProcessFileWriteError$'` and `go test . -run '^TestWriteFailureExitsNonZero$'`; the CLI test skips on platforms without file-size-limit support. For behavior changes, run `go test ./...`, `go vet ./...` and `go build -o "$(mktemp -d)/everything-dev" .` from the root. The [release workflow](.github/workflows/release.yml) runs on tags only, so it does not replace local verification.

Be professionally curious: understand why the code is this way before changing it.
