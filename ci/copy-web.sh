#!/usr/bin/env bash
# Copies the web build (web/dist/, written by `npm run build` in web/) into the Go module's
# embed directory, server/transport/web/static/. go:embed cannot name a path outside the
# module, so the instance embeds this copy, and the `web` job fails when a fresh Linux build
# copied in leaves it changed.
#
# The whole build is copied into a directory beside the old copy. The old copy is moved aside,
# the new one renamed into place, and only then is the old one removed; a failure at any step
# puts the old copy back, so it is left as it was.
set -euo pipefail
cd "$(dirname "$0")/.."

src=web/dist
dst=server/transport/web/static

for entry in app embed console; do
	if [[ ! -f "$src/$entry/index.html" ]]; then
		echo "copy-web: $src/$entry/index.html is missing: run npm run build in web/" >&2
		exit 1
	fi
done

new="$dst.new"
old="$dst.old"
rm -rf "$new" "$old"
mkdir -p "$(dirname "$new")"
# On any failure, put the old copy back if it was moved aside, and drop the new one.
trap '[[ -e "$dst" || ! -e "$old" ]] || mv "$old" "$dst"; rm -rf "$new" "$old"' EXIT
cp -R "$src" "$new"
if [[ -e "$dst" ]]; then
	mv "$dst" "$old"
fi
mv "$new" "$dst"
rm -rf "$old"
trap - EXIT
echo "copy-web: copied $(find "$dst" -type f | wc -l | tr -d ' ') files into $dst"
