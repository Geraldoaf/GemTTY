<p align="center">
  <img src="packaging/gemtty.svg" alt="Gemtty" width="96" />
</p>

<h1 align="center">Gemtty</h1>

[Português (BR)](README.md) | **English**

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)
![Flange](https://img.shields.io/badge/flange-Vulkan%201.3%20%2B%20SDL3-E32636?style=flat-square)
![libghostty-vt](https://img.shields.io/badge/VT-libghostty--vt-4B5563?style=flat-square)
![License](https://img.shields.io/badge/License-Apache%202.0-blue?style=flat-square)

A GPU-accelerated terminal emulator written in Go using `flange` (Vulkan 1.3 + SDL3), `libghostty-vt` (via CGO), and `pty`, focused on productivity with native tiling, inline images, animated GIFs, and hot-reloading GLSL/SPIR-V shaders.

---

## 🖼️ Screenshots

| Without shaders | With shader (`crt.fs`) |
| :---: | :---: |
| ![Gemtty without shaders](docs/screenshots/no-shader.png) | ![Gemtty with crt.fs shader](docs/screenshots/with-shader.png) |

---

## ✨ Key Features

- **High-performance VT emulation:** powered by `libghostty-vt` via CGO.
- **GPU rendering with `flange` (Vulkan 1.3 + SDL3):** true background transparency, configurable blur, inline images (`OSC 1337` and Kitty `\x1b_G`), and animated GIF support.
- **Tabs, groups, and BSP tiling:** automatic grouping by working directory and Hyprland-style (*dwindle*) pane splitting with vim motions and drag-to-resize dividers.
- **Configurable UI:** `sidebar` (auto-hide, pinned open, or closed), `topbar`, or `none`, built-in Vault, scrollback search, copy-on-select, and a settings modal (`Ctrl + ,`).
- **Hot-reloading GLSL shaders:** 13 built-in shaders precompiled to SPIR-V and embedded in `internal/gfx/spv/` (no `glslc` needed), plus automatic Vulkan 1.3 translation and `glslc` compilation for custom shaders (`docs/SHADER_API.md`).

---

## 🚀 Build & Run

### Prerequisites
- **Go 1.27+** with **CGO enabled** (`CGO_ENABLED=1`) and a C compiler
- **`git`** and **`cmake`** (used automatically by `make` to clone and build `flange` from https://github.com/Geraldoaf/flange into `third_party/flange`)
- **Linux** with **Vulkan 1.3+**, **SDL3**, **HarfBuzz**, **Fontconfig**, **FreeType**, and **librsvg** (plus an active compositor for true transparency)
- **`third_party/libghostty-vt`** (bundled in the repository)
- **Optional:**
  - `glslc` (`shaderc`) to compile custom shaders or run `make shaders`
  - `rsvg-convert` (`librsvg2-bin`) for `make icons`
  - `desktop-file-validate` (`desktop-file-utils`) for `make check-desktop`

### Quick Start

```bash
# Clone the repository
git clone https://github.com/Geraldoaf/GemTty.git
cd GemTty

# Verify that libghostty-vt and libflange are available
make check-deps

# (Optional) Initialize ~/.config/gemtty/shaders with a starter shader template
make init-shaders

# Build and run
make run

# Build only into bin/gemtty
make build

# Run tests
make test
```

### Install the desktop entry

The project ships a `Makefile` and the `scripts/install.sh` script to build the
binary and install it together with the icons and the `.desktop` entry.

#### Makefile targets

| Command | What it does |
| :--- | :--- |
| `make` or `make all` | Build and install the binary into `~/.local/bin` (same as `make install-bin`) |
| `make help` | List all available targets and variables |
| `make flange` | Clone (if needed) and build `flange` into `third_party/flange` |
| `make check-deps` | Verify `libghostty-vt` and ensure `libflange.so` is built |
| `make build` | Build the binary at `bin/gemtty` |
| `make run` | Build and run `bin/gemtty` |
| `make test` | Run `CGO_ENABLED=1 go test ./...` |
| `make shaders` | Regenerate `internal/gfx/spv/*.spv` from `shaders/*.fs` (requires `glslc`) |
| `make init-shaders` | Create `~/.config/gemtty/shaders` with a starter shader template |
| `make install-bin` | Build and install only the binary into `$(BINDIR)` |
| `make install` | Build and install the binary, icons, and `.desktop` entry |
| `make uninstall` | Remove the installed files (keeps `~/.config/gemtty`) |
| `make icons` | Regenerate the PNG icons from `packaging/gemtty.svg` |
| `make check-desktop` | Validate the generated `.desktop` file |
| `make clean` | Remove `bin/` and the legacy root binary |

#### Install location

```bash
# Per-user install in ~/.local (no sudo required)
make install

# System-wide install
sudo make install PREFIX=/usr/local

# Custom prefix
make install PREFIX=/opt/gemtty

# Staging for packaging (does not touch the system)
make install DESTDIR=/tmp/gemtty-pkg PREFIX=/usr/local
```

Makefile variables:

| Variable | Default | Description |
| :--- | :--- | :--- |
| `PREFIX` | `$(HOME)/.local` | Installation prefix |
| `BINDIR` | `$(PREFIX)/bin` | Directory where the binary is installed |
| `DESTDIR` | empty | Staging directory for packaging |
| `GO` | `go` | Go command used for building |
| `FLANGE_REPO` | `https://github.com/Geraldoaf/flange.git` | Git repository used to clone `flange` |
| `FLANGE_DIR` | `third_party/flange` | Directory where `flange` is cloned and built |

The default `make` target already installs the binary into `~/.local/bin`. Use
`make install` when you also want the icons and application menu entry. To pick
another binary directory:

```bash
make BINDIR="$HOME/bin"
make install BINDIR="$HOME/bin"
```

#### Installer script

The script can also be used directly, without the `Makefile`:

```bash
./scripts/install.sh                 # build and install into ~/.local
./scripts/install.sh --no-build      # use the already-built binary
./scripts/install.sh --uninstall     # remove the installation
./scripts/install.sh --help          # show all options
```

Options:

| Option | Description |
| :--- | :--- |
| `--no-build` | Do not build; use the existing `bin/gemtty` (or legacy `./gemtty`) |
| `--uninstall` | Remove the binary, icons, and `.desktop` entry |
| `-h`, `--help` | Show the help |

Environment variables accepted by the script:

| Variable | Default | Description |
| :--- | :--- | :--- |
| `PREFIX` | `$HOME/.local` | Installation prefix |
| `BINDIR` | `$PREFIX/bin` | Binary directory |
| `DATADIR` | `$PREFIX/share` | Data directory (icons and `.desktop`) |
| `DESTDIR` | empty | Staging directory for packaging |

Then look for **Gemtty** in the application menu. The entry uses the absolute
binary path, so it works even when `~/.local/bin` is not in `PATH`. On KDE the
script also refreshes the application menu cache automatically.

---

## ⌨️ Shortcuts

| Shortcut | Action |
| :--- | :--- |
| `Ctrl + ,` or `Ctrl + Shift + +` | Open / close settings (`Esc` closes) |
| `Ctrl + Shift + T` | New tab |
| `Ctrl + Shift + G` | New custom group (double-click in Sidebar to rename) |
| `Ctrl + Shift + L` | Toggle current group between Tabs and Tiling mode |
| `Ctrl + Shift + B` | Cycle sidebar: auto-hide → pinned open → closed fixed |
| `Ctrl + Shift + Enter` / `Ctrl + Shift + D` | Split pane (*dwindle*) |
| `Ctrl + Alt + Arrows` or `Ctrl + Alt + H/J/K/L` | Move focus between panes (vim motions) |
| `Ctrl + Alt + Shift + Arrows` or `Ctrl + Alt + Shift + H/J/K/L` | Resize panes (or drag the divider) |
| `Ctrl + Shift + E` | Toggle parent split axis (horizontal / vertical) |
| `Ctrl + Shift + X` | Swap child order in split |
| `Alt + Shift + Arrows` or `Alt + Shift + H/J/K/L` | Swap focused pane with neighbor |
| `Ctrl + Shift + Z` | Toggle zoom on focused pane |
| `Ctrl + Shift + W` | Close focused pane or tab |
| `Ctrl + Tab` / `Ctrl + Shift + Tab` | Next / previous tab |
| `Ctrl + 1..9` | Jump directly to tab |
| `Ctrl + Shift + C` | Copy selected text to clipboard |
| `Ctrl + Shift + V` | Paste from clipboard |
| `Ctrl + Shift + F` | Open / close scrollback search |
| `Ctrl + Shift + P` | Open / close Vault |
| `Ctrl + =` / `Ctrl + -` / `Ctrl + 0` | Increase / decrease / reset font size |
| `Shift + PageUp` / `Shift + PageDown` | Scroll scrollback up / down |
| `Ctrl + Shift + S` / `Ctrl + Shift + Alt + S` | Next / previous shader |
| `Ctrl + Shift + R` | Reload `config.json` and recompile active shader |
| `Ctrl + Shift + ↑` / `↓` | Increase / decrease background opacity |

When you release the left mouse button after selecting text, the content is automatically copied to the clipboard and a notice appears on screen (configurable via `copy_on_select`).

---

## ⚙️ Configuration

Configuration is stored in `~/.config/gemtty/config.json`:

```json
{
  "theme": "",
  "font_family": "",
  "font_size": 18,
  "line_height": 1.0,
  "background_opacity": 0.88,
  "blur": false,
  "target_fps": 60,
  "session_ui": "sidebar",
  "sidebar_default_state": "auto-hide",
  "pane_gap": 6,
  "pane_border_size": 2,
  "cursor_style": "block",
  "scrollback_lines": 10000,
  "copy_on_select": true,
  "shaders": ["cursor_smear.fs"]
}
```

- `font_family`: system font family name (e.g. `"MesloLGS Nerd Font Mono"`) or path to a `.ttf`/`.otf` file (empty uses the built-in font).
- `line_height`: line-height multiplier (default `1.0`).
- The `Ctrl+,` menu lists only monospaced fonts installed on the machine; the dropdown is mouse-scrollable.
- Automatic fallback: installed Nerd Fonts are discovered and loaded in chunks, prioritizing distribution, branch, and language icons (Arch Linux, Git, Go, Python, Rust, etc.), even when the primary font is something else.
- `session_ui`: `"sidebar"`, `"topbar"`, or `"none"`.
- `sidebar_default_state`: initial sidebar state (`"auto-hide"`, `"pinned"`, or `"closed"`).
- `blur`: enable background blur effect (paired with `background_opacity`).
- `copy_on_select`: automatically copy selection on mouse release (default `true`).
- `scrollback_lines`: maximum lines retained in scrollback history (default `10000`).
- Custom shaders (`.glsl` or `.fs`) can be placed in `~/.config/gemtty/shaders/` (requires `glslc` for runtime compilation). See [docs/SHADER_API.md](docs/SHADER_API.md) for full details.

---

## 🗺️ Roadmap

- [x] High-performance VT emulation with `libghostty-vt`
- [x] GPU rendering with `flange` (Vulkan 1.3 + SDL3)
- [x] Inline images (`OSC 1337`, Kitty Graphics) and animated GIFs
- [x] Tabs, automatic directory grouping, and Hyprland-style BSP tiling
- [x] Gemtty Shader API v1 with embedded SPIR-V and hot-reload
- [x] Mouse text selection, copy-on-select, and scrollback search
- [x] Custom color themes and font fallback (Nerd Fonts / emojis)
- [ ] Native SSH sessions (`internal/session`)
- [ ] Pre-built Linux releases

---

## 📄 License

Distributed under the [Apache-2.0](LICENSE) license.
