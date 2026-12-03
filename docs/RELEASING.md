# Releasing ore

Ore ships as a single Go binary. Releases are cut by pushing an annotated
semver tag; GitHub Actions runs GoReleaser and publishes a GitHub Release with
archives, checksums, and a changelog.

## One-time setup

- The repository is public at <https://github.com/rsiota/ore>.
- `GITHUB_TOKEN` is provided by Actions; it needs `contents: write` (already
  declared in `.github/workflows/release.yml`).
- Optional package-manager publishers are gated on secrets. If a secret is
  missing, GoReleaser skips that publisher and the GitHub release still
  succeeds.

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

## Optional: Homebrew

1. Create a public `rsiota/homebrew-tap` repository.
2. Create a fine-grained personal access token with **Contents: read and write**
   on that repository.
3. Add it to this repository as the secret `HOMEBREW_TAP_GITHUB_TOKEN`.

The next tag publishes `Casks/ore.rb`; users install with:

```sh
brew install --cask rsiota/tap/ore
```

## Optional: Scoop

1. Create a public `rsiota/scoop-bucket` repository.
2. Create a fine-grained token with **Contents: read and write** on it.
3. Add it as the secret `SCOOP_BUCKET_GITHUB_TOKEN`.

Users install with:

```powershell
scoop bucket add rsiota https://github.com/rsiota/scoop-bucket
scoop install ore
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
