#!/usr/bin/env bash

set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."

DIST_DIR="dist"
SRC_DIR="src"

mkdir -p "$DIST_DIR"

build() {
  local mode="$1"
  local name="$2"
  local src="${3:-$name}"
  local extra_ldflags="${4:-}"
  local ldflags="-s -w"

  case "$mode" in
    gui) ldflags+=" -H windowsgui" ;;
    cli) ;;
    *) printf 'Unknown build mode: %s\n' "$mode" >&2; return 1 ;;
  esac

  if [[ -n "$extra_ldflags" ]]; then
    ldflags+=" $extra_ldflags"
  fi

  printf 'Building %s.exe\n' "$name"

  GOOS=windows CGO_ENABLED=0 go build -trimpath -ldflags "$ldflags" \
    -o "$DIST_DIR/$name.exe" "./$SRC_DIR/$src"
}

build gui zed
build gui vscode
build gui paint
build gui wt
build gui insiders
build gui 2_sumatra sumatra "-X main.appDataDirName=SumatraPDF2"
build gui 3_sumatra sumatra "-X main.appDataDirName=SumatraPDF3"
build cli unpack
build cli devmode
