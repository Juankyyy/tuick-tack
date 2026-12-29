<div align="center">

<img src="assets/banner.png" width="740" alt="Tuick-Tack">

**Your countdown, in the terminal, in the tray and on the taskbar.**

Presets, free-form durations, seven ambient backgrounds, a sound pack with volume, and full-screen pixel-art confetti. Windows 10/11.

[![Latest release](https://img.shields.io/github/v/release/Juankyyy/tuick-tack?style=flat-square&color=2ea043)](https://github.com/Juankyyy/tuick-tack/releases/latest)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-2ea043?style=flat-square)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-0078D6?style=flat-square)](https://github.com/Juankyyy/tuick-tack/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/dl/)

[Download](#download) · [Features](#features) · [Controls](#controls) · [Tray](#tray) · [Configuration](#configuration) · [Architecture](#architecture) · [Development](#development)

</div>

![Tuick-Tack idle screen with 12:30 typed, the 5 min preset selected and the key hints](assets/screenshot.png)

## Download

[**Download the latest release**](https://github.com/Juankyyy/tuick-tack/releases/latest). Windows has two ways to use the same app:

- **Windows installer (recommended):** run `tuick-tack-setup.exe`. It installs for your user in
  `Documents\tuick-tack`, adds a Start Menu shortcut and registers an uninstaller in
  Windows Settings. No administrator rights.
  Select **Add the tuicktack command to your user PATH** to run `tuicktack` from any
  folder in PowerShell or Command Prompt. Close and reopen your terminal after setup;
  `tuicktack` opens the TUI in the current terminal, or focuses it if it's already open,
  and `tuicktack 5m` starts a countdown directly (see [Quick countdown](#quick-countdown)).
- **Windows portable:** run `tuick-tack.exe` directly. A single file, no installer and no
  dependencies.

Both Windows copies share `%APPDATA%\tuick-tack\config.json`, so presets, theme, background, sound and volume
carry over if you switch between them. If an older Tuick-Tack is running, quit it from the tray
before running the setup for the first time. Windows 10 or 11, 64-bit. The build is
unsigned, so SmartScreen may warn on first launch. Check the download against `SHA256SUMS.txt`:

```powershell
Get-FileHash .\tuick-tack.exe -Algorithm SHA256
Get-FileHash .\tuick-tack-setup.exe -Algorithm SHA256
```

On first launch the TUI starts a hidden daemon and connects to it. Close the TUI and the
countdown, the sound and the tray icon keep running.

## macOS (experimental, frozen)

The macOS port is frozen and not part of the normal release flow. There is no current macOS
release: `v0.3.2` was a one-off dev preview. The **macOS** GitHub Actions workflow stays in the
repository for a manual build, but it no longer runs on push and Windows releases do not include
macOS assets. Dispatch it by hand only when a macOS build or release is explicitly requested.

When a build is made, the workflow produces a universal `tuick-tack-macos-universal.zip` (Apple
silicon and Intel, macOS 13+) that contains `Tuick-Tack.app` and a `README.txt`; dispatching it
with a tag attaches the zip, with its `.sha256`, to an existing GitHub release. The notes below
describe the frozen port; Windows is the supported platform.

The build is ad-hoc signed and not notarized, so Gatekeeper blocks the first launch. After
unzipping, right-click `Tuick-Tack.app` and choose **Open**, or remove the quarantine flag:

```bash
xattr -dr com.apple.quarantine Tuick-Tack.app
```

Move it to `~/Applications` (recommended, no admin) or `/Applications`, and keep it in a
stable location: the login item points at the app. Settings and statistics live in
`~/Library/Application Support/tuick-tack`, cache and logs in
`~/Library/Caches/tuick-tack`, and the optional login item in
`~/Library/LaunchAgents/com.juankyyy.tuick-tack.plist`. The app stays in the menu bar, not in
the Dock; click the icon and choose **Open Tuick-Tack** to start the TUI. **Start at login** toggles the
LaunchAgent. The TUI can check the release and download the new universal zip; it verifies the
SHA-256, reveals the file in Finder and leaves the current app running, so quit the menu bar
app, unzip it and replace `Tuick-Tack.app`. There is no installer and no silent self-update.

| Platform note | Windows | macOS |
|---|---|---|
| TUI, daemon, presets, themes, backgrounds, sounds, statistics | Yes | Yes |
| Menu | System tray (left click opens the TUI) | Menu bar (the click opens the menu; **Open Tuick-Tack** starts the TUI) |
| Autostart | `HKCU\...\Run` | LaunchAgent |
| Installer | Inno Setup, per user | None; move the `.app` |
| Update | Setup or portable `.exe` | Universal zip, revealed in Finder |
| Signing | Unsigned (SmartScreen) | Ad-hoc (Gatekeeper on manual downloads) |

The frozen port receives no new features or fixes. A future macOS release would need its own
validation and QA, and would be announced separately from the Windows releases.

## Features

| Feature | What you get |
|---|---|
| **Presets** | 5, 10 and 15 minutes out of the box. Create, edit and delete your own. |
| **Free-form durations** | `25`, `12:30`, `90s`, `1h30m`, `1:02:03` — from one second to 24 hours. |
| **Full control** | Pause, resume, stop, add or subtract a minute, and restart. |
| **Always running** | The daemon owns the timer, so closing the TUI never stops a countdown. |
| **Tray** | Start a preset, pause, resume, stop, dismiss a finished countdown, or open the TUI from the Windows system tray. |
| **Mini timer** | Keep the countdown on the Windows taskbar or alongside the rustyfiles Dock, with smooth repositioning as Dock panels open, automatic monitor switching, and a separate theme. Configure it in **Settings → Mini timer**. |
| **Statistics** | `s` opens four panels with a shared 7-day, 30-day, 90-day or all-time period: focus and completion at a glance, a navigable focus calendar, a preset ranking and the retained session history. |
| **At zero** | The selected sound at the chosen volume, an alert tray icon, and full-screen pixel-art confetti. On Windows the timer returns to idle within 30 seconds. |
| **Sound pack** | Eight original sounds (Chime, Marimba, Digital, Deep, Pulse, Coin, Wave and Blip), loudness-matched so switching sounds does not change how loud the alert feels; 0–100% volume in 5% steps, with preview and mute. |
| **Thirteen themes** | Catppuccin Mocha (default), Tokyo Night, Dracula, Material Palenight, Gruvbox, Nord, Everforest, Kanagawa, Rose Pine, Osaka Jade, Ristretto, Matte Black and Vantablack. Preview them in **Settings → Theme**. |
| **Four backgrounds** | Aurora Veil, Stars, Rain and Acrylic / Solid. The daemon remembers your choice from **Settings → Background**. |
| **Acrylic / Solid** | Shows as Acrylic when the current Windows Terminal profile supports it, or Solid otherwise. Press `n` for optional black reading bands, or use **Settings → Appearance → Advanced → Readable bands**. |
| **Single instance** | Running the executable again focuses the open TUI; it never duplicates the daemon. |
| **Quick countdown** | `tuicktack 5m` starts a countdown from any terminal: open the TUI in the current tab or run it in the background. Press `c` for **Settings** to choose; the default is **Open TUI**. |
| **Installer (Windows)** | Per-user install in `Documents\tuick-tack`, Start Menu shortcut, uninstaller; no admin. |
| **Portable** | One executable, no installer, no admin, no cgo. |
| **In-app updates** | Check with `u`; installs with the setup or downloads the portable `.exe`. |
| **Version in the header** | The running TUI version follows the wordmark in a quiet tone. |

## Controls

| Context | Keys |
|---|---|
| Idle | Type a duration directly (for example, `25m`); `Backspace` deletes; `Enter` or click the start hint to start it |
| On the main screen | `c` or click **[c] Settings**; `s` statistics; `u` check/install update; `h` help; `q` close |
| Help | `h`, `Esc`, `Backspace` or `Enter` closes Help |
| Idle | `←` `→` select a preset; `Enter` starts it when the duration field is empty; click a preset to start it directly; `p` manages presets |
| Running / Paused | `Space` pause/resume; `←` `→` move between the buttons; `Enter` press the focused button; `Esc` ask to stop; `+` / `-` ±1 min |
| Finished | `r` restart; `Enter` / `Esc` close the celebration (it also closes itself after 10 s) |
| Statistics | `←` `→`, `Tab` or `1`–`4` switch section; `t` changes the shared period. In Activity, use `[`/`]` or click to select a day (`{`/`}` skip a week); in Presets, use `↑`/`↓`. `Enter` opens the selection’s sessions. In Sessions, `f` filters by outcome and `[`/`]` turn pages. Use `PgUp`, `PgDn`, `Home`, `End` or the wheel to scroll; `Esc` goes back or closes, and `s` closes directly. |
| Themes panel | `↑` `↓` preview; `PgUp` `PgDn` `Home` `End` or the wheel move; `Enter` apply; `Esc` cancel |
| Sound panel | `↑` `↓` select the sound; `←` `→` volume ±5%; `Space` preview; `m` mute; `Esc` close and stop the preview |
| Settings | `↑` `↓` move; `←` `→` change a value; `Enter` or click to change a value or open a panel; `Esc` or **Back** returns from a panel; `Esc` or `c` closes Settings |
| Presets panel | `↑` `↓` move; `Tab` actions; `←` `→` choose an action; `Enter` start or run; `a` add; `e` edit; `d` delete; `r` restore defaults; `Esc` close |
| Form | `Tab` next field; `Enter` save; `Esc` cancel |
| Update dialog | `Tab` switches setup/portable; `←` `→` actions; `↑` `↓` `PgUp` `PgDn` `Home` `End` or the wheel scroll the release notes; `Enter` run; `g` GitHub; `Esc` later |
| Any screen | `Shift+Q` closes the TUI and the daemon (tray and mini timer included); `q` closes only the TUI. While typing a preset name, `Shift+Q` types `Q` |

In the app, key hints use the `[key] action` format, for example `[Space] pause`.
`Backspace` also does what `Esc` does. In the duration input and preset form, it
deletes one character at a time and acts like `Esc` once the focused field is empty.
In **Settings → Mini timer**, theme changes apply automatically as you use the
arrow keys or click the arrows. Closing the panel keeps the selected theme.

Duration formats: `25` = 25 minutes · `12:30` = 12 min 30 s · `90s` · `1h30m` · `1:02:03`.
The accepted range is one second to 24 hours.

> In idle, `h`, `s` and `m` add a unit when the duration input accepts one (`1h`, `90s`, `25m`).
> Otherwise, `h` opens Help, `s` opens Statistics and `m` toggles the sound.
> `q` leaves the daemon running; use `Shift+Q` to close the TUI and the daemon together.

**Settings** is grouped into General, Appearance, Alerts and Taskbar, with extra spacing
between groups when the terminal height allows (the shortest 48×22 and 48×23 windows keep a
compact layout) and aligned labels and values. General has Quick countdown and Start with
Windows; Appearance has Theme, Background and Advanced (Readable bands and Reduce motion);
Alerts has Sound and Completion notifications; Taskbar has the
Windows mini timer and tray tooltip. Settings and Advanced widen with the terminal up to
72 columns. The footer explains the selected setting and shows the keys that apply to it.
When they fit, the shortcuts share a line with the clickable `[Esc] Close` or `[Esc] Back`.
A `›` after a value marks a subpanel; `Esc` or **Back** returns to
the same row. Disabled settings show why they are unavailable when selected.

On the main screen you can also use `t` (theme picker, idle only), `v`
(sound panel), `w` (mini timer panel), `b` (cycle backgrounds), `n` (readable bands), `m`
(mute), or `M` (toggle mini timer). The same shortcuts are listed in Help (`h`).

- **General → Start with Windows** starts the daemon at sign-in without opening a terminal.
- **Alerts → Completion notifications** shows a silent Windows toast when the countdown
  finishes and the TUI is closed or out of focus. It defaults to Off and works with Sound muted.
- **Appearance → Advanced → Readable bands** can be changed with any background and
  remembers On/Off. It only takes effect with Acrylic (labeled Solid when the current
  terminal profile does not support blur); other backgrounds show that condition in the footer.
- **Appearance → Advanced → Reduce motion** keeps the selected background still and disables
  flashes and confetti. The countdown, progress and completion sound still work as usual.

## Quick countdown

With the installer's `tuicktack` command on your PATH, pass a duration to start a countdown
without opening the app first:

```powershell
tuicktack 5m
tuicktack 1h30m
tuicktack 12:30
```

It uses the same duration formats as the TUI input (`25`, `12:30`, `90s`, `1h30m`,
`1:02:03`, from one second to 24 hours). An invalid duration or extra argument prints an
error without starting the daemon or opening the TUI.

- **Open TUI** (default): starts the countdown, then opens the TUI in the same terminal tab,
  or focuses the TUI if one is already open.
- **Run in background:** starts the countdown, prints a confirmation and returns to the
  prompt. The tray, sound and mini timer keep working with their current settings.

Choose the mode in the TUI with `c` to open **Settings** and toggle **Quick countdown**.
The choice is saved in `quick_countdown` (`open_tui` or `background`) and applies only to terminal
commands that include a duration; `tuicktack` without arguments still opens the TUI.

Both modes refuse to replace a countdown that is already running or paused: the command
reports that the active countdown was left unchanged and exits with an error.

## Tray

On Windows, left click opens the TUI, or brings the open one to the front. Right click opens the menu.

When Windows Terminal is your default terminal, **Open Tuick-Tack** starts the TUI in a new Windows Terminal window with your default profile. Opening `tuick-tack.exe` or the Start Menu shortcut directly does the same (a brief window may appear first). When launched from a shell, Tuick-Tack stays in that tab and uses its profile. The app only reads profiles; it never writes `settings.json` or changes your terminal colors. If Windows Terminal is not the default, new windows use a normal console.

The right-click menu and preset submenu use Catppuccin Mocha with rounded corners and a
subtle border. Windows uses its standard menu in High Contrast or when a screen reader is
detected; hold `Shift` while right-clicking to open the standard menu at any time.
`Esc` or `Backspace` returns from a submenu or closes the main menu. During a running or paused
countdown, the menu header shows the session name, if set, and the remaining time. The tray
icon tooltip also shows the countdown status. The controls depend on the countdown state:

| Countdown | Controls |
|---|---|
| Ready | **Start** |
| Running | **Pause**, **Stop** |
| Paused | **Resume**, **Stop** |
| Finished | **Start**, **Dismiss** |

**Start** lists saved presets and is hidden when there are none. **Open Tuick-Tack** and
**Quit** are always available. Use **Settings** in the TUI for sound, volume, startup and
Mini timer, and press `u` to check for updates.

Under **Settings → Taskbar → Tray tooltip**, choose **None** for the short Windows tooltip
(the default), **Compact** for monospaced time and status in one line, or **Detailed** for the
TUI's block clock, a gradient progress bar with quarter marks, total duration and estimated end time. Both
custom styles shrink to one `Ready` line when idle. The end time appears only while the
countdown is running. Your choice is saved and applies without restarting.

The tray owns the timer. Closing the TUI leaves the countdown and the selected sound alive,
and **Quit** stops everything and closes any open TUI. A daemon restart loses the active
countdown; persistence is future work. On Windows, 30 seconds after a countdown reaches zero,
the daemon returns to idle even if the TUI is closed. The tray shows the play icon and
reopening the TUI shows the start screen. **Dismiss** in the tray or TUI clears the finished
state sooner.

## Mini timer

Windows can draw a small countdown over the free left area of the taskbar. It shows only the
remaining time (or `DONE!` when the countdown ends) in the same pixel font as the TUI and a
progress bar, using the active theme.
Open **Settings → Mini timer** (or press `w`). These preferences are saved by the daemon:

- **Enabled** starts on. `Shift+M` and **Hide mini timer** in the widget's
  context menu control the same switch.
- **Display** defaults to **Automatic**. The widget prefers the primary monitor and moves to
  an available secondary taskbar if the primary slot is blocked. It returns when that slot
  is available again. It fades out on the old screen before fading in on the new one,
  following Windows' animation setting. Choose **Primary only** to keep it on the primary monitor.
- **Show over fullscreen** is off by default. Turning it on lets the widget try to stay on
  top in borderless fullscreen; Windows may prevent it in exclusive fullscreen. A normal
  maximized window leaves the widget where it is if the taskbar is still available.
- **Background** defaults to **Solid**. Choose **Acrylic** for a rounded, neutral Windows
  backdrop. The clock, progress bar and border still use the selected theme; hovering
  highlights only the border. Acrylic requires Windows 11 22H2 or later and Windows
  transparency effects. Windows 10 and high contrast use a solid background. The blur
  is visible on the widget.
- **Theme** defaults to **Follow TUI**. Use `←` / `→` or the clickable arrows to
  change it immediately; the sample countdown shows the widget's proportions.
  If the running daemon is older and cannot confirm changes, restart it with
  the current version to enable this row.

The widget appears while a countdown is running, paused or finished. When it opens or
closes it fades over about 160 ms while sliding a few pixels vertically, and it respects
Windows' animation setting (with animation effects off it appears and disappears instantly).
When the countdown finishes, the `DONE!` screen stays for ten seconds and then the widget
hides itself, matching the TUI celebration's auto-close; starting another timer brings it
back. As it reaches zero, the widget glows and a one-shot, two-wave confetti burst falls
from the bar over the word. It hides in idle, while the TUI has focus, or when no eligible
taskbar is available. An auto-hidden taskbar is eligible when revealed under the pointer.
Left click opens or focuses the TUI; right click offers Open, Pause/Resume, Stop and
**Hide mini timer**. Hovering over the widget turns the pointer into a hand and fades the
border and panel into the theme accent over about 160 ms, without activating the window. It
uses horizontal taskbars, including secondary taskbars when enabled in Windows Settings.
It cannot be dragged and may cover a Widgets button in the same slot. macOS has no overlay;
its menu bar already shows the remaining time.

## Configuration

The paths below are for Windows. The frozen macOS port keeps its own data under `~/Library`;
see `SPEC.md` §8.

- **Presets, theme and sound settings:** `%APPDATA%\tuick-tack\config.json`.
- **Session history for the Statistics tab:** `%APPDATA%\tuick-tack\history.jsonl`.
- **Logs, sound cache and update downloads:** `%LOCALAPPDATA%\tuick-tack\` (`sounds\`, `logs\`, `updates\`).
- **Installed copy (Windows):** `Documents\tuick-tack` when you use the installer; the uninstaller lives
  in the same folder and in Windows Settings. Uninstalling keeps your config and logs.
- **Portable copy:** wherever you saved `tuick-tack.exe`.
- **Autostart:** only if you enable it — `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`,
  value `TuickTack`, pointing to `tuick-tack.exe --daemon --hidden`. No admin rights.
- **Notification identity (Windows):** `HKCU\Software\Classes\AppUserModelId\Juankyyy.TuickTack`
  (`DisplayName=Tuick-Tack`), registered the first time a Windows toast is shown. It is not app
  state; no admin rights.

```json
{
  "version": 18,
  "theme": "catppuccin",
  "background": "aurora_veil",
  "aurora_veil_style": "free_ends",
  "readable_text": false,
  "tray_tooltip": "none",
  "quick_countdown": "open_tui",
  "reduce_motion": false,
  "completion_notifications": false,
  "mini_timer": true,
  "mini_timer_background": "solid",
  "sound": true,
  "sound_name": "digital",
  "volume": 80,
  "presets": [
    { "id": "p5",  "label": "5 min",  "seconds": 300 },
    { "id": "p10", "label": "10 min", "seconds": 600 },
    { "id": "p15", "label": "15 min", "seconds": 900 }
  ]
}
```

The daemon is the only writer and writes atomically. A corrupt config is backed up as
`config.bad-<timestamp>.json` and replaced with defaults. Older configs are migrated to version 18:
version 1 gets Digital at 80%; versions 2 and 3 keep their sound and volume; versions 1–4
start with the original Aurora background; versions 1–6
enable the mini timer. The original themes migrate to the library: Midnight becomes Catppuccin,
Ember becomes Ristretto and Mono becomes Vantablack. Version 9 preserves the existing
`mini_timer` switch and adds optional
`mini_timer_primary_only`, `mini_timer_fullscreen` and `mini_timer_theme` preferences. Version 10
adds `quick_countdown` (`open_tui` by default, or `background` for terminal duration commands).
Version 11 adds `reduce_motion` and `completion_notifications`, both off by default.
Version 12 drops the old terminal size and position fields. The terminal decides where and
at what size it opens, and the TUI adapts when you resize it. Version 13 adds
`mini_timer_background`, preserving the original `solid` background by default. Version 14
migrates old `tinted_acrylic` preferences to `acrylic` for the Mini timer. Version 15 defaults
to the native tray tooltip. Version 16 replaces the TUI's `none` with `acrylic` and leaves
reading bands off until enabled. Version 17 adds the Aurora Veil style, defaulting to Free Ends.
Version 18 replaces retired backgrounds with Aurora Veil,
preserving the selected veil style and other preferences.

`readable_text` defaults to `false` and controls the black reading bands used by `acrylic`; `n`
toggles it. `quick_countdown` defaults to `open_tui` and is changed only through the daemon's
**Settings** panel (`c` in the TUI) or its configuration command.

`background` is `aurora_veil` (the default), `stars`, `rain` or `acrylic`. Press `b` in the TUI to cycle;
the daemon stores the choice and every open TUI picks it up. **Aurora Veil** has a soft halo and
two folds that bend and twist, with deeper bends in standby. Its halo widens and narrows with
the folds, and irregular gusts, delayed bends and quiet spells vary the motion. These gestures
are gentler during a countdown. A subtle ripple
crosses it when a countdown starts; it eases to a stop on pause and resumes from there. At the
finish, it makes one last turn and stays open in place. **Reduce motion** keeps the veil still.
Aurora Veil retains the original dust field.

With **Aurora Veil** selected, press `Enter` on **Settings → Background** to open **Style**.
Use the arrows to preview **Free Ends** (default), **Lower Echo**, **Side Embrace**, **Diagonal
Drift**, or **Classic**, then apply your choice. The daemon remembers it even if you switch backgrounds.

`t` opens the theme picker: moving the cursor previews the palette across the whole TUI, `Enter`
applies it and `Esc` restores the current one. The palettes are recreated from Catppuccin, Tokyo
Night, Dracula and Material Palenight, plus the Omarchy lineup: Gruvbox, Nord, Everforest,
Kanagawa, Rose Pine, Osaka Jade, Ristretto, Matte Black and Vantablack. Their muted, accent2
and danger tones are tuned so panels stay readable at AA contrast. The selection is saved by the
daemon and survives restarts.

**Acrylic** reveals the blur of the current Windows Terminal profile when **Enable acrylic
material** is on and **Background opacity** is below 100% in that profile's **Appearance**
settings. No extra profile is required. The TUI detects acrylic from Windows Terminal's
`settings.json`; appearance supplied only by profile extensions may not be detected. When
acrylic isn't detected, the same preference uses the theme's solid background and appears as
**Solid** in Settings and when cycling backgrounds. Panels, buttons and the progress bar keep
their own backgrounds.

Black reading bands are off by default. The main view quietly shows `[n] Enable readable bands`
when the status row is free. Press `n` to toggle them; the daemon remembers the choice.
The countdown, progress bar, chips, buttons and modals never get a band. On an acrylic
profile, the TUI uses the terminal's reported background color to adapt the text and countdown
to light backgrounds.

The daemon appends one line per finished countdown to `history.jsonl` (local time, planned and
real elapsed time, label and outcome: completed, stopped or replaced). It keeps the newest 2000
records and trims the file atomically; an unreadable file is backed up as
`history.bad-<timestamp>.jsonl` and the history starts empty. The daemon sends period
summaries and the retained sessions over the local pipe. Statistics groups sessions by
start date and keeps column headings visible while you scroll. Actual focus time and
planned duration have separate columns. Completion is
completed divided by completed plus stopped; replaced sessions still contribute focus
time and count toward the session total. Nothing leaves the machine and there is no telemetry.

### CLI flags

```text
tuick-tack --version
tuick-tack --check-updates
tuick-tack --install-startup
tuick-tack --uninstall-startup
tuick-tack --daemon            # background daemon with a console (development)
tuick-tack --daemon --hidden   # daemon without a console (used by autostart)
tuick-tack 5m                  # start a countdown (Open TUI or background per Settings)
```

## Updates

The daemon checks the latest GitHub release once at startup and every 24 hours. When a newer
version exists, the TUI shows a moving accent-gradient `[Update available →]` after the wordmark
and its version. Clicking it, or pressing `u` once the release is known, opens the update
dialog: it shows `vCurrent → vLatest` and the action for this copy. You can install the setup
or download the portable `.exe`. The frozen macOS menu bar also gets
`Update available: vX.Y.Z`, which opens the release page.

On Windows, the dialog shows the copy you are using first, selected and marked `Installed`
(setup) or `In use` (portable). Use `Tab` to switch to the other type; if you choose it, the
dialog warns that it is not the copy you use and that your settings carry over. The horizontal
action row stays below: `install` or `download`, `github` and `later`.

When the release publishes notes, the dialog also opens a `What's new in vX` panel above the
type row: the first eight lines at 80×24 and sixteen at 120×40, with a scrollbar. Read the rest
with `↑`/`↓`, `PgUp`/`PgDn`, `Home`/`End` or the mouse wheel; on Windows `Tab` keeps switching
the copy without losing the scroll position. Releases without notes keep the shorter dialog.

- **Install update:** downloads `tuick-tack-setup.exe`, verifies it and runs the same
  per-user installer silently. The app closes, updates the copy in `Documents\tuick-tack`
  and reopens. If a countdown is running or paused, the TUI warns that the countdown will be
  lost before it continues.
- **Download portable:** downloads the new `tuick-tack.exe` into Downloads as
  `tuick-tack-vX.Y.Z.exe`, verifies it and leaves the current app running. Use it when you
  prefer the portable copy.
- **macOS (frozen port):** the dialog has one `download` action for `tuick-tack-macos-universal.zip`; the
  daemon verifies it, saves it in Downloads as `tuick-tack-vX.Y.Z-macos-universal.zip` and
  reveals it in Finder. Nothing is replaced automatically: quit the menu bar app, unzip the
  file and replace `Tuick-Tack.app`.

Feedback and safety:

- Nothing downloads until you confirm. The TUI shows download, verification and installation
  progress; a failed check or download keeps the old version and shows a short error.
- The daemon verifies the SHA-256 from the release asset digest or the platform checksum file
  (`SHA256SUMS.txt` on Windows; the frozen macOS port uses its own zip checksum) before it
  runs or saves anything. A mismatch is discarded.
- The installed copy closes the daemon and the TUI gracefully, runs the installer with
  `/VERYSILENT` and reopens the TUI. The portable copy writes the new `.exe` to Downloads; it
  does not restart anything. On the frozen macOS port the zip is saved to Downloads and
  revealed in Finder; the app never replaces itself.
- The installer preserves an existing `Start with Windows` setting. User data in
  `%APPDATA%\tuick-tack` is never touched by an install, update or uninstall. On the frozen
  macOS port the LaunchAgent and `~/Library/Application Support/tuick-tack` survive an app
  replacement.
- The first release with this flow must be installed manually once by people on an older
  version. From then on, the TUI can update itself.
- One anonymous HTTPS request per check to `api.github.com`, with
  `User-Agent: tuick-tack/<version>` and no other identifiers. A failed check (offline, proxy,
  rate limit) is silent and retried after six hours. Asset downloads happen only after you
  confirm.
- The automatic check runs in release builds only (`dev` builds skip it); the manual check
  works in any build. `tuick-tack --check-updates` runs one check and prints the result.
- The installer is per-user and unsigned; SmartScreen can warn when you download it. There is
  no code signing yet.

## Architecture

```text
        one code base, two processes (Windows: tuick-tack.exe)
┌────────────────────────────┐  pipe/socket  ┌────────────────────────────────────┐
│ TUI (no arguments)         │◄────JSON─────►│ daemon (--daemon)                  │
│ Bubble Tea v2              │    10 Hz      │ systray on the main thread         │
│ canvas + bigfont + fx      │               │ timer engine · IPC · config        │
│ keyboard, mouse, modals    │               │ sound · PCM gain · autostart       │
└────────────────────────────┘               └────────────────────────────────────┘
```

- The daemon is the single source of truth. The TUI renders snapshots and interpolates
  locally for smoothness; it never keeps timer truth of its own.
- Windows uses one named pipe per user and session, one daemon per session (named mutex);
  the frozen macOS port uses a `0600` Unix socket in the cache directory and `flock` locks. The
  JSON protocol is the same.
- Shared code never imports a platform API. Each platform capability has a `_windows.go` and
  a `_darwin.go` leaf (IPC, instance lock, sound, autostart, launch, notifications, install,
  update); the macOS leaves are frozen. See the reference table in `SPEC.md` §4.
- The pipe protocol is versioned. The TUI reconnects every second and disables commands
  while offline. The update messages are additive, so an older daemon or TUI still works.
- The daemon checks the latest GitHub release once a day, broadcasts it to the TUI and the
  tray, and downloads an update only when the TUI asks. The downloader verifies
  SHA-256; Windows can run the setup helper or save the portable `.exe`, and the frozen macOS
  port saves the universal zip to Downloads and reveals it in Finder.
- On finish the daemon increments `finish_seq` once, plays the selected sound at the
  configured volume and updates the tray; the TUI celebrates when it sees the new
  sequence and dismisses the finished screen on its own after ten seconds (a manual close or
  restart wins; an open modal postpones it until the modal closes).
- The daemon also records finished sessions and aggregates them for `get_stats`; the
  Statistics tab is a view over that summary and adds no timer truth of its own.

```text
cmd/tuick-tack        single entrypoint: TUI, quick countdown (DURATION), daemon (--daemon) and update helper
internal/             engine, IPC, config, daemon, tray, minitimer, TUI, stats, update, install metadata
macos/                frozen Info.plist, launcher and README for Tuick-Tack.app
installer/            Inno Setup script and branded wizard images (Windows)
assets/               sounds, icons, banner and README screenshot
tools/                sound, icon, banner and installer-image generators
winres/               executable icon and version resources (.syso, Windows)
scripts/build.ps1     portable and installer release build (Windows)
scripts/build-macos.sh frozen universal .app build and zip (manual only)
```

## Development

On Windows, development requires Windows 10/11, Go 1.26+ and PowerShell 7. CGO is disabled,
so no C compiler is needed. Building the installer also needs Inno Setup 6
(`winget install -e --id JRSoftware.InnoSetup`). The frozen macOS build needs Xcode Command Line
Tools: cgo links the menu bar through systray; `CGO_ENABLED=0` still builds the headless
fallback. Never run `go generate ./...` on macOS or in CI: it includes the Windows `.syso` and
the Inno images.

```powershell
go mod download                  # install dependencies
go run ./cmd/tuick-tack          # TUI (starts the hidden daemon)
go run ./cmd/tuick-tack --daemon # daemon in the foreground
go test ./...                    # tests
go vet ./...                     # lint
go generate ./...                # Windows only: sounds, icons, banner, .syso
```

From Windows, an optional check for the frozen macOS port (not part of CI) is:

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="darwin"; go build ./...; go vet ./...; Remove-Item Env:GOOS
```

### Build from source

```powershell
.\scripts\build.ps1                              # dev portable build into dist/
.\scripts\build.ps1 -Version v0.3.0              # release portable build
.\scripts\build.ps1 -Version v0.3.0 -Installer   # portable + setup + checksums
```

The script regenerates the assets, checks formatting, runs vet and the tests, and writes:

```text
dist/
  tuick-tack.exe
  tuick-tack-setup.exe   # with -Installer
  SHA256SUMS.txt
```

Run `dist\tuick-tack.exe` for the portable copy, or run `dist\tuick-tack-setup.exe` to
install it for the current user. Inno Setup is only needed to build the setup, not to run
the app.

### macOS build (frozen, manual)

The macOS workflow and script are kept for an occasional manual build; they do not run on push
and are not part of a Windows release. Dispatch `.github/workflows/macos.yml` by hand when a
macOS build is explicitly requested.

```bash
./scripts/build-macos.sh build -version v0.0.0 -arch arm64
./scripts/build-macos.sh package -version v0.0.0 \
  -arm64 dist/tuick-tack-darwin-arm64 -amd64 dist/tuick-tack-darwin-amd64
```

`build` compiles one architecture with cgo; `package` combines the two with `lipo`, builds
`dist/Tuick-Tack.app` from `macos/` and `assets/icon.iconset`, signs it ad-hoc and writes
`dist/tuick-tack-macos-universal.zip`, its `.sha256` and `dist/SHA256SUMS.txt`. It needs
`lipo`, `iconutil`, `codesign` and `ditto`, all part of macOS. Dispatching the workflow with a
`tag` attaches the zip and its `.sha256` to that release.

- Behavior and full design: [`SPEC.md`](SPEC.md)
- Conventions and workflow: [`AGENTS.md`](AGENTS.md)

## Troubleshooting

| Symptom | What to check |
|---|---|
| TUI cannot connect | The TUI starts the daemon itself; check `%LOCALAPPDATA%\tuick-tack\logs\tuick-tack.log`. |
| No sound | Check the system volume and output device, and confirm that **Settings → Sound** is enabled with volume above 0%. The countdown still finishes visually. |
| Tray icon missing | Windows hides new tray icons; open the overflow chevron. |
| Small window | At 22–26 rows, the seven-row countdown sits one blank row above its matching progress bar. The header fits on one row, and shortcuts sit just below the duration input and presets. Long times use a four-row clock if the seven-row version is too wide. Below 48 columns or 22 rows, the TUI switches to a plain-text compact view. |
| Presets disappeared | A corrupt config is backed up and defaults are restored. Look for `config.bad-*.json` in `%APPDATA%\tuick-tack`. |
| No update notice | Release builds check once at startup and every 24 h; `dev` builds do not. Run `tuick-tack --check-updates` and check the daemon log. |
| No Windows notification | Check **Settings > System > Notifications** for Tuick-Tack and turn off Focus Assist. |
| Update download fails | Check the daemon log in `%LOCALAPPDATA%\tuick-tack\logs\tuick-tack.log`. The old version stays installed; open the release page and retry. |
| Update setup fails | The helper logs to `%LOCALAPPDATA%\tuick-tack\logs\update.log` (the Inno log is `setup.log` next to it). The previous copy is reopened when possible. |
| Update lost a countdown | The TUI warns before restarting when a timer is running or paused; the timer lives in memory and is not restored. |
| SmartScreen warning | Expected for an unsigned executable and installer. |
| Mini timer missing | Check **Enabled** and **Display** under **Settings → Mini timer**, that a countdown is running/paused/finished and that the TUI does not have focus. **Automatic** can fall back to another display with an eligible taskbar or Dock. The native Windows taskbar must be horizontal. With rustyfiles 1.3.5, the Mini timer follows the visible Dock on any edge and needs room beside its controls. |
| Mini timer covers the Widgets button | It occupies a fixed slot on the left. Turn it off in **Settings → Mini timer** or with **Hide mini timer**; there is no drag or offset setting yet. |
| Mini timer stays hidden with auto-hide on | Expected unless the cursor is over the taskbar; the widget follows the bar so it never keeps it open. |
| Timer lost after a crash | The timer lives in memory; restart the daemon and start again. Persistence is out of scope for this release. |
| **macOS (frozen port)** | The rows below describe the frozen port, not the Windows release. |
| Gatekeeper blocks the macOS app | The build is ad-hoc signed and not notarized. Right-click `Tuick-Tack.app` > **Open**, or run `xattr -dr com.apple.quarantine Tuick-Tack.app`. |
| macOS menu bar icon missing | Check that the app is still running in Activity Monitor; macOS may hide menu bar items when space runs out. There is no Dock icon by design (`LSUIElement`). |
| No macOS notification | Allow notifications for Tuick-Tack in **System Settings > Notifications**; the menu bar still shows the update state. |
| macOS autostart stopped after moving the app | The LaunchAgent is rewritten on the next launch; keep the app in a stable location such as `~/Applications`. |
| macOS update downloaded but nothing changed | Expected: the zip is only downloaded and revealed in Finder. Quit the menu bar app, unzip it and replace `Tuick-Tack.app`; config and history stay in `~/Library`. |

## License

GPL-3.0. See [`LICENSE`](LICENSE).
