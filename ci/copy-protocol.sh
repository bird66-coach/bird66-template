#!/usr/bin/env bash
# Copies the protocol's schemas at the repository root into the Go module's embed directory,
# server/transport/protocol/schemas/. go:embed cannot name a path outside the module, so the
# instance embeds this copy, and protocolcheck fails when it is stale.
#
# protocol/ holds JSON files and nothing else; any other file, a dot-file or a directory
# included, stops the script. The files are copied into a directory beside the old copy,
# which is replaced only once every copy has succeeded, so a failure leaves it as it was.
set -euo pipefail
cd "$(dirname "$0")/.."

src=protocol
dst=server/transport/protocol/schemas

shopt -s nullglob dotglob
files=("$src"/*)
if [[ ${#files[@]} -eq 0 ]]; then
	echo "copy-protocol: $src holds no schema" >&2
	exit 1
fi
for f in "${files[@]}"; do
	if [[ ! -f "$f" || "$f" != "$src"/[!.]*.json ]]; then
		echo "copy-protocol: $f is not a schema" >&2
		exit 1
	fi
done

new="$dst.new"
rm -rf "$new"
mkdir -p "$new"
trap 'rm -rf "$new"' EXIT
cp "${files[@]}" "$new/"
rm -rf "$dst"
mv "$new" "$dst"
trap - EXIT
echo "copy-protocol: copied ${#files[@]} files into $dst"
