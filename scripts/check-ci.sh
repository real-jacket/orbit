#!/usr/bin/env bash
#
# check-ci.sh — mirror .github/workflows/ci.yml locally before pushing/releasing.
# Uses "$(go env GOROOT)/bin/gofmt" so gofmt matches the Go version in go.mod
# even when PATH points at an older Go shim that auto-switches via GOTOOLCHAIN.

set -euo pipefail

project_dir="$(cd "$(dirname "$0")/.." && pwd)"
cd "$project_dir"

go_cmd="${GO:-go}"
node_cmd="${NODE:-node}"
mygo_version="v0.6.4"

goroot="$("$go_cmd" env GOROOT)"
gofmt_cmd="$goroot/bin/gofmt"
if [ ! -x "$gofmt_cmd" ]; then
  printf 'gofmt not found in active Go toolchain: %s\n' "$gofmt_cmd" >&2
  exit 1
fi

run_mygo() {
  if [ -n "${MYGO:-}" ]; then
    if command -v "$MYGO" >/dev/null 2>&1; then
      "$MYGO" "$@"
      return
    fi
  elif command -v mygo >/dev/null 2>&1; then
    mygo "$@"
    return
  fi
  "$go_cmd" run "github.com/egoist/mygo/cmd/mygo@${mygo_version}" "$@"
}

step() {
  printf '\n==> %s\n' "$1"
}

step "[1/10] Toolchain"
"$go_cmd" version
sw_vers
printf 'gofmt: %s\n' "$gofmt_cmd"
"$node_cmd" -v

step "[2/10] gofmt (matching go.mod toolchain)"
unformatted="$("$gofmt_cmd" -l .)"
if [ -n "$unformatted" ]; then
  printf 'These files are not gofmt'\''d under %s:\n%s\n' "$gofmt_cmd" "$unformatted" >&2
  printf 'Fix with: "%s" -w .\n' "$gofmt_cmd" >&2
  exit 1
fi

step "[3/10] go vet"
"$go_cmd" vet ./...

step "[4/10] mygo generate (verify mygo.ts is current)"
run_mygo generate
git diff --exit-code -- mygo.ts

step "[5/10] go test"
"$go_cmd" test ./... -count=1

step "[6/10] go test -race"
"$go_cmd" test -race -count=1 . ./internal/analyze ./internal/scanner

step "[7/10] Frontend regression & i18n checks"
"$node_cmd" scripts/test-ui.cjs
"$node_cmd" scripts/test-run.cjs
"$node_cmd" scripts/test-i18n.cjs
"$node_cmd" scripts/test-i18n-go.cjs

step "[8/10] WebKit layout and interaction checks (full suite)"
reduce_motion="$(defaults read com.apple.universalaccess reduceMotion 2>/dev/null || echo 0)"
if [ "$reduce_motion" = "1" ]; then
  printf 'Warning: macOS Reduce Motion is enabled; motion scenarios may fail (CI sets reduceMotion=false).\n' >&2
fi
make NODE="$node_cmd" test-ui-webkit

step "[9/10] go build"
"$go_cmd" build -v ./...

step "[10/10] Package .app bundle & verify layout"
run_mygo build --skip-dmg
bundle="build/$("$go_cmd" env GOOS)-$("$go_cmd" env GOARCH)/orbit.app"
test -d "$bundle"
test -x "$bundle/Contents/MacOS/orbit"
test -f "$bundle/Contents/Info.plist"
plutil -lint "$bundle/Contents/Info.plist"
grep -aq "MOLE_STUDIO_STATE_V8" "$bundle/Contents/MacOS/orbit"
test -f "$bundle/Contents/Resources/AppIcon.icns"
case "$(plutil -extract CFBundleIconFile raw "$bundle/Contents/Info.plist")" in
  AppIcon|AppIcon.icns) ;;
  *) printf 'CFBundleIconFile does not point at AppIcon\n' >&2; exit 1 ;;
esac
iconset_tmp="$(mktemp -d "${TMPDIR:-/tmp}/orbit-ci-iconset.XXXXXX")"
trap 'rm -rf "$iconset_tmp"' EXIT
iconutil -c iconset "$bundle/Contents/Resources/AppIcon.icns" -o "$iconset_tmp/verify.iconset"
for rep in icon_16x16@2x.png icon_128x128.png icon_256x256.png \
           icon_256x256@2x.png icon_512x512.png icon_512x512@2x.png; do
  test -f "$iconset_tmp/verify.iconset/$rep"
done
codesign --verify --deep --strict "$bundle"

printf '\nAll local CI checks passed (10/10).\n'
