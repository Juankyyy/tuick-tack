<div align="center">

<img src="assets/banner.png" width="740" alt="Tuick-Tack">

**A focus countdown for Windows 10 and 11, in your terminal and on your taskbar.**

[![Latest release](https://img.shields.io/github/v/release/Juankyyy/tuick-tack?style=flat-square&label=Release&logo=github&logoColor=cdd6f4&labelColor=313244&color=b4befe)](https://github.com/Juankyyy/tuick-tack/releases/latest)
[![Windows 10 and 11](https://img.shields.io/badge/Windows-10%20%2F%2011-89b4fa?style=flat-square&labelColor=313244&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI%2BPHBhdGggZmlsbD0iI2NkZDZmNCIgZD0iTTAgMGgxMXYxMUgwek0xMyAwaDExdjExSDEzek0wIDEzaDExdjExSDB6TTEzIDEzaDExdjExSDEzeiIvPjwvc3ZnPg%3D%3D)](#download)
[![License: GPL-3.0](https://img.shields.io/badge/License-GPL--3.0-a6adc8?style=flat-square&logo=gnu&logoColor=cdd6f4&labelColor=313244)](LICENSE)
[![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-94e2d5?style=flat-square&logo=go&logoColor=cdd6f4&labelColor=313244)](https://go.dev/dl/)

[Download](#download) · [Features](#features) · [FAQ](#faq)

<img src="assets/readme/standby.gif" width="820" alt="Tuick-Tack in standby with the animated Aurora Veil background">

</div>

<a name="download"></a>

## ⬇️ Download

Both editions work on 64-bit Windows 10 and 11.

| Edition | What you get | Download |
| --- | --- | --- |
| **Installer (recommended)** | Adds a Start menu shortcut and can enable the `tuicktack` command. No administrator rights required. | [`tuick-tack-setup.exe`](https://github.com/Juankyyy/tuick-tack/releases/latest/download/tuick-tack-setup.exe) |
| **Portable** | Run it from any folder without installing it. | [`tuick-tack.exe`](https://github.com/Juankyyy/tuick-tack/releases/latest/download/tuick-tack.exe) |

> 💡 **Windows Terminal is recommended.** You can install and run Tuick-Tack without it.

> 🛡️ **Windows SmartScreen may show a warning** when you first open either download because the executables are unsigned.

[What’s new in the latest release →](https://github.com/Juankyyy/tuick-tack/releases/latest)

<a name="features"></a>

## ✨ Features

### ⏱️ Countdown & presets

Use the built-in 5-, 10- or 15-minute presets, or save a named preset for something you do
often, like a 25-minute focus session. For a one-off countdown, type a duration like `90s`,
`12:30` or `1h30m` and press **Enter**. You can pause for an interruption, add or take away
a minute while the timer is active, or restart the same countdown when it finishes.

<img src="assets/readme/countdown-presets.gif" width="740" alt="A custom six-minute, thirty-second countdown starts, followed by the 15-minute preset">

### ⚡ Quick countdown

Run `tuicktack 25m` from a terminal if you enabled the command during setup. By default,
the countdown opens in your current tab or brings the existing Tuick-Tack window forward.
Choose **Run in background** under **Settings → Quick countdown** if you’d rather stay at
your prompt and follow the timer from the tray. The command won’t replace a countdown
that’s already running or paused.

**Open TUI** — The countdown appears in the terminal after you run the command.

<img src="assets/readme/quick-countdown-tui.gif" width="720" alt="Running tuicktack 5m opens the terminal interface and starts the five-minute countdown">

**Run in background** — PowerShell confirms the countdown started and returns to the prompt.

<img src="assets/readme/quick-countdown-background.gif" width="560" alt="Running tuicktack 5m prints Started 5 min countdown and returns to the PowerShell prompt">

### 📌 Keep it in sight

The countdown keeps running when you close the terminal. The **Mini timer** shows
the remaining time and a progress bar on the Windows taskbar or next to the rustyfiles Dock,
so you can glance at it while working in another app.
With **Display → Automatic** and **Show over fullscreen** off, the Mini timer moves
to an available taskbar or Dock on another monitor when fullscreen covers the primary display.
On Windows 11 22H2 or later, **Settings → Mini timer → Background → Acrylic** blurs
what's behind the timer without a theme tint or a visible dark overlay.

In **Settings**, set **Taskbar → Tray tooltip** to **Detailed** to see the original duration and
estimated finish time when you hover over the tray icon. Click the icon to reopen
Tuick-Tack, or right-click it to pause, resume or stop the timer.

<table align="center">
  <tr>
    <th scope="col">Taskbar mini timer</th>
    <th scope="col">Detailed tray tooltip</th>
  </tr>
  <tr>
    <td align="center"><img src="assets/readme/mini-timer.png" width="155" alt="Mini timer showing the time remaining and a progress bar"></td>
    <td align="center"><img src="assets/readme/tray-tooltip.png" width="215" alt="Detailed tooltip showing progress, total duration and the estimated end time"></td>
  </tr>
</table>

### 🔔 Completion alerts

Preview any of the eight sounds in **Settings → Sound**, then set the volume or mute it.
If the terminal is open when time runs out, the countdown ends with pixel-art confetti.
If you’d rather get a desktop alert while you’re in another app, turn on **Completion
notifications**. The Windows notification is silent and works even if the countdown sound
is muted.

<img src="assets/readme/completion-finished.gif" width="820" alt="FINISHED! appears when the countdown ends, with falling pixel-art confetti and options to restart or close">

### 📊 Focus statistics

Press `s` from the main screen to open **Statistics**. All four views share one date range:
the last **7, 30 or 90 days**, or **all time**.

- **Overview** shows how long you focused, how many sessions you started, how many you
  finished, and your streaks.
- **Activity** shows which days and times you tend to focus. Select a day in the calendar
  to see its sessions.
- **Presets** compares how much focus time you spent on each preset. Select one to see
  the sessions behind the total.
- **Sessions** lists the time you actually spent next to the time you planned. Filter by
  outcome to find finished, stopped or replaced sessions.

<img src="assets/readme/statistics-panels.gif" width="940" alt="Tour of the four Statistics panels: Overview trends, Activity calendar, Presets ranking and Sessions outcome filters">

<details>
<summary>See the Activity calendar</summary>

<img src="assets/readme/statistics-activity.jpg" width="760" alt="Activity view showing the focus calendar and charts by start hour and weekday">

</details>

### 🎨 Make it yours

Press `c` to open **Settings** and preview any of the 13 color themes. Change the background
to **Stars**, **Rain** or **Acrylic**, or choose one of five styles for the default
**Aurora Veil** animation. Acrylic uses the blur from your Windows Terminal profile when
available and appears as **Solid** otherwise. Turn on **Reduce motion** to keep animated
backgrounds still and skip the confetti. The Mini timer can follow the terminal theme or
use its own.

<img src="assets/readme/settings.gif" width="656" alt="A tour of Settings, including the theme picker, Aurora Veil background, Advanced options and taskbar controls">

## 🪶 Lightweight by design

Tuick-Tack opens fast and uses very little CPU. With the terminal closed, it uses
just **about 30 MiB of RAM**, even during a countdown with the taskbar mini timer visible.

| Scenario | Typical CPU | Resident memory |
|---|---:|---:|
| Idle in the background | **0.04%** | **30 MiB** |
| Countdown with taskbar mini timer, terminal closed | **0.16%** | **30 MiB** |
| Countdown with Aurora Veil and Windows Terminal open | **0.60%** | **166 MiB** |

The interface was ready in **0.50 seconds** with the background timer already running.
In the last row, **58 MiB** came from Tuick-Tack and **108 MiB** from the terminal host.

*Measured on one Windows 11 PC. CPU percentages are relative to total CPU capacity,
and the TUI was unfocused when open. [See the full performance report](docs/performance.md).*

<a name="faq"></a>

## ❓ FAQ

<details>
<summary>Does the countdown keep running if I close the terminal?</summary>

Yes. Closing the terminal leaves the countdown and completion alerts running. Click
the tray icon to reopen Tuick-Tack.

</details>

<details>
<summary>Should I use the installer or the portable app?</summary>

Use the installer for a Start menu shortcut and the option to enable the `tuicktack`
command. Choose portable if you want to run the app directly from any folder.

</details>

<details>
<summary>Why can’t I see the Mini timer?</summary>

It appears during a countdown and hides while Tuick-Tack’s terminal window has focus.
If it’s still missing, check that it’s enabled in **Settings → Mini timer** and that
there’s room beside the taskbar or Dock controls.

</details>

<details>
<summary>Will I lose my presets or statistics if I switch editions?</summary>

No. The installer and portable app share the same settings, presets and session
history for your Windows user account.

</details>

## ⚙️ Under the hood

[![Windows CI](https://img.shields.io/github/actions/workflow/status/Juankyyy/tuick-tack/ci.yml?branch=main&event=push&style=flat-square&label=Windows%20CI&logo=githubactions&logoColor=cdd6f4&labelColor=313244)](https://github.com/Juankyyy/tuick-tack/actions/workflows/ci.yml?query=branch%3Amain+event%3Apush)

<details>
<summary>One executable, two processes</summary>

One process runs the terminal interface. A background process keeps the countdown,
tray and alerts working even after the terminal closes.

</details>

<details>
<summary>Local settings and history</summary>

Presets, preferences and session history are stored on your PC. Tuick-Tack requires
no account and has no telemetry.

</details>

<details>
<summary>Built for Windows</summary>

Tuick-Tack is written in Go. Bubble Tea powers the terminal interface, and Windows
integration provides the system tray, taskbar countdown and completion notifications.

</details>

## 📄 License

[GPL-3.0](LICENSE)
