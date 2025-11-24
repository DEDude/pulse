# Pulse System TUI Dashboard Context

## Goal
Build a responsive terminal dashboard that displays live system statistics (CPU, memory, processes, disks, network, sensors) so that developers can keep a quick pulse on a workstation or server without leaving the terminal.

## Users
- Developers and operators who prefer terminal-based tooling.
- Engineers running workloads on headless Linux hosts through SSH.
- Anyone needing a lightweight alternative to graphical monitoring tools.

## Target Platforms
- Linux is the primary target.
- macOS and Windows should work when data providers support them.

## Primary Features
1. **Health summary column** with CPU load, memory usage, swap, and uptime.
2. **Process table** showing top consumers (CPU/memory), searchable and sortable.
3. **Disk I/O and filesystem utilization** panels.
4. **Network throughput** per interface with mini sparklines.
5. **Sensor readings** (temperature/fan) when available.
6. **Event log** surface (kernel messages, alerts) fed from `journalctl`/`dmesg` or OS-specific APIs.
7. Theme-aware UI with support for light/dark palettes and focus on accessibility (color blindness friendly).

## Non-Goals (Initial Release)
- Distributed/remote collection.
- Persistent historical storage (only in-memory recent samples).
- Alerting/notification integrations.

## Architecture Assumptions
- Language: Go 1.21+.
- TUI framework: [Bubble Tea](https://github.com/charmbracelet/bubbletea) with [Lip Gloss](https://github.com/charmbracelet/lipgloss) for styling and [Bubbles](https://github.com/charmbracelet/bubbles) components.
- System metrics: [gopsutil](https://github.com/shirou/gopsutil) for cross-platform stats and the `os/exec` package for shell-based fallbacks (e.g., reading `/proc` directly when richer data is required).
- Event sourcing: optional goroutine tailing `journalctl -f` (Linux) or OS-specific equivalent with graceful fallback when unavailable.
- Configuration through a simple YAML/TOML file and environment variables (CLI flags override both).
- Modular collectors communicating with the UI through channels so that data acquisition never blocks rendering.

## Update & Rendering Strategy
- Collectors push samples on their own cadence (e.g., CPU/memory every 1s, process table every 3s, disks/network every 2s).
- Bubble Tea model merges updates into application state and triggers re-render.
- Use ring buffers for sparklines and short histories (store last N samples per metric).

## Telemetry & Extensibility
- Integrate an optional HTTP endpoint exporting Prometheus metrics for remote scraping.
- Plugin interface: collectors register via an interface so future contributors can add more data sources without touching the core loop.

## Risks & Open Questions
- **Cross-platform parity:** Some stats (temps, fans) are not universally available; need feature detection.
- **Privilege requirements:** Accessing certain logs or hardware sensors may need elevated permissions.
- **Performance:** Process table updates can be expensive; consider caching and incremental diffs.
- **Terminal compatibility:** Ensure dashboard degrades gracefully on narrow terminals and over slow SSH connections.

## Next Steps
1. Finalize CLI surface (`pulse [--config file] [--theme dark]`).
2. Scaffold Go modules and integrate Bubble Tea + gopsutil.
3. Prototype collectors and stub views with mock data.
4. Establish testing strategy (unit tests for collectors, snapshot tests for rendering where feasible).
