#!/bin/sh
# Builds release archives of ratna for every supported system into dist/.
#
#   scripts/release.sh 0.1.0
#
# Each archive holds the ratna program, README.md, LICENSE and CHANGELOG.md.
# dist/checksums.txt lists the SHA-256 of every archive.
set -eu

ver="${1:?usage: scripts/release.sh VERSION   (for example 0.1.0)}"
ver="${ver#v}"
cd "$(dirname "$0")/.."

/bin/rm -rf dist
mkdir -p dist

for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
	os="${target%/*}"
	arch="${target#*/}"
	name="ratna-v${ver}-${os}-${arch}"
	exe=ratna
	[ "$os" = windows ] && exe=ratna.exe

	mkdir -p "dist/$name"
	CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
		-ldflags "-s -w -X ratna/internal/version.Version=${ver}" \
		-o "dist/$name/$exe" ./cmd/ratna
	/bin/cp -f README.md LICENSE CHANGELOG.md "dist/$name/"

	if [ "$os" = windows ]; then
		(cd dist && zip -qr "$name.zip" "$name")
	else
		tar -C dist -czf "dist/$name.tar.gz" "$name"
	fi
	/bin/rm -rf "dist/$name"
	echo "built $name"
done

(cd dist && shasum -a 256 ratna-* > checksums.txt)
echo "done: dist/"
