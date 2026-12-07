# Phantom

**Phantom** is a zero-dependency Go terminal telemetry workbench that transforms your terminal into a calm, high-density, realistic engineering console.

Designed with the restrained visual craft of modern TUI tools (`btop`, `k9s`, `pwndbg`) rather than flashy Hollywood clichés, Phantom launches into an interactive Command Deck where you can select from **7 operational profiles** across infrastructure, networking, compilation, binary forensics, ultra-low-latency streaming, and autonomous multi-workspace rotation.

![Phantom Main Menu](docs/screenshots/main-menu.png)

---

## Highlights

- **Zero External Dependencies** — Built purely on the Go standard library and Linux `syscall` raw TTY control. Compiles in under a second into a single standalone binary.
- **Flicker-Free 24-bit TrueColor Engine** — Double-buffered cell-grid diff compositor wrapped in DEC 2026 synchronized output (`?2026h` / `?2026l`), running smoothly at 20 FPS with minimal CPU usage.
- **High-Density Realistic Aesthetics** — Crisp Unicode hairline borders, 8-subpixel fractional progress bars, inline sparklines, HDR latency histograms, live 64-bit x86_64 register monitors, and structured kernel/network telemetry.
- **Instant `ESC` Return** — Dedicated escape-sequence disambiguator lets you jump straight back to the Main Menu on a single `ESC` press without breaking arrow keys.
- **4 Switchable Color Palettes** — Switch live at any time with `T` (`Obsidian Cyan`, `Matrix Phosphor`, `Frost Mono`, `Carbon Amber`).
- **Stealth Bar (`H`)** — Toggle the bottom keybinding hint bar off for a 100% clean, authentic console display.

---

## Screenshots

### `01 // Cluster & Neural Telemetry` — Matrix Phosphor Theme
Kubernetes workload scheduler table, 8-node GPU CPU/VRAM matrix, eBPF kernel scheduler trace, and service mesh RPC telemetry.

![Cluster Telemetry in Matrix Phosphor](docs/screenshots/cluster-matrix.png)

### `04 // Binary & Memory Forensics` — Obsidian Cyan Theme
Live x86_64 control-flow disassembly cursor, 64-bit CPU register monitor (`RAX`–`R9`, `RIP`, `RSP`, `FLG`), libFuzzer coverage harness, ELF64 Shannon entropy map, and Z3 SMT verifier stream.

![Binary & Memory Forensics in Obsidian Cyan](docs/screenshots/binary-audit.png)

### `05 // Ultra-Low-Latency Stream Core` — Carbon Amber Theme
Throughput and microsecond HDR latency histogram, lock-free ring-buffer lanes, real-time state delta table with inline sparklines, and WAL fsync checkpoints.

![Ultra-Low-Latency Stream Core in Carbon Amber](docs/screenshots/stream-amber.png)

---

## Operation Profiles

| # | Code | Name | Description |
| :-: | :--- | :--- | :--- |
| `01` | `SYS // CLUSTER` | **Cluster & Neural Telemetry** | Compact cluster KPI ribbon, K8s workload scheduler table, 8-node GPU matrix, eBPF trace & RPC mesh |
| `02` | `NET // RECON` | **Netflow & Packet Inspector** | Live TLS 1.3 / QUIC / gRPC flow table, BGP/ASN peer telemetry, 16-byte Hex/ASCII payload inspector & XDP feed |
| `03` | `DEV // BUILD` | **Build & Static Verification** | 6-stage LLVM/Rust compilation DAG, 10 parallel worker slots, verification matrix, LTO artifacts & compiler log |
| `04` | `SEC // AUDIT` | **Binary & Memory Forensics** | x86_64 disassembly trace, live 64-bit register monitor, libFuzzer harness, ELF64 entropy & Z3 SMT log |
| `05` | `OPS // STREAM` | **Ultra-Low-Latency Stream Core** | HDR microsecond latency histogram, 8 lock-free ring buffers, state-delta matrix & WAL consensus stream |
| `06` | `AUTO // OPS` | **Autopilot Multi-Workspace** | Rotates automatically across profiles `01`–`05` every 45 seconds |
| `07` | `AUTO // SHIFT` | **Full-Shift 10m Rotation** | Runs `01` → `02` → `03` → `04` → `05` → `06` for **10 minutes each** (wall-clock) and loops continuously back to `01` |

---

## Requirements

- **OS**: Linux (uses Linux `termios` / `TIOCGWINSZ` syscalls)
- **Go**: Go 1.21+ (tested with Go 1.27)
- **Terminal**: Any modern UTF-8 terminal with 24-bit TrueColor support (e.g., Ghostty, Kitty, Alacritty, WezTerm, iTerm2, Windows Terminal, VS Code Terminal, tmux)

---

## Installation & Usage

Clone the repository and build the standalone binary:

```bash
git clone https://github.com/nmxmak/phantom.git
cd phantom
go build -o phantom .
```

Launch directly into the Main Menu:

```bash
./phantom
```

Or start with a specific color palette (`obsidian`, `matrix`, `frost`, `amber`):

```bash
./phantom --theme matrix
./phantom --theme frost
./phantom --theme amber
```

---

## Controls & Keybindings

### Main Menu

| Key | Action |
| :--- | :--- |
| `↑` / `↓` or `k` / `j` | Select an operation profile (live manifest updates on the right) |
| `Enter` / `Space` | Launch the selected profile |
| `1` – `7` | Direct-launch profile `01` through `07` |
| `T` | Cycle through all 4 color themes |
| `ESC` / `Q` / `Ctrl+C` | Exit cleanly and restore terminal state |

### Inside a Profile

| Key | Action |
| :--- | :--- |
| `ESC` | Immediately return to the Main Menu |
| `T` | Cycle color theme live (`Obsidian Cyan` → `Matrix Phosphor` → `Frost Mono` → `Carbon Amber`) |
| `H` | Toggle stealth mode (hide/show the bottom hint bar) |
| `Space` | Pause / resume simulation (and rotation timer) |
| `[` / `]` | Adjust simulation pace (`CALM` / `NORMAL` / `CRUNCH`) |
| `N` | Skip to the next workspace immediately (in `06` and `07` rotation modes) |
| `Ctrl+C` | Exit the application cleanly |

---

## Development & Testing

Run static analysis and the full test suite (including race detection, keyboard ESC disambiguation, canvas bounds, theme checks, and a simulated 60-minute full-shift cycle test):

```bash
go vet ./...
go test -v -race ./...
```

---

## Project Structure

```text
.
├── main.go                     # Event loop, signal handling (SIGWINCH), hotkeys & app state
├── phantom_test.go             # Unit, bounds, input & 60-min rotation tests
├── internal/
│   ├── term/                   # Linux raw TTY syscalls & ESC/arrow input decoder
│   ├── theme/                  # 24-bit TrueColor palettes & RGB interpolation
│   ├── ui/                     # Double-buffered diff Canvas & TUI widgets
│   ├── menu/                   # Command Deck main menu & specification manifest
│   └── modes/                  # All 7 operational profiles (Cluster, Netflow, Build, Audit, Stream, Autopilot, Full-Shift)
└── docs/screenshots/           # Terminal screenshots
```
