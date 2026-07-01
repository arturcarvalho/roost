# roost

A tiny CLI that fetches config files from a GitHub repo and installs them onto
the current machine. Point it at a repo, pick what you want, and roost copies
each config to the right place for your OS.

No manifest file — the folder structure *is* the spec.

## Install

**curl → binary** (installs to `~/.local/bin/roost`):

```sh
curl -fsSL https://raw.githubusercontent.com/arturcarvalho/roost/main/install.sh | bash
```

Make sure `~/.local/bin` is on your `PATH`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

**From source** (requires Go):

```sh
go install github.com/arturcarvalho/roost@latest
```

## Usage

### Interactive

```sh
roost <owner/repo>
```

roost clones the repo, scans it for configs available on your OS, and shows a
multi-select menu:

```
Select configs to install
space: toggle  ·  enter: confirm  ·  q: quit

▶ ● nvim [shared]
  ○ starship [shared]
  ○ zellij [linux]
```

| Key              | Action           |
| ---------------- | ---------------- |
| `↑`/`k`, `↓`/`j` | move cursor      |
| `space`          | toggle selection |
| `enter`          | install selected |
| `q` / `ctrl+c`   | quit             |

### Non-interactive

Use `--pick` to install specific configs without the menu (handy in setup
scripts):

```sh
roost arturcarvalho/dotfiles --pick nvim,starship
```

`--pick` takes a comma-separated list of config names. If none of the requested
names exist, roost exits with an error.

## How the source repo must be laid out

roost expects a `configs/` directory with per-platform buckets:

```
configs/
  shared/    # installed on any OS
  mac/       # macOS only
  linux/     # Linux only
```

Each **entry** inside a bucket (a file *or* a directory) is one config, and its
name is the config name. On a run, roost looks at `shared` plus the bucket for
the current OS (`mac` on macOS, `linux` everywhere else) and offers everything
it finds.

Example:

```
configs/
  shared/
    nvim/          # a directory config → installed as a whole
    starship       # a file config (see naming note below)
  linux/
    zellij/
  mac/
    wezterm
```

## Where configs get installed

The **name of the config entry** determines its destination. roost knows a few
tools and resolves their config location dynamically (querying the tool or
checking well-known paths); anything else falls back to `~/.config/<name>`.

| Config name     | Destination                                                                        |
| --------------- | ---------------------------------------------------------------------------------- |
| `nvim`          | `nvim`'s config dir via `stdpath('config')`, else `~/.config/nvim`                  |
| `zellij`        | `~/.config/zellij`                                                                  |
| `wezterm`       | `~/.wezterm.lua` or `~/.config/wezterm/wezterm.lua` (whichever exists), else the first |
| `starship`      | `$STARSHIP_CONFIG`, else `~/.config/starship.toml`                                  |
| *anything else* | `~/.config/<name>`                                                                  |

Because the name drives the destination, name your entries to match the tool.
For a file-based config like starship, name the entry `starship` (roost maps it
to `starship.toml`), not `starship.toml`.

> **Installs overwrite.** A directory config replaces the existing destination
> directory entirely; a file config overwrites the existing file. There is no
> backup — commit or back up anything you care about first.

## What a run does

1. Shallow-clones `https://github.com/<owner/repo>.git` into a temp dir (needs `git`).
2. Scans `configs/shared` and `configs/<your-os>`.
3. You pick configs (menu, or `--pick`).
4. Each selection is copied to its resolved destination.
5. The temp clone is removed.

## Releases

Pushing a `v*` tag triggers a GitHub Actions + GoReleaser workflow that builds
`linux`/`darwin` binaries for `amd64`/`arm64` and publishes a release.
`install.sh` pulls the latest release for your platform.
