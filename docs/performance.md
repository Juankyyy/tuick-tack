# Windows performance

Tuick-Tack's daemon in the background measured **0.04% CPU and 30 MiB
resident** while idle. During a countdown with the taskbar widget visible,
it measured **0.16% CPU and 30 MiB resident**. With the Aurora Veil TUI open
during a countdown, the daemon and TUI together used about **58 MiB resident**;
including the dedicated terminal host brought the total to **166 MiB resident
and 0.60% CPU**.

Results are for one machine and a development build of
`53fdf59c0c81f172aa7ac717edb70d2a9343c362`, with the accompanying benchmark
additions. They are not minimum system requirements.

## Test machine

- Windows 11 Pro x64, build 26300
- AMD Ryzen 5 5600GT, 6 physical cores and 12 logical processors
- 32 GiB RAM, NVIDIA GeForce RTX 5060
- Windows Terminal 1.25.3551.0, 1920×1080 display; requested 120×40 terminal
  window, with 120×29 cells observable in the startup accessibility snapshot
- Go 1.27.4 `windows/amd64`, `CGO_ENABLED=0`

The portable executable built with `-trimpath -ldflags '-s -w'` occupies
11,590,656 bytes (11.05 MiB) on disk.

## CPU and memory by process

The harness drove five-minute countdowns through the daemon's local named pipe,
sampled process counters once per second for 15 seconds, and repeated each
scenario three times after a two-second settling period. The completion test
used a one-second timer and sampled the four seconds following the daemon's
`finished` state at 200 ms intervals. The default completion sound was enabled;
native completion notifications were off and automatic update checks are
disabled in `dev` builds.

Windows Terminal stayed open and unfocused, with one Tuick-Tack tab.
The mini timer was off for the TUI scenarios. For daemon-only scenarios, the
harness verified whether the mini timer's Win32 window was visible. The host
column includes `WindowsTerminal.exe` and `OpenConsole.exe`, started for this
test. It is the cost of the dedicated host, not the incremental cost of adding
a tab to a terminal that is already open.

### CPU

CPU percentages use all 12 logical processors as the denominator (one fully
occupied logical processor is 8.33%). Typical CPU is the median of the three
interval averages. The total p95 and maximum use the individual sample intervals
and include the observed processes together. At these low loads, Windows'
per-process CPU-time granularity makes small differences noisy.

| Scenario | Daemon | TUI | Terminal host | Total | Total p95 | Total max |
|---|---:|---:|---:|---:|---:|---:|
| Daemon idle | 0.04% | — | — | 0.04% | 0.26% | 0.39% |
| Daemon running, widget off | 0.01% | — | — | 0.01% | 0.13% | 0.13% |
| Daemon running, widget visible | 0.16% | — | — | 0.16% | 0.78% | 1.04% |
| Daemon paused, widget visible | 0.10% | — | — | 0.10% | 0.52% | 0.66% |
| TUI idle, Acrylic setting | 0.03% | 0.20% | 0.04% | 0.25% | 1.05% | 1.16% |
| TUI running, Acrylic setting | 0.03% | 0.37% | 0.08% | 0.44% | 1.19% | 1.57% |
| TUI idle, Aurora Veil | 0.01% | 0.33% | 0.09% | 0.44% | 0.79% | 1.03% |
| TUI running, Aurora Veil | 0.01% | 0.48% | 0.09% | 0.60% | 1.03% | 1.20% |
| TUI paused, Aurora Veil | 0.02% | 0.23% | 0.04% | 0.30% | 0.79% | 1.05% |
| TUI celebration, Aurora Veil | 0.07% | 0.59% | 0.39% | 1.01% | 2.11% | 2.58% |
| TUI idle after celebration, Aurora Veil | 0.04% | 0.29% | 0.10% | 0.37% | 0.79% | 1.18% |

### Memory

Values are in MiB. Resident memory is the Windows working set. Private memory
is the process's private committed memory, which need not all be resident.
Typical values are medians of samples. Total resident figures sum working sets
and may count shared pages more than once.

