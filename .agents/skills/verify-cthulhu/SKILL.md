---
name: verify-cthulhu
description: Use before claiming any change to the Cthulhu harness is done, and to fill the verification receipt. One command, the same pipeline GitHub CI runs; its exit code is the verdict.
---

# Verify Cthulhu

Run from the repository root, on the exact commit you are about to report:

```sh
make ci
```

`make ci` is what `.github/workflows` runs: lint, gofmt, go vet, `go test -race ./...` and the e2e script, on a clean copy of the candidate. Exit 0 is PASS; anything else is FAIL. A narrower command (only `go test`, only `go vet`) is not a PASS: version 1 of this skill ran `go test` without `gofmt`, and GitHub CI failed on commit c50c59c for a file that needed formatting.

Paste the command, the commit SHA (`git rev-parse HEAD`) and the last lines of the output into `.cthulhu/receipt.md`. Never report a PASS from a different commit.
