![ook: more magic with your Atuin history](docs/ook-banner.png)

# ook

A terminal user interface for browsing the threads from your atuin shell
history: read, filter, search, and export the conversations that atuin recorded.

```bash
nix run            # start the TUI
nix build          # ./result/bin/ook
```

## Continue a session in this directory

After moving or renaming a project, start `ook` in the new directory, select an
old thread in the list or open it, and press `c`. After you confirm with `y`,
ook forks the session into a new one with a new id in the current directory and
resumes it. The original session stays where it was. This works for Claude
Code, Codex and opencode.

## Development

```bash
nix develop        # go, gopls, sqlite
bash scripts/gate.sh
nix flake check
```

## Releasing

The version lives in `cmd/ook/VERSION`. See [docs/RELEASING.md](docs/RELEASING.md)
for the bump, the dry run, and what a `v*` tag publishes.