| Scenario | Daemon resident | TUI resident | Host resident | Total resident (max) | Total private (max) |
|---|---:|---:|---:|---:|---:|
| Daemon idle | 29.9 | — | — | 29.9 (30.3) | 58.0 (58.9) |
| Daemon running, widget off | 30.0 | — | — | 30.0 (30.5) | 58.4 (58.7) |
| Daemon running, widget visible | 29.5 | — | — | 29.5 (30.5) | 58.0 (58.6) |
| Daemon paused, widget visible | 29.6 | — | — | 29.6 (30.5) | 58.0 (58.6) |
| TUI idle, Acrylic setting | 30.0 | 21.8 | 109.1 | 160.7 (161.5) | 191.3 (191.6) |
| TUI running, Acrylic setting | 30.0 | 23.0 | 108.8 | 161.5 (162.1) | 192.1 (192.7) |
| TUI idle, Aurora Veil | 29.9 | 30.7 | 108.5 | 168.0 (173.3) | 199.4 (204.4) |
| TUI running, Aurora Veil | 29.6 | 28.3 | 108.5 | 165.6 (169.6) | 197.2 (201.8) |
| TUI paused, Aurora Veil | 29.9 | 30.0 | 108.5 | 167.6 (169.5) | 198.4 (199.7) |
| TUI celebration, Aurora Veil | 30.1 | 30.5 | 109.0 | 169.6 (174.1) | 199.4 (204.2) |
| TUI idle after celebration, Aurora Veil | 30.0 | 34.1 | 108.7 | 173.2 (178.8) | 203.3 (209.6) |

During an Aurora Veil countdown, the median private commit was **57.9 MiB**
for the daemon, **63.6 MiB** for the TUI and **75.9 MiB** for the host.

### I/O, storage, and GPU

- The daemon alone had median read and write rates of **0 B/s** in idle,
  running and paused scenarios. Its Windows *Other I/O* rate was about
  0.4 KiB/s idle and 3.0 KiB/s with a running widget. These process counters
  include device and pipe operations and do not measure physical disk traffic.
- Windows Terminal received about **1.4 KiB/s** with the Acrylic setting,
  **35.5 KiB/s** with Aurora Veil and **78.0 KiB/s** during the celebration.
  These are per-process read rates, primarily console traffic. They are not
  disk reads or additional bytes written to the drive.
- The runtime fixture ended with a **116.3 KiB** cached alarm WAV, a **632 B**
  config, a **3.1 KiB** history file and an **808 B** log. The separately
  generated history with 2,000 records occupied **220.7 KiB**; real history
  size depends on the data.
- In a separate three-run GPU test, Windows Terminal's busiest WDDM engine
  (3D) averaged **0.12%** with the Acrylic setting and **0.11%** with Aurora
  Veil using the median of the 15-second intervals. It reported **34.0 MiB**
  dedicated and **3.3 MiB** shared graphics memory in both scenarios. WDDM
  exposed no per-process GPU counters for the daemon or the TUI in these
  tests. The desktop compositor's cost, including any blur or widget
  composition charged to `dwm.exe`, is outside those figures.

## Startup and local commands

These measurements were made with a new Windows Terminal window. A stopped
daemon is a cold *process* start; filesystem caches were not flushed. The
harness measured the TUI up to the first idle screen containing `READY` and
`[c] Settings`, observed through Windows UI Automation.

| Scenario | Samples | Median | p95 | Observed max |
|---|---:|---:|---:|---:|
| Hidden daemon start to IPC state | 22 | 83 ms | 103 ms | 124 ms |
| TUI start with daemon stopped | 21 | 676 ms | 713 ms | 747 ms |
| TUI start with daemon already running | 21 | 501 ms | 539 ms | 542 ms |
| `tuick-tack 5m` with background presentation | 21 | 32.1 ms | 33.5 ms | 34.6 ms |

The quick-countdown measurement includes CLI process creation, starting the
countdown in the already-running daemon, printing confirmation, and process
exit. The daemon startup measurement ends at the first valid state reply.
Percentiles are nearest rank.

## Terminal render

Median of seven runs per scenario. Each cell is the time to build one TUI view,
including ANSI serialization. The terminal host, IPC, and time between redraws
are outside this benchmark.

| Terminal size | Acrylic idle | Acrylic running | Aurora Veil idle | Aurora Veil running |
|---|---:|---:|---:|---:|
| 48×22 | 0.060 ms | 0.062 ms | 0.218 ms | 0.220 ms |
| 80×24 | 0.093 ms | 0.087 ms | 0.366 ms | 0.364 ms |
| 120×40 | 0.157 ms | 0.149 ms | 0.814 ms | 0.818 ms |

At 120×40, the original benchmarks with the default Aurora Veil background
measured 0.862 ms (0.847–0.925) idle, 0.848 ms (0.839–0.875) running, and
0.950 ms (0.926–0.999) during the celebration. They allocated about 144 KiB
per render across 9, 13, and 15 allocations, respectively. Allocation per render
is the total Go heap allocation during one operation.

