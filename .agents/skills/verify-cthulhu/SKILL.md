---
name: verify-cthulhu
description: Use before claiming any change to the Cthulhu harness is done, and to fill the verification receipt. One command; its exit code is the verdict.
---

# Verify Cthulhu

Run from the repository root, on the exact commit you are about to report:

```sh
cd harness && go build ./... && go vet ./... && go test ./internal/missioncontrol/ ./cmd/cthulhu/ ./internal/
```

Exit 0 is PASS; anything else is FAIL. Paste the command, the commit SHA (`git rev-parse HEAD`) and the last lines of the output into `.cthulhu/receipt.md`. Never report a PASS from a different commit.
