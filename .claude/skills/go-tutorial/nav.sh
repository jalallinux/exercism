#!/usr/bin/env bash
# Rewrites the last line of every tutorial summary as a Previous/Next line,
# in the row order of the index table in tutorial/README.md. Idempotent.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/tutorial"

# One "slug<TAB>title" per index row; a leading "Tutorial: " is dropped from the title.
mapfile -t rows < <(sed -n 's/^| *[0-9][0-9]* *| *\[\(Tutorial: \)\{0,1\}\([^]]*\)\]([^)]*) *| *\[Summary\.md\](\([^/]*\)\/Summary\.md).*/\3\t\2/p' README.md)
[ "${#rows[@]}" -gt 0 ] || { echo "nav.sh: no index rows found in tutorial/README.md" >&2; exit 1; }

link() { printf '%s: [%s](../%s/%s)' "$1" "${rows[$2]#*$'\t'}" "${rows[$2]%%$'\t'*}" "$3"; }

for i in "${!rows[@]}"; do
  slug=${rows[$i]%%$'\t'*}
  for spec in "Summary.md|Previous|Next" "Summary.fa.md|قبلی|بعدی"; do
    IFS='|' read -r file prev next <<<"$spec"
    [ -f "$slug/$file" ] || { echo "nav.sh: missing $slug/$file" >&2; exit 1; }
    nav=""
    [ "$i" -gt 0 ] && nav=$(link "$prev" $((i - 1)) "$file")
    if [ "$i" -lt $((${#rows[@]} - 1)) ]; then
      nav="${nav:+$nav · }$(link "$next" $((i + 1)) "$file")"
    fi
    # Drop an old nav line, normalise the trailing newline, append the new line.
    NAV="$nav" perl -0pi -e 's/\n*(?:Previous|Next|قبلی|بعدی): [^\n]*\n*\z/\n/; s/\n*\z/\n/; $_ .= "\n$ENV{NAV}\n" if $ENV{NAV}' "$slug/$file"
  done
done
