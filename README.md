# rapuncell

`rapuncell` helps with macOS apps that refuse to open after download, copy, migration, or manual repair.

It scans `.app` bundles, explains what macOS is unhappy about, and can apply a conservative fix without blindly rewriting signatures or wiping metadata.

![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go)
![macOS](https://img.shields.io/badge/macOS-13%2B-black?logo=apple)
![License](https://img.shields.io/badge/license-MIT-green)

## Why

macOS can block an app for several different reasons: quarantine attributes, Gatekeeper rejection, broken or missing code signatures, malformed bundle structure, or App Translocation. The system dialogs often collapse all of that into vague messages like "damaged" or "cannot be opened".

`rapuncell` gives you a single terminal UI for checking what is actually wrong and fixing only the parts you explicitly approve.

## What It Does

- Finds `.app` bundles in `/Applications`, `~/Applications`, or a custom directory.
- Shows quarantine, Gatekeeper, code signature, plist, structure, architecture, and translocation diagnostics.
- Removes only `com.apple.quarantine` by default, leaving other extended attributes alone.
- Keeps scanning read-only: inspection never modifies app bundles.
- Shows skipped paths when macOS permissions prevent touching a nested file.
- Offers advanced repair only after explicit confirmation.
- Works as an interactive TUI, JSON reporter, or batch fixer.

## Safety

The default fix is intentionally narrow. It removes quarantine metadata and avoids destructive shortcuts.

By default `rapuncell` does not:

- globally disable Gatekeeper;
- remove existing signatures;
- replace a developer signature with an ad-hoc signature;
- run recursive permission repair;
- clear all extended attributes with `xattr -cr`.

Advanced repair is available for cases where quarantine cleanup is not enough. It can ad-hoc sign unsigned apps, replace an existing signature, add a Gatekeeper allow-list entry, or repair permissions inside a validated `.app` bundle. Those actions require `x` in the TUI or explicit CLI flags.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/DmitriyKurilenko/rapuncell/main/scripts/install.sh | bash
```

Or install from source:

```bash
go install github.com/DmitriyKurilenko/rapuncell/cmd/rapuncell@latest
```

Or build locally:

```bash
git clone https://github.com/DmitriyKurilenko/rapuncell
cd rapuncell
go build -o rapuncell ./cmd/rapuncell
sudo mv rapuncell /usr/local/bin/
```

## Usage

```bash
rapuncell
```

Useful CLI modes:

```bash
rapuncell --json
rapuncell --fix-all
rapuncell --scan-dir /path/to/folder
```

Advanced batch repair flags:

```bash
rapuncell --fix-all --allow-adhoc-sign
rapuncell --fix-all --replace-signature
rapuncell --fix-all --gatekeeper-allow
rapuncell --fix-all --allow-permissions
```

## TUI Keys

- `↑` / `↓` or `k` / `j` — move
- `Space` — select app
- `a` — select or clear all visible apps
- `/` — filter by app name or bundle id
- `Enter` — details
- `f` — safe fix selected apps
- `x` — advanced repair selected apps
- `r` — rescan
- `?` — help
- `q` — quit

## Notes

If an app is unsigned, has a revoked signature, or is genuinely corrupted, removing quarantine may not be enough. In that case use advanced repair only if you trust the app source. Otherwise reinstall the app from the vendor.

`rapuncell` is macOS-only and uses native system tools such as `xattr`, `spctl`, `codesign`, `plutil`, `file`, and `otool`.

## License

MIT
