#!/bin/sh
# Makes every table cell in the given Markdown files right-to-left by starting
# it with U+2067 (RLI, invisible). Renderers give table cells no dir="auto",
# so a Persian first word alone leaves the cell left-to-right. Idempotent.
# Default: every tutorial/*/Summary.fa.md.
# ponytail: treats every line starting with "|" as a table row and every "|"
# as a cell border; teach it code fences and code spans if a table needs "|".
cd "$(dirname "$0")/../../.." || exit 1
[ $# -eq 0 ] && set -- tutorial/*/Summary.fa.md
exec perl -CSD -i -pe '
  next unless /^\|/ and not /^\|[\s:|-]+$/;
  s/\|[ \t]*\x{2067}?[ \t]*(?=\S)/| \x{2067}/g;
' "$@"
