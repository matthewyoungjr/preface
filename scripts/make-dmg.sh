#!/bin/sh
# Builds the app, and puts it in a disk image with a checksum next to it.
# With NOTARY_KEY_FILE, NOTARY_KEY_ID and NOTARY_ISSUER, Apple also notarises the image. This needs SIGN_IDENTITY.
set -eu
cd "$(dirname "$0")/.."

./scripts/build-app.sh

version=$(plutil -extract CFBundleShortVersionString raw build/darwin/Info.plist)
name="Preface-$version-macOS.dmg"
content=$(mktemp -d)
trap 'rm -rf "$content"' EXIT
chmod 755 "$content"

cp -R bin/Preface.app "$content"
ln -s /Applications "$content/Applications"
cp LICENSE "$content/Licence.txt"
cp THIRD_PARTY_NOTICES "$content/Third-party notices.txt"
hdiutil create -quiet -ov -volname Preface -srcfolder "$content" -fs HFS+ -format UDZO "bin/$name"

if [ -n "${SIGN_IDENTITY:-}" ]; then
  codesign --timestamp --sign "$SIGN_IDENTITY" "bin/$name"
fi
if [ -n "${NOTARY_KEY_ID:-}" ]; then
  xcrun notarytool submit "bin/$name" --key "$NOTARY_KEY_FILE" --key-id "$NOTARY_KEY_ID" --issuer "$NOTARY_ISSUER" --wait
  xcrun stapler staple "bin/$name"
fi

(cd bin && shasum -a 256 "$name" > "$name.sha256")
echo "Made bin/$name"
