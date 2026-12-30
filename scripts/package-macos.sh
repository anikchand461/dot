#!/bin/sh
# Builds two macOS apps, one per processor:
#   build/macos-apple-silicon/dot.app   (M1, M2, M3, M4 … Macs)
#   build/macos-intel/dot.app           (Intel Macs)
# plus a drag-to-Applications disk image for each: build/dot-macos-*.dmg
# Each contains only its own machine code, so it is about half the size
# of a universal app. Build just one with: ./scripts/package-macos.sh arm64
set -eu
cd "$(dirname "$0")/.."
VERSION=${VERSION:-0.32.5}
targets=${1:-"arm64 amd64"}

# Bundle non-system dynamic libraries (e.g. Homebrew libopusfile, libopus,
# libogg) into dot.app/Contents/Frameworks so the app runs on Macs without
# Homebrew installed.
bundle_dylibs() {
	bin="$1"
	fw_dir="$2"
	mkdir -p "$fw_dir"

	queue=$(mktemp)
	seen=$(mktemp)
	otool -L "$bin" | tail -n +2 | awk '{print $1}' > "$queue"

	while [ -s "$queue" ]; do
		next_queue=$(mktemp)
		while IFS= read -r dep; do
			case "$dep" in
			""|/System/*|/usr/lib/*|@*) continue ;;
			esac
			if grep -Fxq "$dep" "$seen" 2>/dev/null; then
				continue
			fi
			printf '%s\n' "$dep" >> "$seen"
			base=$(basename "$dep")
			dest="$fw_dir/$base"
			if [ ! -f "$dest" ]; then
				cp -L "$dep" "$dest"
				chmod 755 "$dest"
				install_name_tool -id "@executable_path/../Frameworks/$base" "$dest"
				otool -L "$dest" | tail -n +2 | awk '{print $1}' >> "$next_queue"
			fi
		done < "$queue"
		mv "$next_queue" "$queue"
	done

	for target in "$bin" "$fw_dir"/*.dylib; do
		[ -f "$target" ] || continue
		otool -L "$target" | tail -n +2 | awk '{print $1}' | while IFS= read -r dep; do
			case "$dep" in
			""|/System/*|/usr/lib/*|@*) continue ;;
			esac
			base=$(basename "$dep")
			if [ -f "$fw_dir/$base" ]; then
				install_name_tool -change "$dep" "@executable_path/../Frameworks/$base" "$target"
			fi
		done
	done

	rm -f "$queue" "$seen"

	for lib in "$fw_dir"/*.dylib; do
		[ -f "$lib" ] || continue
		codesign --force --sign - "$lib"
	done
}

for arch in $targets; do
	case $arch in
	arm64) dir=build/macos-apple-silicon; name=macos-apple-silicon; min=12.0 ;; # Go 1.25+ needs macOS 12
	amd64) dir=build/macos-intel; name=macos-intel; min=12.0 ;;
	*) echo "unknown arch $arch (use arm64 or amd64)"; exit 1 ;;
	esac
	APP=$dir/dot.app
	rm -rf "$APP"
	mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
	CGO_ENABLED=1 GOARCH=$arch MACOSX_DEPLOYMENT_TARGET=$min \
		CGO_CFLAGS="-mmacosx-version-min=$min" CGO_LDFLAGS="-mmacosx-version-min=$min" \
		go build -trimpath -ldflags="-s -w -X dot/internal/update.Version=${VERSION}" -o "$APP/Contents/MacOS/dot" ./cmd/dot
	cp assets/AppIcon.icns "$APP/Contents/Resources/AppIcon.icns"
	cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>dot!</string>
	<key>CFBundleDisplayName</key><string>dot!</string>
	<key>CFBundleIdentifier</key><string>local.dot.app</string>
	<key>CFBundleExecutable</key><string>dot</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleVersion</key><string>${VERSION}</string>
	<key>CFBundleShortVersionString</key><string>${VERSION}</string>
	<key>LSMinimumSystemVersion</key><string>${min}</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>NSDownloadsFolderUsageDescription</key><string>After an update, dot! moves its old installer from Downloads to the Trash.</string>
	<key>NSMicrophoneUsageDescription</key><string>dot! uses your microphone to send your voice in live rooms.</string>
	<key>CFBundleIconFile</key><string>AppIcon</string>
	<key>CFBundleURLTypes</key>
	<array>
		<dict>
			<key>CFBundleURLName</key><string>local.dot.app</string>
			<key>CFBundleURLSchemes</key>
			<array>
				<string>dot</string>
			</array>
		</dict>
	</array>
</dict>
</plist>
PLIST
	bundle_dylibs "$APP/Contents/MacOS/dot" "$APP/Contents/Frameworks"

	# Ad-hoc signature so Gatekeeper on this Mac runs it; use a Developer ID
	# identity + notarisation to distribute to other Macs.
	codesign --force --deep --sign - "$APP"
	echo "Built $APP ($(du -sh "$APP" | cut -f1), $arch)"

	# Disk image for downloading: open it and drag dot! to Applications.
	DMG="build/dot-$name.dmg"
	STAGE=$(mktemp -d)
	cp -R "$APP" "$STAGE/"
	ln -s /Applications "$STAGE/Applications"
	rm -f "$DMG"
	hdiutil create -quiet -volname "dot!" -srcfolder "$STAGE" -fs HFS+ -format UDZO -ov "$DMG"
	rm -rf "$STAGE"
	echo "Built $DMG ($(du -h "$DMG" | cut -f1))"
done
