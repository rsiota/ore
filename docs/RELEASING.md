# Releasing ore

Ore ships as a single Go binary. Releases are cut by pushing an annotated
semver tag; GitHub Actions runs GoReleaser and publishes a GitHub Release with
archives, checksums, and a changelog.

## One-time setup

- The repository is public at <https://github.com/rsiota/ore>.
- `GITHUB_TOKEN` is provided by Actions; it needs `contents: write` (already
  declared in `.github/workflows/release.yml`).
- Package-manager publishers are gated on secrets. If a secret is missing,
  GoReleaser skips that publisher and the GitHub release still succeeds.
- The Homebrew tap is <https://github.com/rsiota/homebrew-tap> and the Scoop
  bucket is <https://github.com/rsiota/scoop-bucket>.

## Cut a release

```sh
git switch main
git pull

make test            # optional sanity check
goreleaser check     # validate .goreleaser.yaml

git tag -a v0.1.0 -m "ore v0.1.0"
git push origin v0.1.0
```

Then watch the **Release** workflow. GoReleaser:

- builds `darwin`, `linux`, and `windows` (`amd64`, plus `arm64` on
  macOS/Linux), with `CGO_ENABLED=0`;
- stamps `internal/version.Version` via ldflags, so `ore -version` reports the
  tag;
- uploads `.tar.gz` archives (`.zip` on Windows), `checksums.txt`, and a
  GitHub-generated changelog;
- marks tags containing a hyphen (for example `v0.2.0-rc.1`) as prereleases.

To dry-run the whole build locally without touching GitHub:

```sh
make snapshot
ls dist/
./dist/ore_*/ore -version
```

## Homebrew (configured)

The public tap is <https://github.com/rsiota/homebrew-tap>. Every release
publishes `Casks/ore.rb` there when `HOMEBREW_TAP_GITHUB_TOKEN` is set.

Users install with:

```sh
brew trust rsiota/tap   # Homebrew 7+: trust the third-party tap
brew install --cask rsiota/tap/ore
```

The cask clears the macOS quarantine flag on the downloaded binary in a
`postflight` hook. Without it, an unsigned Go binary can hang under Gatekeeper
instead of starting. The hook only runs on macOS and is harmless elsewhere.

The release token only needs **Contents: read and write** on the tap repo. To
rotate it:

```sh
gh secret set HOMEBREW_TAP_GITHUB_TOKEN
```

## Scoop (configured)

The public bucket is <https://github.com/rsiota/scoop-bucket>. Every release
publishes `bucket/ore.json` there when `SCOOP_BUCKET_GITHUB_TOKEN` is set.

Users install with:

```powershell
scoop bucket add rsiota https://github.com/rsiota/scoop-bucket
scoop install ore
```

The token only needs **Contents: read and write** on the bucket repo. To rotate
it:

```powershell
gh secret set SCOOP_BUCKET_GITHUB_TOKEN
```

## Optional: AUR

1. Register at <https://aur.archlinux.org>.
2. Create an SSH key for AUR, add the public key to your AUR account, and add
   the private key contents as the secret `AUR_KEY`.
3. Make sure the `ore-bin` package name is available.

The next tag pushes `ore-bin` and users install with `yay -S ore-bin` (or their
AUR helper of choice).

## Versioning

- `vMAJOR.MINOR.PATCH` for stable releases; bump the minor while the UI is
  still moving fast.
- Pre-1.0: breaking CLI/config changes can land in minor releases, but call
  them out in the release notes.
- The changelog is generated from commit subjects; keep the `docs:`, `test:`,
  `ci:`, and `chore:` prefixes out of user-facing notes (they are filtered).
