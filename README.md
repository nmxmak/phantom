<p align="center">
  <img src="docs/social-preview.png" alt="Phantom — Terminal Telemetry Workbench" width="100%" />
</p>

# Phantom

**Phantom** is a zero-dependency Go terminal telemetry workbench that transforms your terminal into a calm, high-density, realistic engineering console.

Designed with the restrained visual craft of modern TUI tools (`btop`, `k9s`, `pwndbg`) rather than flashy Hollywood clichés, Phantom launches into an interactive Command Deck with **9 operational profiles** spanning Kubernetes/GPU clusters, TLS/eBPF packet inspection, LLVM/Rust compilation, binary forensics, ultra-low-latency streaming, distributed LLM training, LSM-Tree database storage, and autonomous multi-workspace rotation.

---

## Highlights (v3 Pro)

- **Zero External Dependencies (Linux & macOS)** — Built purely on the Go standard library and native `syscall` raw TTY control (`TCGETS`/`TCSETS` on Linux, `TIOCGETA`/`TIOCSETA` on macOS). Compiles in under a second into a single standalone binary.
- **Flicker-Free 24-bit TrueColor Engine** — Double-buffered cell-grid diff compositor wrapped in DEC 2026 synchronized output (`?2026h` / `?2026l`), running smoothly at 20 FPS with input-prioritized zero-lag key handling.
- **Live Host Telemetry Blending (`--live` / `L`)** — Reads real Linux `/proc/{stat,meminfo,loadavg,net/dev}` metrics (gracefully degrading on macOS) and blends actual host CPU, RAM, Load, and NIC throughput into the top status bar and live KPIs.
- **Interactive Ops Layer (`Tab`, `↑`/`↓`, `Enter`, `ESC`)** — Runs autonomously hands-free, or lets you cycle focused panes (`Tab`), highlight table rows (`↑`/`↓`), and pop open a centered hairline **Inspector Modal** (`Enter`) showing contextual Pod YAML, TLS 1.3 X.509 certificates, LLVM passes, ELF symbols, FSDP checkpoints, or `EXPLAIN ANALYZE` plans. `ESC` always closes an open modal first before returning to the Main Menu.
- **3-Stage Bottom Bar (`H`)** — Cycles seamlessly through `Hints Bar` → `Realistic tmux Status Bar` (`[prod] 0:k9s* 1:ebpf 2:llvm ... host HH:MM`) → `Hidden`.
- **Organic Micro-Anomaly → Auto-Heal Narratives** — Every 2–4 minutes, profiles experience subtle, restrained amber events (thermal pod drain & cooldown, XDP token-bucket clamp, flaky test retry → pass, grad-norm clip, LSM L0 compaction backpressure) that resolve naturally back to baseline.
- **4 Switchable Color Palettes & Auto-Saved Preferences** — Switch live with `T` (`Obsidian Cyan`, `Matrix Phosphor`, `Frost Mono`, `Carbon Amber`). Preferences automatically persist to a local `config.json` in Phantom's directory (CLI flags always take precedence).

---

## Screenshots

### Command Deck — 9 Operation Profiles (`Obsidian Cyan` · Live Host Telemetry)
Interactive profile launcher with live runtime manifest, host `/proc` CPU/RAM/Load readout, palette swatches, and viewport topology blueprints.

![Phantom Main Menu v3](docs/screenshots/main-menu.png)

### `06 // LLM Training & Inference` — `Frost Mono` Theme + `LIVE·HOST` + `tmux` Bar
Distributed 70B-FP8 FSDP2 loss and grad-norm telemetry with inline sparklines, 8-rank H100 FP8/KV-Cache matrix, FlashAttention-3 CUDA kernel profiler, real host CPU/RAM blending, and understated `tmux` bottom bar disguise.

![LLM Training & Inference in Frost Mono](docs/screenshots/ai-training-tmux.png)

### `07 // Distributed DB & LSM Storage` — `Obsidian Cyan` Theme + Interactive Inspector Modal
LSM-Tree `L0`–`L4` compaction bars, live `EXPLAIN ANALYZE` execution tree, WAL/MVCC event stream, and the `Enter`-triggered centered hairline **Inspector Modal** (`ESC` closes the modal first).

![Distributed DB & LSM Storage with Inspector Modal](docs/screenshots/db-storage-inspector.png)

### `01 // Cluster & Neural Telemetry` — `Matrix Phosphor` Theme
Kubernetes workload scheduler table, 8-node GPU CPU/VRAM matrix, eBPF kernel scheduler trace, and service mesh RPC telemetry.

![Cluster Telemetry in Matrix Phosphor](docs/screenshots/cluster-matrix.png)

### `04 // Binary & Memory Forensics` — `Obsidian Cyan` Theme
Live x86_64 control-flow disassembly cursor, 64-bit CPU register monitor (`RAX`–`R9`, `RIP`, `RSP`, `FLG`), libFuzzer coverage harness, ELF64 Shannon entropy map, and Z3 SMT verifier stream.

![Binary & Memory Forensics in Obsidian Cyan](docs/screenshots/binary-audit.png)

