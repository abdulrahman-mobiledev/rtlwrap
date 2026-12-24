#!/bin/sh
# Installs or updates rtlwrap, its font, and the Warp and shell settings.
#   curl -fsSL https://raw.githubusercontent.com/abdulrahman-mobiledev/rtlwrap/main/install.sh | sh
# Undo everything with: ~/.local/bin/rtlwrap --uninstall
set -eu

main() {
	repo=https://github.com/abdulrahman-mobiledev/rtlwrap
	if [ "$(uname -s)" != Darwin ]; then
		echo "This installer is for macOS. On Linux, build from source: $repo#build-from-source" >&2
		exit 1
	fi
	bin=$HOME/.local/bin
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT

	echo "Downloading rtlwrap..."
	for file in rtlwrap-macos.tar.gz rtlwrap-macos.tar.gz.sha256; do
		curl -fsSL -o "$tmp/$file" "$repo/releases/latest/download/$file"
	done
	(cd "$tmp" && shasum -a 256 -c rtlwrap-macos.tar.gz.sha256 >/dev/null) || {
		echo "The download is damaged. Nothing was changed; please try again." >&2
		exit 1
	}
	tar -xzf "$tmp/rtlwrap-macos.tar.gz" -C "$tmp"

	mkdir -p "$bin"
	cp "$tmp/rtlwrap" "$bin/.rtlwrap.new"
	mv "$bin/.rtlwrap.new" "$bin/rtlwrap" # running programs keep the old one
	"$bin/rtlwrap" --setup "$@"
}

main "$@"
