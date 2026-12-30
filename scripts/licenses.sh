#!/usr/bin/env bash
# Prints the licenses of all that the released binaries contain. Run "make web" first.
set -euo pipefail
cd "$(dirname "$0")/.."

line=$(printf '=%.0s' {1..80})
[ -s web/dist/licenses.txt ] || { echo "web/dist/licenses.txt is missing" >&2; exit 1; }

echo "diffgrip is Copyright (c) 2027 Dai Okabayashi. Its own license is in the file LICENSE."
echo "It contains the software below."
printf '\n%s\nGo %s\n\n' "$line" "$(go env GOVERSION)"
cat "$(go env GOROOT)/LICENSE"

modules=$(for os in linux darwin windows; do
  GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}' .
done | sed '/^$/d' | sort -u)
while IFS=$'\t' read -r name dir; do
  files=$(find "$dir" -maxdepth 1 -type f \( -iname 'licen[sc]e*' -o -iname 'copying*' -o -iname 'notice*' \) | sort)
  [ -n "$files" ] || { echo "$name has no license file" >&2; exit 1; }
  printf '\n%s\n%s\n' "$line" "$name"
  while read -r file; do echo; cat "$file"; done <<< "$files"
done <<< "$modules"

printf '\n%s\n' "$line"
cat web/dist/licenses.txt
