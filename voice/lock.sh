#!/usr/bin/env bash
# Writes the three lock files from requirements.in, constraints.txt and overrides.txt:
#
#   requirements-cpu.txt     Linux, torch's processor build: the image CI builds and runs
#   requirements-gpu.txt     Linux, CUDA 12: the image that runs on an operator's GPU
#   requirements-macos.txt   Apple silicon, for a developer's machine
#
# Every package has its hashes and only wheels are taken, so nothing is built at install time.
# It needs uv 0.12 or later. A version already in a lock is kept while it still fits; to move
# one, change its pin in requirements.in or constraints.txt and run this again.
set -euo pipefail
cd "$(dirname "$0")"

# The recogniser's runtime has no wheel for a macOS older than 14.
export MACOSX_DEPLOYMENT_TARGET=14.0

lock() { # output, platform, runtime, then uv's extra arguments
	local out="$1" platform="$2" runtime="$3"
	shift 3
	printf '%s\n' "$runtime" | uv pip compile --quiet requirements.in - \
		--constraints constraints.txt --overrides overrides.txt \
		--python-version 3.12 --python-platform "$platform" \
		--generate-hashes --only-binary :all: --no-header --emit-index-url \
		--default-index https://pypi.org/simple "$@" -o "$out"
	echo "lock: $out holds $(grep -c '==' "$out") packages"
}

# torch's processor build has a version name of its own, 2.6.0+cpu, and is only on torch's own
# index. With two indexes uv must be told to look in both for every package; the hashes are
# what make that safe.
lock requirements-cpu.txt x86_64-manylinux_2_28 'onnxruntime==1.24.4' \
	--extra-index-url https://download.pytorch.org/whl/cpu --index-strategy unsafe-best-match
lock requirements-gpu.txt x86_64-manylinux_2_28 'onnxruntime-gpu==1.24.4'
lock requirements-macos.txt aarch64-apple-darwin 'onnxruntime==1.24.4'
