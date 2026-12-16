#!/usr/bin/env bash
# package-mac.sh <version>: build the party app for Apple Silicon Macs and
# pack it for download.
#
#   scripts/package-mac.sh v0.1.0
#
# Writes into dist/ at the top of the repository:
#   You be the ball.app                          ad hoc signed (no Developer ID),
#                                                with the licences of everything
#                                                compiled in under
#                                                Contents/Resources/licenses
#   you-be-the-ball-<version>-macos-arm64.zip    the app, zipped with ditto
#   you-be-the-ball-<version>-macos-arm64.zip.sha256  for `shasum -a 256 -c`
#
# <version> is what players must share to play together (main.Version):
# vX.Y.Z, or X.Y.Z with an optional -suffix for test builds (0.0.0-pr).
# Runs on macOS only: it needs codesign, ditto and the macOS toolchain.
set -euo pipefail

die() {
	echo "package-mac: $*" >&2
	exit 1
}

[ $# -eq 1 ] || die "usage: $0 <version>   (for example v0.1.0)"
version=$1
# A plain release needs the v (v0.1.0), so its version string matches the
# tag other players' builds carry; a suffixed test build may omit it.
[[ $version =~ ^v([0-9]+\.[0-9]+\.[0-9]+)$ || $version =~ ^v?([0-9]+\.[0-9]+\.[0-9]+)(-[0-9A-Za-z.-]+)$ ]] ||
	die "version $version is not vX.Y.Z or X.Y.Z-suffix"
short=${BASH_REMATCH[1]}

[ "$(uname -s)" = Darwin ] || die "this builds a macOS app; run it on macOS"
for tool in go codesign ditto plutil shasum; do
	command -v "$tool" >/dev/null || die "$tool not found"
done

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
dist=$root/dist
name="You be the ball"
app=$dist/$name.app
exe=you-be-the-ball
zip=$dist/you-be-the-ball-$version-macos-arm64.zip

# The licence texts that go into the app (Contents/Resources/licenses):
# checked before the build so a missing one fails fast.
own_licenses=(LICENSE NOTICE.md LICENSES/PolyForm-Noncommercial-1.0.0.md shell/ui/fonts/OFL.txt shell/ui/fonts/LICENSES)
for f in "${own_licenses[@]}"; do
	[ -e "$root/$f" ] || die "$f is missing at the top of the repository; the app must carry it (Contents/Resources/licenses)"
done
goroot=$(go env GOROOT)
[ -f "$goroot/LICENSE" ] || die "Go's licence $goroot/LICENSE is missing"

rm -rf "$app" "$zip" "$zip.sha256"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"

echo "package-mac: building ./cmd/party $version for darwin/arm64"
# The cgo parts (runtime/cgo, prometheus) are compiled for macOS 12, the
# Info.plist minimum; by default clang targets the macOS doing the build.
# The flag is in CGO_CFLAGS, not only MACOSX_DEPLOYMENT_TARGET, because the
# Go build cache keys on CGO_CFLAGS and would reuse objects built otherwise.
min=12.0
(cd "$root" && env GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=$min \
	CGO_CFLAGS="-O2 -g -mmacosx-version-min=$min" CGO_LDFLAGS="-O2 -g -mmacosx-version-min=$min" \
	go build -trimpath -ldflags "-s -w -X main.Version=$version" \
	-o "$app/Contents/MacOS/$exe" ./cmd/party)

sed -e "s/__SHORT_VERSION__/$short/g" -e "s/__VERSION__/$version/g" \
	"$root/packaging/macos/Info.plist" >"$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist" >/dev/null
cp "$root/packaging/macos/AppIcon.icns" "$app/Contents/Resources/AppIcon.icns"
printf 'APPL????' >"$app/Contents/PkgInfo"

# The licences of what is compiled into the app, before signing: the
# signature seals Contents/Resources.
lic=$app/Contents/Resources/licenses
echo "package-mac: collecting licences into Contents/Resources/licenses"
mkdir -p "$lic/LICENSES" "$lic/fonts" "$lic/go" "$lic/third-party"
cp "$root/LICENSE" "$root/NOTICE.md" "$lic/"
cp "$root/LICENSES/PolyForm-Noncommercial-1.0.0.md" "$lic/LICENSES/"
cp "$root/shell/ui/fonts/OFL.txt" "$lic/fonts/"
cp -R "$root/shell/ui/fonts/LICENSES" "$lic/fonts/"
cp "$goroot/LICENSE" "$lic/go/LICENSE"
[ ! -f "$goroot/PATENTS" ] || cp "$goroot/PATENTS" "$lic/go/PATENTS"

# Every module the executable was linked from, as recorded in it: each dep
# line, or the => line under it when the module was replaced. A replacement
# by a local directory has no version and is read from that directory.
bin=$app/Contents/MacOS/$exe
goversion=$(go version "$bin" | awk '{print $2}')
mods=() # module@version as compiled in
dirs=() # where its files are, for local replacements
while IFS=$'\t' read -r kind path modver _; do
	case $kind in
	dep)
		mods+=("$path@$modver")
		dirs+=("")
		;;
	'=>')
		[ ${#mods[@]} -gt 0 ] || die "unexpected => line in go version -m $bin"
		last=$((${#mods[@]} - 1))
		if [ -z "$modver" ] || [ "$modver" = "(devel)" ]; then
			case $path in
			/*) dirs[$last]=$path ;;
			*) dirs[$last]=$root/$path ;;
			esac
			mods[$last]="${mods[$last]%@*}@local"
		else
			mods[$last]="$path@$modver"
		fi
		;;
	esac
done < <(go version -m "$bin" | sed 's/^[[:space:]]*//')
[ ${#mods[@]} -gt 0 ] || die "go version -m $bin lists no modules"

# The module cache holds every module the build used; GOPROXY=off makes
# sure the licences come from those very copies and nothing is downloaded.
# (macOS's /bin/bash is 3.2: no associative arrays, and an empty array is
# "unbound" under set -u, hence the counts and the file.)
moddirs=$dist/.module-dirs
moddests=$dist/.module-dests
pkgdirs=$dist/.package-dirs
trap 'rm -f "$moddirs" "$moddests" "$pkgdirs"' EXIT
rm -f "$moddirs" "$moddests" "$pkgdirs"
touch "$moddests"
# Modules whose licence texts (of fonts they embed) are only in README.md.
readme_licences=(github.com/hajimehoshi/bitmapfont/v3)
# Reviewed modules under a licence with terms beyond keeping the notice:
# module path|licence|source repository.
copyleft=("github.com/libp2p/go-yamux/v5|Mozilla Public License 2.0|https://github.com/libp2p/go-yamux")
queries=()
for i in "${!mods[@]}"; do
	[ -n "${dirs[$i]}" ] || queries+=("${mods[$i]}")
done
if [ ${#queries[@]} -gt 0 ]; then
	(cd "$root" && GOPROXY=off GOFLAGS= go list -e -m -f '{{.Path}}@{{.Version}} {{.Dir}}' "${queries[@]}") >"$moddirs" ||
		die "go list -m could not look up the compiled-in modules"
fi
touch "$moddirs"

missing=()
for i in "${!mods[@]}"; do
	mod=${mods[$i]}
	dir=${dirs[$i]}
	[ -n "$dir" ] || dir=$(awk -v m="$mod" '$1 == m { sub(/^[^ ]+ /, ""); print; exit }' "$moddirs")
	[ -n "$dir" ] && [ -d "$dir" ] || die "module $mod is compiled in but its files are not in the module cache (go list -m $mod)"
	dest=$lic/third-party/$mod
	mkdir -p "$dest"
	found=0
	while IFS= read -r -d '' f; do
		cp "$f" "$dest/"
		case $(basename "$f" | tr '[:lower:]' '[:upper:]') in
		LICENSE* | LICENCE* | COPYING*) found=1 ;;
		esac
	done < <(find "$dir" -maxdepth 1 -type f \( -iname 'LICENSE*' -o -iname 'LICENCE*' -o -iname 'COPYING*' \
		-o -iname 'NOTICE*' -o -iname 'PATENTS*' -o -iname 'AUTHORS*' \) ! -iname '*.go' -print0)
	[ $found -eq 1 ] || missing+=("$mod ($dir)")
	# Modules whose bundled fonts' licences are only in README.md.
	for m in "${readme_licences[@]}"; do
		[ "${mod%@*}" != "$m" ] || cp "$dir/README.md" "$dest/README.md"
	done
	printf '%s\t%s\n' "$(cd "$dir" && pwd -P)" "$dest" >>"$moddests"
done
rm -f "$moddirs"
[ ${#missing[@]} -eq 0 ] || die "no LICENSE, LICENCE or COPYING file in compiled-in module(s): ${missing[*]}; see docs/releasing.md"

# Some packages carry a licence of their own in their folder, below the
# module's top (go-text/typesetting/harfbuzz, parts of go-libp2p). For every
# package linked into ./cmd/party, built as above, copy the LICENSE, LICENCE,
# COPYING and NOTICE files of its folder and of every folder above it up to
# the module's top, to third-party/<module>@<version>/<subfolder>/.
(cd "$root" && env GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 GOPROXY=off GOFLAGS= \
	go list -deps -f '{{if .Module}}{{if not .Module.Main}}{{with .Module.Replace}}{{.Dir}}{{else}}{{.Module.Dir}}{{end}}	{{.Dir}}{{end}}{{end}}' ./cmd/party) >"$pkgdirs" ||
	die "go list -deps could not list the linked packages"
while IFS=$'\t' read -r mdir pdir; do
	mdir=$(cd "$mdir" && pwd -P)
	pdir=$(cd "$pdir" && pwd -P)
	dest=$(awk -F'\t' -v d="$mdir" '$1 == d { print $2; exit }' "$moddests")
	[ -n "$dest" ] || die "package $pdir is linked but its module ($mdir) is not in go version -m $bin"
	p=$pdir
	while [ "$p" != "$mdir" ]; do
		case $p in
		"$mdir"/*) ;;
		*) die "package $pdir is not inside its module $mdir" ;;
		esac
		sub=${p#"$mdir"/}
		while IFS= read -r -d '' f; do
			mkdir -p "$dest/$sub"
			cp "$f" "$dest/$sub/"
		done < <(find "$p" -maxdepth 1 -type f \( -iname 'LICENSE*' -o -iname 'LICENCE*' -o -iname 'COPYING*' \
			-o -iname 'NOTICE*' \) ! -iname '*.go' -print0)
		p=$(dirname "$p")
	done
done <"$pkgdirs"
rm -f "$pkgdirs" "$moddests"

# Licences that ask for more than keeping the notice (source availability)
# must be reviewed: each such module is listed in copyleft below, with
# where its source is, and that line goes into README.txt. NOTICE.md must
# name it with its version. Any other one stops the build.
copyleft_notes=""
while IFS= read -r -d '' f; do
	rel=${f#"$lic/third-party/"}
	mod=$(printf '%s\n' "$rel" | awk -F/ '{ for (i = 1; i <= NF; i++) if ($i ~ /@/) { for (j = 1; j <= i; j++) printf "%s%s", $j, (j < i ? "/" : "\n"); exit } }')
	ok=0
	for entry in "${copyleft[@]}"; do
		IFS='|' read -r cpath clicence curl <<<"$entry"
		[ "${mod%@*}" = "$cpath" ] || continue
		ok=1
		cver=${mod##*@}
		grep -qF "$cpath $cver" "$root/NOTICE.md" ||
			die "NOTICE.md must name $cpath $cver ($clicence) and where its source is"
		case $copyleft_notes in
		*"$cpath $cver "*) ;;
		*) copyleft_notes="$copyleft_notes$cpath $cver is under the $clicence; its source code is at
$curl/tree/$cver and in the Go module proxy (proxy.golang.org).
" ;;
		esac
	done
	[ $ok -eq 1 ] || die "$rel names a licence that asks for more than the notice (MPL, GPL, LGPL, AGPL, EPL, CDDL); review it and add the module to copyleft in this script"
done < <(grep -rl --null -E 'Mozilla Public License|GNU (Lesser |Affero )?General Public License|Eclipse Public License|COMMON DEVELOPMENT AND DISTRIBUTION LICENSE' "$lic/third-party" || true)

cat >"$lic/README.txt" <<EOF
You be the ball $version: licences of what is in this app

LICENSE              The MIT License, for the project's own code.
NOTICE.md            What is not under the MIT License: the files ported from
                     pokesurvivor (music, sound effects and two files of
                     dodgeball's court art), with their Required Notice.
LICENSES/PolyForm-Noncommercial-1.0.0.md
                     The PolyForm Noncommercial License 1.0.0, under which
                     those files are. Because the app is built with them,
                     the app may be used and shared only as that licence
                     allows: for noncommercial purposes, as it defines them.
fonts/               The fonts' SIL Open Font License 1.1 (OFL.txt) and the
                     licences of the fonts they are built from (LICENSES/).
go/                  Go's LICENSE and PATENTS: the Go runtime and standard
                     library ($goversion) are compiled into the app.
third-party/         One folder per Go module compiled into the app
                     (${#mods[@]} modules), named <module path>@<version>,
                     holding the LICENSE, LICENCE, COPYING, NOTICE, PATENTS
                     and AUTHORS files at the top of the module, and in
                     subfolders the licence and notice files of the
                     module's linked packages that have their own (for
                     example github.com/go-text/typesetting/harfbuzz).
                     For github.com/hajimehoshi/bitmapfont/v3 it also holds
                     README.md, which has the licences of its fonts.

${copyleft_notes:+$copyleft_notes
}The source code: https://github.com/kaobei-alabo/you-be-the-ball
EOF
# Copies out of the read-only module cache are read-only too; make them
# writable so the app can be moved and deleted normally.
chmod -R u+w "$lic"

# Ad hoc: macOS on Apple Silicon runs only signed code. Without a Developer
# ID, Gatekeeper still asks the downloader to allow the app once.
xattr -cr "$app" 2>/dev/null || true # codesign --strict rejects Finder info
codesign --force --sign - --identifier io.github.kaobei-alabo.you-be-the-ball "$app"
codesign --verify --deep --strict "$app"

# ditto keeps the executable bit and the bundle's layout; --keepParent puts
# "You be the ball.app" at the top of the zip. --norsrc --noextattr --noqtn
# leave out the build machine's extended attributes (com.apple.provenance),
# which would otherwise land in the zip as ._ files.
(cd "$dist" && ditto -c -k --norsrc --noextattr --noqtn --keepParent "$name.app" "$(basename "$zip")")
(cd "$dist" && shasum -a 256 "$(basename "$zip")" >"$(basename "$zip").sha256")

echo "package-mac: wrote"
echo "  $app"
echo "  $zip ($(stat -f %z "$zip") bytes)"
echo "  $zip.sha256"
