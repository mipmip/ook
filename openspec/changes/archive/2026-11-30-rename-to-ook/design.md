# Design

## Context

The old name sits in four kinds of places: the Go module path (every import),
the command directory and binary (`cmd/att`, flake, goreleaser, release script),
user-visible strings at runtime (header, usage, export file name, temporary
clipboard file), and prose (README, AGENTS.md, CLAUDE.md, docs, flake
description). The repository on GitHub and the local directory also carry it,
but neither can change from inside the repository.

## Goals / Non-Goals

**Goals:**

- One commit that leaves no `att` or `atuin-threads-tui` in code, build files or
  current docs, apart from the cases listed under Non-Goals.
- The gate passes on the renamed module before anything is pushed.

**Non-Goals:**

- Renaming existing bean ids or their files. They keep the
  `atuin-threads-tui-` prefix; renaming them would break `parent:` links.
- Rewriting the CHANGELOG history, archived changes and the original design
  briefing and mockups in `design/`; they describe what was true when they were
  written. Test fixtures that use the old directory as sample data stay too.
- Rewording "att" in the prose of specs whose behaviour does not change, such as
  `session-continue`. The deltas cover every requirement that names the binary
  or a file name; other prose mentions are updated when those specs next change.
- A compatibility `att` symlink or wrapper. At 0.x a clean break is cheaper than
  carrying an alias.

## Decisions

### Order of the rename

```
 1. repo change (this change, shipped as one commit, pushed to the old remote)
 2. gh repo rename ook, then git/jj remote set to git@github.com:mipmip/ook.git
 3. claude-move-project ~/gh.mipmip/atuin-threads-tui ~/gh.mipmip/ook
```

Step 1 first, because GitHub redirects the old URL, so the push in step 1 and
any clone in between keep working. Step 2 needs confirmation from the user since
it changes a public resource. Step 3 runs last and outside Claude:
`claude-move-project` refuses while a process has its working directory inside
the project, which includes this Claude session.

### Mechanical rename

- `go.mod` module line plus a rewrite of import paths with `gofmt -r` or `sed`,
  then `go build ./...` and `go mod vendor` so `vendor/modules.txt` matches.
- `git mv cmd/att cmd/ook` (through jj, as a file move) keeps the history of
  `main.go` and `VERSION`.
- Runtime strings: header `ook`, flag set name, `ook %s` version line, `ook:`
  error prefix, export name `ook-<id>-<first>-<last>.md`, temp file
  `ook-clipboard-*`.

### Banner

The banner (2172x724 PNG, about 1.6 MB) is copied to `docs/ook-banner.png` and
shown as the first element of the README with alt text. GitHub's social preview
image has no API, so it is set by hand in the repository settings.

### Beans

`.beans.yml` gets `name: ook` and `prefix: ook-`. The CLAUDE.md and AGENTS.md
example that explains bean ids keeps working for both prefixes; the text names
both.

## Risks / Trade-offs

- [Someone installed `att` from the v0.1.0 release] -> the CHANGELOG entry is
  marked BREAKING and names the new command.
- [A missed occurrence of the old name] -> the last task greps the tree for
  `att` and `atuin-threads-tui` outside the allowed places.
- [The flake's vendor hash changes with the module path] -> the gate rebuilds
  it; if `vendorHash` is pinned, it is updated in the same task.
- [Banner adds 1.6 MB to the repository] -> acceptable once; it is not
  regenerated.

## Migration Plan

Users replace `att` with `ook` after the next release. Locally, step 3 above
moves the directory together with the Claude sessions.
