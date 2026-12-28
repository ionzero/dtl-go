#!/bin/sh
# Usage: update.sh dtl-folder archive...
#
# Puts a version of DTL into this package. The folder is a copy of the ionzero/dtl
# repository at that version, and the archives are its libdtl for each platform, as
# crates/dtl-c/package.sh makes them and as they are on the release page:
#
#   ./update.sh ../dtl dtl-7.0.0-*.tar.gz
set -e
core=$(cd "$1" && pwd)
shift
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for archive in "$@"; do
    # dtl-7.0.0-linux-x86_64.tar.gz
    name=$(basename "$archive" .tar.gz)
    case "$name" in
        dtl-*-linux-x86_64) platform=linux_amd64 ;;
        dtl-*-linux-aarch64) platform=linux_arm64 ;;
        dtl-*-darwin-x86_64) platform=darwin_amd64 ;;
        dtl-*-darwin-arm64) platform=darwin_arm64 ;;
        *) echo "update.sh: link.go has no platform for $archive" >&2 && exit 1 ;;
    esac
    tar -xzf "$archive" -C "$work"
    mkdir -p "$here/lib/$platform"
    cp "$work/$name/lib/libdtl.a" "$here/lib/$platform/"
    cp "$work/$name/share/doc/dtl/THIRD-PARTY.txt" "$here/lib/$platform/"
done
cp "$core/crates/dtl-c/include/dtl.h" "$core/LICENSE" "$here/"
cp "$core/conformance/cases.jsonl" "$core/conformance/changed.json" "$here/conformance/"
