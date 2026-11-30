# Proposal

## Why

"atuin-threads-tui" and "att" describe the first feature, not the tool. The
project gets its own name, `ook`, with a banner for the GitHub page, before
more people install it under the old name.

## What Changes

- **BREAKING**: the binary is renamed from `att` to `ook`. `ook --version`
  prints `ook <version>`, usage and error prefixes say `ook`.
- The Go module path becomes `github.com/mipmip/ook` and `cmd/att/` becomes
  `cmd/ook/`.
- The app header reads `ook · atuin threads`.
- Exported files are named `ook-<short id>-<first>-<last>.md`.
- The flake package, app and gate, goreleaser and the release workflow build
  and publish `ook`.
- README, AGENTS.md, CLAUDE.md and docs/RELEASING.md use the new name; the
  README opens with the banner, stored as `docs/ook-banner.png`.
- `.beans.yml` names the project `ook` and gives new beans the prefix `ook-`.
  Existing bean ids keep their `atuin-threads-tui-` prefix.
- Out of the repository change, as follow-up: renaming the GitHub repository
  to `mipmip/ook` and moving the local directory.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli-entrypoint`: the executable is named `ook`.
- `release`: the version is reported by `ook` and the workflow publishes `ook`.
- `thread-browser`: export files carry the `ook-` prefix.

## Impact

`go.mod` and every import, `cmd/att` to `cmd/ook`, `internal/ui` strings
(header, export name, temporary file), `flake.nix`, `.goreleaser.yaml`,
`.github/workflows/release.yml`, `scripts/release.sh`, `.gitignore`,
`.beans.yml`, docs, tests that assert the old strings. Users who installed
`att` get `ook` on the next release and lose the old command.

## Bean

`atuin-threads-tui-ywkc`
