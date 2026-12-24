#!/bin/sh
# Builds the universal macOS archive that install.sh downloads.
#   scripts/build-macos.sh <version> <output directory>
set -eu
version=$1
mkdir -p "$2"
out=$(cd "$2" && pwd)
export CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0
flags="-mmacosx-version-min=13.0 -Wno-deprecated-declarations"
for arch in arm64 amd64; do
	clang_arch=$arch
	[ "$arch" = amd64 ] && clang_arch=x86_64
	GOARCH=$arch CC="clang -arch $clang_arch" CGO_CFLAGS="$flags" CGO_LDFLAGS="-mmacosx-version-min=13.0" \
		go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$out/rtlwrap-$arch" ./cmd/rtlwrap
done
lipo -create -output "$out/rtlwrap" "$out/rtlwrap-arm64" "$out/rtlwrap-amd64"
codesign --force --sign - "$out/rtlwrap"
rm "$out/rtlwrap-arm64" "$out/rtlwrap-amd64"
cp LICENSE "$out/LICENSE"
cp fonts/LICENSE-*.* "$out/"
cd "$out"
tar --uid 0 --gid 0 --uname root --gname wheel -czf rtlwrap-macos.tar.gz rtlwrap LICENSE LICENSE-*.*
shasum -a 256 rtlwrap-macos.tar.gz >rtlwrap-macos.tar.gz.sha256
