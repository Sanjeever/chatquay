#!/bin/bash
set -euo pipefail

cd "$(dirname "$0")/.."
arch="$(uname -m)"
version="$(cargo pkgid --locked)"
version="${version##*#}"
stage="$PWD/dist/ChatQuay-$arch"
app="$stage/ChatQuay.app"
resources="$app/Contents/Resources"

export MACOSX_DEPLOYMENT_TARGET=13.0
cargo build --release --locked --bin chatquay --target-dir target
mkdir -p "$app/Contents/MacOS" "$resources/licenses"
install -m 755 target/release/chatquay "$app/Contents/MacOS/ChatQuay"
cp assets/chatquay.icns "$resources/ChatQuay.icns"
cp LICENSE THIRD-PARTY-NOTICES.md "$resources/"
cp licenses/{Geist-OFL,Geist-LICENSE,SourceSerif4-OFL,KaTeX-OFL,Lucide}.txt "$resources/licenses/"
cargo about generate --locked --fail --output-file "$resources/dependency-licenses.html" .github/license-notices.hbs

cp assets/Info.plist "$app/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $version" -c "Set :CFBundleVersion $version" "$app/Contents/Info.plist"
codesign --force --sign - "$app"
codesign --verify --strict "$app"
"$app/Contents/MacOS/ChatQuay" --smoke-test
ditto -c -k --sequesterRsrc --keepParent "$app" "$PWD/dist/ChatQuay-mac-$arch.zip"
