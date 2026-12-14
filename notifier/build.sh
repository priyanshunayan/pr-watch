#!/bin/sh
set -eu
cd "$(dirname "$0")"
app="$1/PR Watch.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp Info.plist "$app/Contents/"
cp owl.icns "$app/Contents/Resources/"
swiftc -O -target "$2-apple-macosx12.0" main.swift -o "$app/Contents/MacOS/PRWatch"
codesign --force --sign - "$app"
