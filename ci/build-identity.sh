#!/usr/bin/env bash
# Prints the build identity: the SHA-256, as 64 lowercase hexadecimal characters, of a list
# with one line for every tracked file outside content/ at the repository's root. A line is
# the file's own SHA-256, two spaces and its path from the root, the form sha256sum prints;
# the lines are sorted bytewise. CI names the code it checked by this value, and the image
# build compiles the same value into the instance (AD-13).
#
#   ci/build-identity.sh git          the files git tracks, read from the working tree
#   ci/build-identity.sh walk         every file under the root, tracked or not, but .git
#                                     and content/: for the image build, whose context holds
#                                     the files and no repository
#   ci/build-identity.sh MODE list    the sorted list itself, to find which file differs
#
# The caller names the mode and nothing guesses it. The mode and the file count go to
# standard error. It refuses, with exit 1, what the list could not name without doubt: a
# path that is not a regular file (a symbolic link, a submodule, a tracked file that is
# missing), a path that holds a newline, a carriage return or a backslash, an index that
# holds an unmerged path, and an empty list. Exit 2 is a usage error. A file's mode is not
# part of the identity.
#
# It runs under bash 3.2 with BSD tools and bash 5 with GNU tools.
set -euo pipefail
export LC_ALL=C
cd "$(dirname "$0")/.."

usage() {
	echo "usage: build-identity.sh git|walk [list]" >&2
	exit 2
}
[ "$#" -le 2 ] || usage
mode="${1:-}"
form="${2-identity}"
case "$mode" in git | walk) ;; *) usage ;; esac
if [ "$#" -eq 2 ] && [ "$form" != list ]; then usage; fi

if command -v sha256sum >/dev/null 2>&1; then hasher=(sha256sum); else hasher=(shasum -a 256); fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

if [ "$mode" = git ]; then
	# A conflicted path is listed once per stage, and no one of them is the file.
	if [ -n "$(git ls-files -u)" ]; then
		echo "build-identity: the index holds an unmerged path" >&2
		exit 1
	fi
	git ls-files -z >"$tmp/found"
else
	find . -path ./.git -prune -o -type d -path ./content -prune -o ! -type d -print0 >"$tmp/found"
fi

n=0
: >"$tmp/names"
while IFS= read -r -d '' p; do
	p="${p#./}"
	case "$p" in content/*) continue ;; esac
	case "$p" in *$'\n'* | *$'\r'* | *\\*)
		echo "build-identity: a path holds a newline, a carriage return or a backslash" >&2
		exit 1
		;;
	esac
	if [ -L "$p" ] || [ ! -f "$p" ]; then
		echo "build-identity: not a regular file: $p" >&2
		exit 1
	fi
	# Hashed as ./path, so a name that opens with a hyphen is never read as an option.
	printf './%s\0' "$p" >>"$tmp/names"
	n=$((n + 1))
done <"$tmp/found"
if [ "$n" -eq 0 ]; then
	echo "build-identity: no file to hash" >&2
	exit 1
fi

xargs -0 "${hasher[@]}" <"$tmp/names" | sed 's|^\([0-9a-f]\{64\}\)  \./|\1  |' | sort >"$tmp/list"
good="$(grep -c '^[0-9a-f]\{64\}  .' "$tmp/list" || true)"
if [ "$good" -ne "$n" ] || [ "$(wc -l <"$tmp/list" | tr -d ' ')" -ne "$n" ]; then
	echo "build-identity: the hasher did not answer for every file" >&2
	exit 1
fi
echo "build-identity: mode=$mode files=$n" >&2
if [ "$form" = list ]; then
	cat "$tmp/list"
else
	"${hasher[@]}" <"$tmp/list" | cut -c1-64
fi
