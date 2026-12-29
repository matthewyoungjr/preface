#!/bin/sh
# Builds bin/Preface.app for Apple Silicon and Intel. The version and the oldest macOS come from Info.plist.
# The signature is ad hoc, unless SIGN_IDENTITY names a Developer ID certificate.
set -eu
cd "$(dirname "$0")/.."

plist=build/darwin/Info.plist
app=bin/Preface.app
version=$(plutil -extract CFBundleShortVersionString raw "$plist")
MACOSX_DEPLOYMENT_TARGET=$(plutil -extract LSMinimumSystemVersion raw "$plist")
export MACOSX_DEPLOYMENT_TARGET CGO_ENABLED=1
export CGO_CFLAGS="-mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET" CGO_LDFLAGS="-mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"

[ -d frontend/node_modules ] || (cd frontend && npm ci)
(cd frontend && npm run build)

mkdir -p bin
for arch in arm64 amd64; do
  GOARCH=$arch go build -tags production -trimpath -ldflags="-w -s" -o "bin/Preface-$arch" .
done

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
lipo -create bin/Preface-arm64 bin/Preface-amd64 -output "$app/Contents/MacOS/Preface"
rm bin/Preface-arm64 bin/Preface-amd64
cp build/darwin/icons.icns build/darwin/Credits.rtf LICENSE THIRD_PARTY_NOTICES "$app/Contents/Resources"
cp "$plist" "$app/Contents/Info.plist"
plutil -insert CFBundleVersion -string "$version" "$app/Contents/Info.plist"

identity=${SIGN_IDENTITY:--}
timestamp=--timestamp
[ "$identity" != - ] || timestamp=--timestamp=none
codesign --force --options runtime --entitlements build/darwin/entitlements.plist "$timestamp" --sign "$identity" "$app"
codesign --verify --strict "$app"
echo "Built $app $version"
