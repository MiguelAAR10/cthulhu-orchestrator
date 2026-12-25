#!/usr/bin/env bash
# Records which /cthulhu skill this source ships, for `cthulhu revisar-instalacion`.
# Run it after changing any file in skills/cthulhu, and commit the result.
set -euo pipefail
cd "$(dirname "$0")/../skills/cthulhu"
LC_ALL=C sha256sum -- * > ../../harness/internal/cli/huella_skill.txt