The separate background-only benchmark at 120×40 measured 0.548 ms for Aurora
Veil, 0.075 ms for Stars, and 0.030 ms for Rain. Acrylic has no animated
background to draw; Windows Terminal's blur, when enabled, is outside this
benchmark.

## Statistics

Once the named-pipe client had completed the handshake, the round trip from
`get_stats` to the complete JSON line took **0.30 ms** median (**0.88 ms p95**)
with empty history, and **2.31 ms** median (**2.76 ms p95**) with 2,000 sessions.
There were 21 requests per fixture. Reply size rose from **15.6 KiB** to
**241.3 KiB**, including the newline. Fresh daemon working-set samples before
the requests were **18.9 MiB** and **21.4 MiB**, respectively; the highest samples
after replies were **21.8 MiB** and **24.1 MiB**. This measures the daemon and
pipe response independently from the TUI's render.

The history contains synthetic 25-minute sessions spread over the preceding
2,000 hours and assigned to eight presets. File loads use repeated reads,
allowing Windows to cache the file. View timings use 120×40, the default
background, and the default seven-day selection. Aggregation processes the
entire retained history; the view measurements use an existing response.

| Operation | Empty history, median (range) | 2,000 sessions, median (range) |
|---|---:|---:|
| Read and decode JSONL | 0.051 ms (0.050–0.052) | 2.458 ms (2.291–2.636) |
| Build the Statistics response | 0.058 ms (0.053–0.068) | 1.338 ms (1.249–1.547) |
| Render Overview | 0.713 ms (0.701–0.737) | 0.785 ms (0.777–0.803) |
| Render Sessions | 0.722 ms (0.703–0.738) | 0.852 ms (0.839–0.872) |

## Reproduce

Build the test executable from the repository root:

```powershell
go build -mod=readonly -trimpath -ldflags '-s -w' -o .\dist\tuick-tack-perf.exe ./cmd/tuick-tack
```

Use a Windows session without a running Tuick-Tack instance. Start the daemon
with `--daemon --hidden`; run the same executable with `--launch-handled` in a
single new Windows Terminal tab. Use isolated per-process `APPDATA` and
`LOCALAPPDATA` values for the test config, cache and history; keep the terminal
profile fixed. After selecting each scenario and waiting two seconds, collect
15 one-second intervals per repetition. Identify the two app PIDs by command
line and record the terminal and console host PIDs separately:

```powershell
# Use the PID of the process being measured.
$process = Get-Process -Id $TargetProcessId
$previousCpu = $process.TotalProcessorTime.TotalSeconds
$wall = [Diagnostics.Stopwatch]::StartNew()
1..15 | ForEach-Object {
    Start-Sleep -Seconds 1
    $process.Refresh()
    $elapsed = $wall.Elapsed.TotalSeconds
    $wall.Restart()
    $cpu = $process.TotalProcessorTime.TotalSeconds
    [pscustomobject]@{
        CPUPercent = 100 * ($cpu - $previousCpu) / $elapsed / [Environment]::ProcessorCount
        ResidentMiB = $process.WorkingSet64 / 1MB
        PrivateMiB = $process.PrivateMemorySize64 / 1MB
    }
    $previousCpu = $cpu
}
```

For a combined snapshot, sample each PID on the same tick. For I/O use deltas of
`GetProcessIoCounters`; for GPU, use WDDM's `Win32_PerfRawData_GPUPerformanceCounters_GPUEngine`
and `Win32_PerfRawData_GPUPerformanceCounters_GPUProcessMemory` counters filtered
by PID. For a timed window, divide the engine's `RunningTime` delta by its
`Timestamp_Sys100NS` delta. To reproduce the Statistics round trip, perform the
protocol `hello` exchange over the local pipe before sending `get_stats`; time
from sending the request through receiving the complete response line.

Run the microbenchmarks from the repository root:

```powershell
go test -mod=readonly -run '^$' -bench '^(BenchmarkView|BenchmarkBackdrop)' -benchmem -benchtime=1s -count=7 ./internal/tui ./internal/tui/fx
go test -mod=readonly -run '^$' -bench '^(BenchmarkViewBySize|BenchmarkStatistics)$' -benchmem -benchtime=500ms -count=7 ./internal/tui
```

Use the median of the seven `ns/op` results per benchmark. Ranges above are the
minimum and maximum run results. Go reports an average per run, so those seven
values do not give a per-operation p95.
