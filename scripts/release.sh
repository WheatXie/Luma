#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
ROOT_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
OUT_DIR="$ROOT_DIR/dist/release"
APP_NAME="luma"

TARGETS="
darwin/amd64
darwin/arm64
linux/amd64
linux/arm64
windows/amd64
windows/arm64
"

die() {
    printf 'error: %s\n' "$*" >&2
    exit 1
}

require_cmd() {
    command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

sha256_file() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1"
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1"
    else
        die "required command not found: sha256sum or shasum"
    fi
}

require_cmd go
require_cmd tar
require_cmd zip
if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
    die "required command not found: sha256sum or shasum"
fi

[ -f "$ROOT_DIR/main.go" ] || die "missing $ROOT_DIR/main.go"
for doc in LICENSE README.md README.zh-CN.md; do
    [ -f "$ROOT_DIR/$doc" ] || die "missing required file: $ROOT_DIR/$doc"
done

VERSION=$(sed -n 's/^[[:space:]]*const[[:space:]][[:space:]]*AppVersion[[:space:]]*=[[:space:]]*"\([^"]*\)".*$/\1/p' "$ROOT_DIR/main.go" | head -n 1)
[ -n "$VERSION" ] || die "failed to derive AppVersion from $ROOT_DIR/main.go"

TMP_BASE="${TMPDIR:-/tmp}"
TMP_BASE="${TMP_BASE%/}"
WORK_DIR=$(mktemp -d "${TMP_BASE}/${APP_NAME}-release.XXXXXX")
cleanup() {
    rm -rf "$WORK_DIR"
}
trap cleanup EXIT
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

mkdir -p "$OUT_DIR"

printf 'Building %s %s release archives into %s\n' "$APP_NAME" "$VERSION" "$OUT_DIR"

for target in $TARGETS; do
    goos=${target%/*}
    goarch=${target#*/}

    bin_name="$APP_NAME"
    archive_ext="tar.gz"
    if [ "$goos" = "windows" ]; then
        bin_name="${APP_NAME}.exe"
        archive_ext="zip"
    fi

    stage_dir="$WORK_DIR/${goos}_${goarch}"
    archive_name="${APP_NAME}_${VERSION}_${goos}_${goarch}.${archive_ext}"
    archive_path="$OUT_DIR/$archive_name"

    mkdir -p "$stage_dir"

    printf '  -> %s/%s (%s)\n' "$goos" "$goarch" "$archive_name"
    (
        cd "$ROOT_DIR"
        CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
            go build -trimpath -buildvcs=false -ldflags="-s -w" \
            -o "$stage_dir/$bin_name" .
    )

    cp "$ROOT_DIR/LICENSE" "$ROOT_DIR/README.md" "$ROOT_DIR/README.zh-CN.md" "$stage_dir/"

    rm -f "$archive_path"
    if [ "$archive_ext" = "zip" ]; then
        (
            cd "$stage_dir"
            zip -q -X "$archive_path" "$bin_name" LICENSE README.md README.zh-CN.md
        )
    else
        (
            cd "$stage_dir"
            COPYFILE_DISABLE=1 tar -czf "$archive_path" "$bin_name" LICENSE README.md README.zh-CN.md
        )
    fi
done

CHECKSUM_TMP="$WORK_DIR/SHA256SUMS"
: > "$CHECKSUM_TMP"
for target in $TARGETS; do
    goos=${target%/*}
    goarch=${target#*/}
    archive_ext="tar.gz"
    if [ "$goos" = "windows" ]; then
        archive_ext="zip"
    fi
    archive_name="${APP_NAME}_${VERSION}_${goos}_${goarch}.${archive_ext}"
    (
        cd "$OUT_DIR"
        sha256_file "$archive_name"
    ) >> "$CHECKSUM_TMP"
done
cat "$CHECKSUM_TMP" > "$OUT_DIR/SHA256SUMS"

printf 'Done. Checksums written to %s/SHA256SUMS\n' "$OUT_DIR"
