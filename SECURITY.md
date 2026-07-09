# Security Policy

`rapuncell` работает с локальными `.app`-бандлами и вызывает macOS system tools (`xattr`, `spctl`, `codesign`, `plutil`, `file`, `otool`, `ditto`, `chmod`).

## Reporting

For vulnerabilities, use GitHub Security Advisories when the repository is public. If advisories are unavailable, open a minimal issue asking for a private contact channel and do not include exploit details in the public issue.

## Scope

Security-sensitive areas:

- inspector must stay read-only;
- fixer must not globally disable Gatekeeper;
- fixer must not remove signatures or replace existing signatures without explicit opt-in;
- quarantine cleanup must remove only `com.apple.quarantine`;
- recursive permission repair must stay inside a validated `.app` bundle.

## Supported Versions

Only the latest tagged release is supported.
