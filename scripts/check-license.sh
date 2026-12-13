#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Checks the project's licensing in two ways (run from anywhere in the repo):
#
#  1. LICENSE starts with our Required Notice line, and the rest is the
#     unmodified PolyForm Noncommercial 1.0.0 text. The SHA-256 below is of
#     https://polyformproject.org/licenses/noncommercial/1.0.0.txt
#     as published (4,563 bytes).
#  2. Every tracked source file (.go .ts .tsx .js .css .py .sh) has the
#     two-line copyright and SPDX header within its first five lines.
#     Generated files ("Code generated ... DO NOT EDIT.") are skipped.
#
# To fix a missing header, add these two lines at the top of the file
# (after a #! line if it has one), in that language's comment style:
#   Copyright 2026 Harrison Kyle Wiseman
#   SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

notice='Required Notice: Copyright 2026 Harrison Kyle Wiseman (https://github.com/hkwiseman/pwhfl)'
polyform_sha256='ffcca38841adb694b6f380647e15f17c446a4d1656fed51a1e2041d064c94cc8'
copyright='Copyright 2026 Harrison Kyle Wiseman'
spdx='SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0'

failed=0

if [[ "$(head -n 1 LICENSE)" != "$notice" ]]; then
  echo "LICENSE: first line must be: $notice"
  failed=1
fi
if [[ -n "$(sed -n 2p LICENSE)" ]]; then
  echo "LICENSE: line 2 must be blank"
  failed=1
fi
actual=$(tail -n +3 LICENSE | sha256sum | cut -d' ' -f1)
if [[ "$actual" != "$polyform_sha256" ]]; then
  echo "LICENSE: the PolyForm text was changed (sha256 $actual)"
  failed=1
fi

missing=0
while IFS= read -r -d '' file; do
  top=$(head -n 5 "$file")
  if grep -qE 'Code generated .* DO NOT EDIT\.' <<<"$top"; then
    continue
  fi
  if ! grep -qF "$copyright" <<<"$top" || ! grep -qF "$spdx" <<<"$top"; then
    echo "missing license header: $file"
    missing=$((missing + 1))
  fi
done < <(git ls-files -z -- '*.go' '*.ts' '*.tsx' '*.js' '*.css' '*.py' '*.sh')

if ((missing > 0)); then
  echo "$missing file(s) need the header. See the top of $0 for the two lines."
  failed=1
fi

if ((failed)); then
  exit 1
fi
echo "License checks passed."
