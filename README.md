# kiek

*kiek* is Low German for "look". A fast terminal viewer for reviewing git changes and browsing files, built for AI-assisted workflows: run it in its own terminal tab next to Claude Code (or any other agent or editor) and watch the changes land as they happen.

![Changes view](docs/changes.png)

## What it does

- **Changes**: every changed file, grouped into *Conflicts*, *Staged*, *Unstaged* and *Untracked*. Select one to see its diff with syntax highlighting, line numbers for both sides and hunk navigation. Untracked files are shown as entirely added.
- **Files**: a collapsible tree of the repository (tracked and untracked files, `.gitignore` respected). Changed files and the directories that contain them are marked. Select a file to read it with syntax highlighting, or press `d` to see its diff against `HEAD`.
- **Live**: kiek checks for changes every second and refreshes on its own, keeping your selection and scroll position. Edit files in another tab and kiek follows.

![Files view](docs/files.png)

kiek only reads. It never changes your repository.

## Install

### Homebrew (macOS, Linux)

```sh
brew install kritterb/tap/kiek
```

### Download a release

Grab the archive for your machine from the [releases page](https://github.com/kritterb/kiek/releases) (`darwin_arm64` for Apple silicon, `darwin_amd64` for Intel Macs), or in one go:

```sh
curl -sL https://github.com/kritterb/kiek/releases/latest/download/kiek_darwin_arm64.tar.gz | tar xz kiek
sudo mkdir -p /usr/local/bin
sudo mv kiek /usr/local/bin/
```

The binary is not signed by Apple. If you downloaded it with a browser and macOS refuses to open it, run `xattr -d com.apple.quarantine /usr/local/bin/kiek` once. Downloads with `curl` and Homebrew installs are not affected.

### With Go

You need [Go](https://go.dev/dl/) 1.25 or newer and git.

```sh
go install github.com/kritterb/kiek@latest
```

This puts `kiek` into `$(go env GOPATH)/bin` (usually `~/go/bin`); make sure that is on your `PATH`. Or build from a clone with `go build -o kiek .`.

## Releasing

Push a tag and GitHub Actions builds binaries for macOS and Linux (arm64 and amd64) with [GoReleaser](https://goreleaser.com), publishes them as a GitHub release and updates the Homebrew tap:

```sh
git tag v0.1.0 && git push origin v0.1.0
```

The Homebrew step needs the repository `kritterb/homebrew-tap` and a repository secret `HOMEBREW_TAP_TOKEN` (a fine-grained token with *Contents: read and write* on that repository). Without the secret the release still works, only the tap is not updated.

## Usage

```sh
kiek            # the repository you are in
kiek ~/src/app  # another repository
kiek --files    # start in the Files tab
```

| Flag | Default | |
|---|---|---|
| `--interval` | `1s` | how often to look for changes; `0` turns auto refresh off (`r` still refreshes) |
| `--theme` | follows the terminal | any [Chroma style](https://xyproto.github.io/splash/docs/), e.g. `monokai`, `dracula`, `github` |
| `--files` | off | start in the Files tab |
| `--no-mouse` | off | don't capture the mouse, so the terminal's own text selection works |

### Keys

| Key | |
|---|---|
| `1` / `2` | Changes / Files |
| `tab` | move focus between list and viewer |
| `j` `k` `↑` `↓` | move in the list, or scroll the viewer |
| `enter` `l` `→` | open the file in the viewer, or unfold a directory |
| `h` `←` | fold a directory, or go to its parent |
| `J` / `K` | scroll the viewer while staying in the list |
| `n` / `N` | next / previous hunk |
| `[` / `]` | previous / next file |
| `space` `b`, `ctrl+d` `ctrl+u` | page, half page in the viewer |
| `g` / `G` | top / bottom |
| `h` `l` in the viewer, `0` | scroll sideways, back to column 1 |
| `d` | Files tab: toggle between content and diff vs `HEAD` |
| `r` | refresh now |
| `?` | help |
| `q` | quit |

The mouse wheel scrolls the pane under the pointer; clicking selects.

### Terminal notes (macOS)

kiek works in Terminal.app, iTerm2, Ghostty, WezTerm, Kitty and others. Terminal.app has no true colour, so colours are mapped to its 256-colour palette and look a little flatter there. With mouse capture on, hold `⌥ Option` (Terminal.app, iTerm2) to select text, or start kiek with `--no-mouse`.

## How it works

kiek calls the `git` command line (`git status --porcelain=v2`, `git diff`, `git ls-files`) rather than reimplementing git, so it sees exactly what you see. Auto refresh polls `git status` and the modification times of changed files; this needs no file watchers and works the same for every repository size and filesystem.

```
main.go               flags, starts the UI
internal/git          git commands and status parsing (later: rebase/merge helpers)
internal/diff         unified diff parser
internal/highlight    Chroma syntax highlighting
internal/tree         file tree
internal/ui           Bubble Tea model, views and keys
```

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss) and [Chroma](https://github.com/alecthomas/chroma).

## Roadmap

- staging and unstaging hunks
- side-by-side diffs
- commit log and diffs of commits and branches
- helpers for interactive rebase and merge conflicts

## License

MIT
