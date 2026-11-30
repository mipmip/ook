# Tasks: rename-to-ook

## 1. Module and command

- [x] 1.1 Change the module line in `go.mod` to `github.com/mipmip/ook`, rewrite
      every import path, run `go mod vendor`; verify `go build ./...` passes and
      `grep -rn atuin-threads-tui --include=*.go .` finds nothing outside `vendor/`
- [x] 1.2 Move `cmd/att` to `cmd/ook` and update `flake.nix` (description,
      `pname`, `subPackages`, `mainProgram`, app path, dev shell greeting, gate
      name), `.goreleaser.yaml`, `.github/workflows/release.yml`,
      `scripts/release.sh` and `.gitignore`; verify `nix build` produces
      `./result/bin/ook`

## 2. Runtime strings

- [x] 2.1 Rename the flag set, usage text, `ook <version>` line and `ook:` error
      prefix in `cmd/ook/main.go`; verify `cmd/ook` tests assert the new strings
      and pass
- [x] 2.2 Rename the header to `ook · atuin threads`, the export file to
      `ook-<short id>-<first>-<last>.md` and the clipboard temp file to
      `ook-clipboard-*`; verify the UI tests that check the header and the export
      name assert the new strings and pass

## 3. Docs and beans

- [x] 3.1 Copy the banner to `docs/ook-banner.png` and open the README with it,
      then rename the project in README, AGENTS.md, CLAUDE.md and
      docs/RELEASING.md, naming both bean prefixes where ids are explained;
      verify the README renders the image path that exists
- [x] 3.2 Set `name: ook` and `prefix: ook-` in `.beans.yml`; verify
      `beans list` still lists the existing `atuin-threads-tui-` beans
- [x] 3.3 Add a BREAKING entry under `### Changed` in CHANGELOG `[Unreleased]`
      naming the new command; verify the section reads correctly

## 4. Verify

- [x] 4.1 Grep the tree for `atuin-threads-tui` and for `att` as a word,
      excluding `vendor/`, `.beans/`, `CHANGELOG.md` history, archived changes and
      the `attachment` abbreviation; verify only the allowed places remain
- [x] 4.2 Run `nix flake check`; verify build, vet, tests and the coverage gate
      pass

## Workflow follow-up

- Ship and archive the change; set `openspec-link` on bean
  `atuin-threads-tui-ywkc`.
- After the user confirms: `gh repo rename ook` and point the remote at
  `git@github.com:mipmip/ook.git`.
- The user uploads `docs/ook-banner.png` as the social preview in the GitHub
  settings.
- The user, outside Claude: `claude-move-project ~/gh.mipmip/atuin-threads-tui ~/gh.mipmip/ook`.
