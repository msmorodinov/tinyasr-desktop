#!/bin/bash
# Build a native production bundle from source, without a global MyGo CLI.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ "$(uname -sm)" == "Darwin arm64" ]] || { echo "Apple Silicon macOS required" >&2; exit 1; }
export GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0
export GOTOOLCHAIN=local
name=$(plutil -extract name raw mygo.json)
version=$(plutil -extract version raw mygo.json)
id=$(plutil -extract identifier raw mygo.json)
[[ "$id" == com.msmorodinov.tinyasr && "$name" == "TinyASR Desktop" ]]
out=build/darwin-arm64
mkdir -p "$out"
stage=$(mktemp -d "$out/stage.XXXXXX")
app="$stage/$name.app"
res="$app/Contents/Resources"
mac="$app/Contents/MacOS"
mkdir -p "$res/models" "$mac"
go version
rustc -V
go mod download
go mod verify
export GOPROXY=off
./engine/build.sh
cargo test --offline --release --features c-api --manifest-path engine/.build/tinyasr/Cargo.toml
go list -deps . > "$out/deps.txt"
if grep -Ex 'net/http|github.com/egoist/mygo/internal/updatehttp|github.com/egoist/mygo/plugins/updater' "$out/deps.txt"; then
  echo 'Unexpected HTTP or updater dependency' >&2
  exit 1
fi
go vet ./...
go test -count=1 -race ./...
clang -fobjc-arc -framework AppKit -framework ApplicationServices scripts/paste-test.m -o "$stage/paste-test"
"$stage/paste-test"

flags="-s -w -X github.com/egoist/mygo.production=1 -X 'github.com/egoist/mygo.packageName=$name' -X github.com/egoist/mygo.packageVersion=$version -X github.com/egoist/mygo.packageIdentifier=$id"
go build -trimpath -buildvcs=false -ldflags "$flags" -o "$mac/$name" .
cp LICENSE THIRD_PARTY_LICENSES "$res/"
cp resources/darwin-arm64/models/{en-ru-uk.tzf,silero_vad.onnx} "$res/models/"
cp resources/darwin-arm64/tasr-bin "$res/"
plist="$app/Contents/Info.plist"
plutil -extract macos.infoPlist xml1 -o "$plist" mygo.json
plutil -insert CFBundleExecutable -string "$name" "$plist"
plutil -insert CFBundleName -string "$name" "$plist"
plutil -insert CFBundleDisplayName -string "$name" "$plist"
plutil -insert CFBundleIdentifier -string "$id" "$plist"
plutil -insert CFBundleShortVersionString -string "$version" "$plist"
plutil -insert CFBundleVersion -string "$version" "$plist"
plutil -insert CFBundlePackageType -string APPL "$plist"
plutil -insert CFBundleIconFile -string AppIcon.icns "$plist"
plutil -insert LSMinimumSystemVersion -string "$MACOSX_DEPLOYMENT_TARGET" "$plist"
plutil -insert NSHighResolutionCapable -bool true "$plist"
plutil -lint "$plist"
icons="$stage/AppIcon.iconset"
mkdir "$icons"
for n in 16 32 128 256 512; do
  sips -z "$n" "$n" icon.png --out "$icons/icon_${n}x${n}.png" >/dev/null
  sips -z "$((2*n))" "$((2*n))" icon.png --out "$icons/icon_${n}x${n}@2x.png" >/dev/null
done
iconutil -c icns "$icons" -o "$res/AppIcon.icns"
codesign --force --sign - --timestamp=none "$res/tasr-bin"
codesign --force --sign - --timestamp=none --entitlements entitlements.plist "$app"
codesign --verify --strict --verbose=2 "$res/tasr-bin"
codesign --verify --deep --strict --verbose=2 "$app"
"$mac/$name" transcribe testdata/jfk.wav --lang en | grep -iq 'ask not what your country can do for you'
zip=TinyASR-Desktop-macOS-arm64.zip
ditto -c -k --keepParent --norsrc "$app" "$stage/$zip"
ditto -x -k "$stage/$zip" "$stage/check"
codesign --verify --deep --strict "$stage/check/$name.app"
codesign --verify --strict "$stage/check/$name.app/Contents/Resources/tasr-bin"
# Only replace artifacts produced here, never a running /Applications bundle.
if [[ -e "$out/$name.app" ]]; then mv "$out/$name.app" "$stage/previous.app"; fi
mv "$app" "$out/"
mv "$stage/$zip" "$out/"
rm -rf -- "$stage"
(cd "$out" && shasum -a 256 "$zip" | tee "$zip.sha256")
echo "OK: $out/$name.app"
