#!/usr/bin/env bash
# Copies the supplier pack at the repository root into the Go module's embed directory,
# server/adapters/pack/pack/. go:embed cannot name a path outside the module, so the
# instance embeds this copy, and TestTheEmbeddedPackIsCurrent fails when it is stale.
#
# Only the seven named files are copied. The five data files are required; the manifest
# and its signature are copied when present, both or neither. The files are copied into a
# directory beside the old copy, which is replaced only once every copy has succeeded, so a
# failure leaves it as it was.
set -euo pipefail
cd "$(dirname "$0")/.."

src=pack
dst=server/adapters/pack/pack
data=(jurisdictions.json lexicon.json resources.json routing.json statements.json)

for f in "${data[@]}"; do
	if [[ ! -f "$src/$f" ]]; then
		echo "copy-pack: $src/$f is missing" >&2
		exit 1
	fi
done
files=("${data[@]}")
if [[ -f "$src/manifest.json" && -f "$src/manifest.sig" ]]; then
	files+=(manifest.json manifest.sig)
elif [[ -e "$src/manifest.json" || -e "$src/manifest.sig" ]]; then
	echo "copy-pack: $src holds one of manifest.json and manifest.sig without the other" >&2
	exit 1
fi

new="$dst.new"
rm -rf "$new"
mkdir -p "$new"
trap 'rm -rf "$new"' EXIT
for f in "${files[@]}"; do
	cp "$src/$f" "$new/$f"
done
rm -rf "$dst"
mv "$new" "$dst"
trap - EXIT
echo "copy-pack: copied ${#files[@]} files into $dst"
