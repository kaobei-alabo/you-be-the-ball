# Releasing

## Cut a release

```
git tag v0.1.0 && git push origin v0.1.0
```

[`.github/workflows/release.yml`](../.github/workflows/release.yml) then:

1. checks the tag is `vX.Y.Z` (anything else fails before a build);
2. runs `scripts/package-mac.sh <tag>` on `macos-15-intel`, which cross-compiles for Apple Silicon (GitHub's arm64 macOS runners had no capacity when this was set up), and uploads the zip and its `.sha256` as a workflow artifact;
3. creates the GitHub release for the tag with both files attached; the body is [`packaging/release-notes.md`](../packaging/release-notes.md) (`<version>` replaced by the tag) followed by GitHub's generated notes.

Re-running the workflow for a tag that already has a release replaces the two files and leaves the release notes alone. Runs for the same tag wait for each other.

The tag is the app's version (`main.Version`): only players on the same one play together (a room from another version shows 版本不同 and cannot be joined). Edit the release notes before tagging. A pull request that touches `scripts/package-mac.sh`, `packaging/` or the workflow builds the package (as `0.0.0-pr`) without publishing.

## Build locally

```
scripts/package-mac.sh v0.1.0
```

macOS only. Writes `dist/You be the ball.app`, `dist/you-be-the-ball-v0.1.0-macos-arm64.zip` and its `.sha256`. The bundle is built from [`packaging/macos/Info.plist`](../packaging/macos/Info.plist) and `AppIcon.icns`; redraw the icon with `scripts/make-icon.sh` (generator: `packaging/macos/icon/main.go`). Test a build as a downloader would: copy the zip, run `xattr -w com.apple.quarantine "0083;$(printf %x $(date +%s));Safari;" copy.zip`, unzip it with `ditto -x -k`, and open the app from Finder. A quarantined copy started from Terminal hangs before it starts, with no message.

## Licences in the app

Before signing, the script fills `Contents/Resources/licenses` with `LICENSE`, `NOTICE.md`, `LICENSES/PolyForm-Noncommercial-1.0.0.md`, the font licences from `shell/ui/fonts`, Go's `LICENSE` and `PATENTS`, and, under `third-party/<module>@<version>/`, the licences of every module that `go version -m` lists in the built executable (taken from the module cache, nothing downloaded):

- the LICENSE, LICENCE, COPYING, NOTICE, PATENTS and AUTHORS files at the top of the module;
- for every package of the module that is linked into `./cmd/party` (`go list -deps`, built for darwin/arm64), the LICENSE, LICENCE, COPYING and NOTICE files in its folder and in the folders above it, up to the module's top, under the same subfolder (for example `github.com/go-text/typesetting@v0.3.5/harfbuzz/LICENSE`, and two in go-libp2p's `p2p/`);
- `README.md` for the modules in the script's `readme_licences` list, whose embedded fonts' licences are only there (now `github.com/hajimehoshi/bitmapfont/v3`). When you add or upgrade a module that embeds fonts or other data, read its README and add it to the list if that is where the licences are.

It fails if one of the project's files is missing, or names any compiled-in module without a LICENSE, LICENCE or COPYING file. In that case look at the module's repository and its pkg.go.dev page: if its licence is kept elsewhere (another file name), extend the `find` in the script to pick it up; if it has none, drop or replace the dependency. Do not ship a module whose licence you cannot find.

It also fails when a bundled licence file names the Mozilla Public License, a GNU General Public License (also Lesser and Affero), the Eclipse Public License or the CDDL, unless the module is in the script's `copyleft` list. These licences ask for more than keeping the notice, for example saying where the source code is. Each entry gives the module path, the licence and its source repository; the script writes "<module> <version> is under <licence>; its source code is at <repository>/tree/<version> ..." into the app's `README.txt`, and stops if `NOTICE.md` does not name the module with that version. Now the list holds `github.com/libp2p/go-yamux/v5` (MPL 2.0). After a dependency upgrade changes its version, update the line in `NOTICE.md`.

## Signing

The app is signed ad hoc (`codesign --sign -`), not with a Developer ID, so Gatekeeper blocks the first launch and players allow it in System Settings (see the release notes). To ship a signed app instead:

- join the Apple Developer Program and create a **Developer ID Application** certificate;
- in the workflow, import it into a temporary keychain from repository secrets, and sign with `codesign --force --options runtime --timestamp --sign "Developer ID Application: …"` (the hardened runtime is required for notarization);
- zip, submit with `xcrun notarytool submit --wait` (an App Store Connect API key as secrets), then `xcrun stapler staple` the app and zip it again.

A Developer ID also gives the app a stable identity for macOS's local network permission, which ad hoc signatures track unreliably ([TN3179](https://developer.apple.com/documentation/technotes/tn3179-understanding-local-network-privacy)).