### `05 // Ultra-Low-Latency Stream Core` — `Carbon Amber` Theme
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
| `06` | `AI // TRAINING` | **LLM Training & Inference** | FSDP2 Loss/Grad Norm KPIs & sparklines, 8-rank H100 FP8/KV-Cache matrix, FlashAttention-3 profiler & checkpoint log |
| `07` | `DB // STORAGE` | **Distributed DB & LSM Storage** | LSM-Tree `L0`–`L4` compaction bars, Buffer Pool / MVCC telemetry, live `EXPLAIN ANALYZE` query tree & WAL stream |
| `08` | `AUTO // OPS` | **Autopilot Multi-Workspace** | Rotates automatically across profiles `01`–`07` every 45 seconds |
| `09` | `AUTO // SHIFT` | **Full-Shift 10m Rotation** | Runs `01` → `02` → `03` → `04` → `05` → `06` → `07` → `08` for **10 minutes each** (80m wall-clock cycle) and loops continuously back to `01` |

---

## Requirements

- **OS**: Linux or macOS (`darwin` arm64/amd64)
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

Start with CLI options (flags override saved `config.json` values):

```bash
./phantom --theme matrix --live
./phantom --theme frost --footer tmux
./phantom --theme amber --shift-mins 15
./phantom --config ~/.config/phantom/config.json
```

### Configuration File (`config.json`)

Changes made in-app (`T` theme, `L` live host telemetry, `H` bottom bar mode, `[`/`]` pace) are automatically saved to `config.json` in Phantom's directory (excluded from Git via `.gitignore`). If no local `config.json` exists yet, Phantom also checks `~/.config/phantom/config.json`.

Example `config.json`:

```json
{
  "theme": "obsidian",
  "live": true,
  "footer": "tmux",
  "shift_minutes": 10,
  "autopilot_seconds": 45,
  "pace": "normal"
}
```

---

## Controls & Keybindings

### Main Menu

| Key | Action |
| :--- | :--- |
| `↑` / `↓` or `k` / `j` | Select an operation profile (live manifest updates on the right) |
| `Enter` / `Space` | Launch the selected profile |
| `1` – `9` | Direct-launch profile `01` through `09` |
| `T` | Cycle through all 4 color themes |
| `L` | Toggle real host `/proc` live telemetry blending |
| `ESC` / `Q` / `Ctrl+C` | Exit cleanly and restore terminal state |

### Inside a Profile

| Key | Action |
| :--- | :--- |
| `ESC` | Close Inspector modal if open; otherwise immediately return to the Main Menu |
| `Tab` | Cycle focused panel highlight across viewport boxes |
| `↑` / `↓` or `k` / `j` | Move row selection cursor in the active profile's primary table |
| `Enter` | Open / close centered hairline **Inspector Modal** for the selected item |
| `H` | Cycle 3-stage bottom bar (`Hints` → `Realistic tmux Status Bar` → `Hidden`) |
| `L` | Toggle real host `/proc` live telemetry blending (`● LIVE·HOST`) |
| `T` | Cycle color theme live (`Obsidian Cyan` → `Matrix Phosphor` → `Frost Mono` → `Carbon Amber`) |
| `Space` | Pause / resume simulation (and rotation timer) |
| `[` / `]` | Adjust simulation pace (`CALM` / `NORMAL` / `CRUNCH`) |
| `N` | Switch to the next profile (`01`–`07` direct cycle, or skip early inside `08` / `09` rotation modes) |
| `1` – `9` | Jump directly to profile `01` through `09` without returning to the Main Menu |
| `Ctrl+C` | Exit cleanly and restore terminal state |

---

## Development & Testing

Run static analysis, race-checked tests (including ESC modal priority, 80-minute full-shift rotation, config persistence, `/proc` parsers, standalone `N` navigation, and auto-heal lifecycle), and cross-compilation checks:

```bash
go vet ./...
go test -v -race ./...
GOOS=darwin GOARCH=arm64 go build ./...
GOOS=linux GOARCH=amd64 go build -o phantom .
```

---

## Project Structure

```text
.
├── main.go                     # Event loop, CLI flags, tmux footer, hotkeys & auto-save config
├── phantom_test.go             # Unit, bounds, ESC priority, config, sysinfo & 80-min rotation tests
├── internal/
│   ├── config/                 # Local config.json persistence & XDG fallback
│   ├── sysinfo/                # Linux /proc host metrics sampler & graceful non-Linux fallback
│   ├── term/                   # Linux & macOS raw TTY syscalls & 15ms ESC/arrow input decoder
│   ├── theme/                  # 24-bit TrueColor palettes & RGB interpolation
│   ├── ui/                     # Double-buffered diff Canvas, widgets & centered Inspector modal
│   ├── menu/                   # 9-profile Command Deck main menu & live specification manifest
│   └── modes/                  # All 9 operational profiles + organic micro-anomaly auto-heal engine
└── docs/
    ├── social-preview.png      # GitHub social preview & README hero banner
    └── screenshots/            # TrueColor terminal screenshots across all 4 themes
```
