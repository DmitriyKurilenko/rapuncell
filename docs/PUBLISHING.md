# Publishing Checklist

## First GitHub Push

1. Confirm the actual GitHub owner/repo from VS Code/GitHub setup.
2. Create the repository on GitHub.
3. Configure `origin` with the real repository URL:

   ```bash
   git remote add origin git@github.com:<owner>/<repo>.git
   git push -u origin main
   ```

4. Confirm GitHub Actions CI passes.

## Release

1. Check `VERSION.md`.
2. Create and push a tag:

   ```bash
   git tag "v$(cat VERSION.md)"
   git push origin "v$(cat VERSION.md)"
   ```

3. The release workflow publishes:
   - `rapuncell_<version>_darwin_arm64.tar.gz`
   - `rapuncell_<version>_darwin_amd64.tar.gz`
   - `checksums.txt`

4. Test installer:

   ```bash
   curl -fsSL https://raw.githubusercontent.com/<owner>/<repo>/main/scripts/install.sh | bash
   rapuncell --version
   ```

## Homebrew

Homebrew tap publishing is intentionally separate from the first GitHub release.

1. Create the Homebrew tap repository.
2. Decide whether to enable GoReleaser publishing from `.goreleaser.yml` or maintain the formula manually.
3. If GoReleaser publishes to the tap, add the required GitHub token secret before enabling it in CI.
