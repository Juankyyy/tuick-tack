# Agent instructions

## Project

**Tuick-Tack** is a personal focus countdown app: a modern terminal UI (TUI) plus a background daemon that owns the timer, presets, sound and the tray menu. Windows 10/11 is the only supported platform. The macOS port is frozen: its code and manual workflows stay in `dev` for a possible one-off build, but it is not part of the normal CI, release or QA flow. On Windows the daemon can also draw a small remaining-time overlay over the left side of the taskbar.

- Stack: Go 1.26+ (pinned Bubble Tea v2/go-winio require it), Bubble Tea v2.1.1, Lipgloss v2.1.0, `fyne.io/systray` v1.12.2, `github.com/Microsoft/go-winio` v0.6.4, `github.com/mtunjic/winrt-toast` v1.2.0 (pure-Go WinRT toasts), `golang.org/x/sys`; the Windows build stays `CGO_ENABLED=0`. The frozen macOS leaves can still build without cgo (headless fallback) or with cgo (menu bar), but only on a manual dispatch.
- App code lives in `cmd/` and `internal/`. Platform code is split by file suffix (`_windows.go`, `_darwin.go`) and build tags; shared code never imports a platform API. The Windows leaves cover the systray, `ShellExecuteW`, WinRT toasts, named pipes, the registry, `PlaySoundW`, CreateProcess and the Windows Terminal/console window; the macOS leaves cover syscalls, the Unix socket, flock, the LaunchAgent, afplay and `open`. The macOS leaves are frozen and receive no new work.
- Platform features that cannot live in the shared layer stay in the native layer behind small, documented bridges: systray (`internal/tray`; ICO on Windows, 32 px PNG on the frozen macOS menu bar), sound (`internal/daemon/sound.go` plus `play_windows.go`/`play_darwin.go`), autostart (`autostart_windows.go` registry / `autostart_darwin.go` LaunchAgent), IPC (`internal/ipc/pipe_windows.go` / `pipe_darwin.go`), instance locks (`internal/instance`), browser, notifications (WinRT / osascript), explorer, process and window helpers, and the installer/update helper. Inno Setup 6 is a Windows-only build-time dependency; macOS needs cgo only for systray and is never built automatically.
- Current state: v1 complete on Windows. The macOS port is frozen: phases 0–5 were built and a `v0.3.2` dev preview was published, but there is no macOS release train planned for now. Windows remains the only supported target and must not change behavior. `SPEC.md` covers both platforms, with macOS marked frozen.
- Generated assets (`assets/sounds/*.wav`, `assets/icon.ico`, `assets/icon.png`, `assets/icon.iconset/*.png`, `assets/icons/*.ico`, `assets/icons/*.png`, `assets/banner.txt`, `assets/banner-compact.txt`, `assets/banner.png`, `installer/wizard-large.png`, `installer/wizard-small.png`, the `.syso` file under `cmd/`) are committed; do not hand-edit them. Regenerate with `go generate ./...` / `scripts/build.ps1`. The branding banner comes from the same 5×7 bigfont grid as the countdown and is not embedded in the executable: `banner.txt` is the 2x ASCII (118 columns) and `banner-compact.txt` the 1x version (59 columns).
- The tray states are a 7×7 pixel grid and the executable icon a 16×16 grid, drawn without antialiasing by `tools/gen-icons`; keep the ICO sizes, the 32 px PNG variants and the 2× HICON caveat from `SPEC.md` §12.

## Commands

Run from the repository root (PowerShell on Windows):

```bash
go mod download                # install dependencies
go vet ./...                   # lint
go build ./...                 # compile / typecheck
go test ./...                  # tests
go run ./cmd/tuick-tack          # TUI (console; starts the hidden daemon)
go run ./cmd/tuick-tack --daemon # daemon (console in dev; --hidden at sign-in)
go run ./cmd/tuick-tack --check-updates # one GitHub release check and exit
go fmt ./...                     # format
go generate ./...                # regenerate sounds/icons/banners, installer art and .syso resources
.\scripts\build.ps1              # vet + test + build the portable exe into dist/
.\scripts\build.ps1 -Version v1.0.0
.\scripts\build.ps1 -Version v1.0.0 -Installer # portable + Inno setup + checksums
```

Frozen macOS port (manual only; it is not part of the normal workflow):

On macOS (Xcode Command Line Tools; cgo links the menu bar):

```bash
./scripts/build-macos.sh build -version v0.0.0 -arch arm64
./scripts/build-macos.sh package -version v0.0.0 \
  -arm64 dist/tuick-tack-darwin-arm64 -amd64 dist/tuick-tack-darwin-amd64
```

From Windows, an optional sanity check for the frozen port (not in CI):

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="darwin"; go build ./...; go vet ./...; Remove-Item Env:GOOS
```

- `go generate ./...` is Windows-only: it includes the `.syso` and the Inno installer images.
  If you ever build the frozen macOS port, use `go generate ./assets` only; never run it in CI.

- Hot reload: none. Restart the TUI; the daemon can stay running and keeps the timer.
- CI: GitHub Actions, `.github/workflows/ci.yml`. `windows-latest` runs on every push
  and pull request with `go vet ./...`, `go test ./...` and `go build ./...` with
  `CGO_ENABLED=0`, and a red check blocks merges. The `darwin` job is kept for the
  frozen port and only runs on manual dispatch; when it runs it also compiles the menu
  bar with `CGO_ENABLED=1`.
  `.github/workflows/macos.yml` is manual-only: it has no push trigger. A dispatch
  builds both architectures with cgo, combines them with `lipo`, packages
  `Tuick-Tack.app` (Info.plist, wrapper, `icon.icns`, ad-hoc signature) and uploads
  the universal zip, its `.sha256` and `SHA256SUMS.txt` as an artifact. A manual run
  with a `tag` attaches the zip and its `.sha256` to that existing release; it never
  creates one. Do not add macOS back to the automatic CI or release flow.
  Never run `go generate ./...` in CI: it includes the Windows `.syso` and installer
  steps.

## Architecture

```text
cmd/
  tuick-tack/           single entrypoint: TUI (default) and daemon (--daemon)
internal/
  buildinfo/            version metadata
  config/               config + presets load/save/validate
  duration/             duration parser
  engine/               timer state machine
  protocol/             IPC message types
  ipc/                  IPC server/client (named pipe on Windows; frozen macOS Unix socket)
  stats/                session history (JSONL) and the Statistics aggregates
  daemon/               wiring, sound, autostart, launch, logging, platform leaves
  minitimer/            Windows taskbar overlay; no-op on the frozen macOS port
  update/               GitHub release check, assets, SHA-256 downloader
  updater/              Windows helper that runs the setup and reopens the TUI (frozen macOS no-op)
  install/              installed vs portable (Inno entry on Windows; frozen .app detection)
  instance/             daemon/TUI singleton locks (named mutex on Windows; frozen macOS flock)
  winproc/              process startup (CreateProcess; frozen macOS Setsid)
  wt/                   read-only Windows Terminal default profile + launch (Windows)
  termwin/              locate the console window (Windows; frozen macOS no-op)
  explorer/             reveal a download in Explorer (frozen Finder path)
  browser/              open https links (ShellExecuteW; frozen macOS open)
  notify/               native notifications (WinRT toast; frozen macOS osascript)
  tray/                 systray menu, icons, tooltip (frozen macOS menu bar; no cgo no-op)
  tui/                  Bubble Tea model/view, canvas, bigfont, theme, fx, copy, notes
installer/              Inno Setup script and branded wizard images (Windows)
macos/                  frozen Info.plist, wrapper and README for Tuick-Tack.app
assets/                 sounds/*.wav, icon.ico, icon.png, icon.iconset/, icons/, banners, screenshot
tools/                  gen-sounds, gen-icons, gen-banner, gen-installer
scripts/build.ps1       Windows release build
scripts/build-macos.sh  frozen macOS build + .app packaging (manual only)
winres/                 go-winres metadata
```

- State management: the **daemon is the single source of truth** (timer, presets, theme, background, sound selection, volume, mini timer toggle, quick countdown mode, tray). The TUI is a client; it renders snapshots and interpolates locally for smoothness. `finish_seq` dedupes celebrations. No client-side timer truth, no external state library.
- Statistics uses one shared period across Overview, Activity, Presets and Sessions. The daemon supplies aggregates and retained sessions; the TUI handles calendar selection, drill-down, filtering and pagination without reading or writing the history file.
- Local persistence: JSON config at `%APPDATA%\tuick-tack\config.json`; the daemon is the only writer; atomic writes; no DB. Session history for the Statistics tab lives next to it in `%APPDATA%\tuick-tack\history.jsonl` (append-only JSONL, cap 2000, atomic trim): it is data, not settings, and does not make config.json a second store. The Windows registry is used **only** for autostart (`HKCU\...\Run`), the per-user AUMID registration (`HKCU\Software\Classes\AppUserModelId\Juankyyy.TuickTack`, `DisplayName`), the standard Inno uninstall entry (read-only from the app; written by the setup), the read-only default-terminal delegation (`HKCU\Console\%%Startup`) used to choose the TUI window profile, and the optional `tuicktack` command's user `PATH` entry and ownership record (installer only); never for app state. Do not add SQLite or a second config store.
- Localization: all user-facing copy lives in `internal/tui/copy`; UI code reads it via `copy.T(...)`. Do not hardcode labels, tooltips, dialogs or toasts in widgets. The v1 UI is English; if Spanish is added later, its messages live in the same package.
- The clickable `[c] Settings` hint is the common entry for Quick countdown, startup, appearance, completion alerts and Mini timer. It groups General, Appearance (Theme, Background and Advanced), Alerts and Taskbar with `accent2` bold group headings and separator rules; group gaps collapse at the 48×22 and 48×23 compact heights so the footer keeps a blank row above the note and below the close button. Rows use a fixed label column, right-aligned value column and a `›` marker on the active row. Advanced opens with the same row layout and holds the Readable bands and Reduce motion switches. Readable bands defaults off, toggles with any background and only takes effect with Acrylic. Panels opened from Settings return focus to their source row. Start with Windows uses the daemon's registry-backed switch.
- Dependencies pinned for a reason keep a comment next to them; do not bump until the packages are compatible. Bubble Tea/Lipgloss v2 use the `charm.land/...` module paths and the v2 API; `systray` v1.12.2 is the Fyne fork with left/right-click callbacks and package-level menu state.
- Keep time-dependent logic testable by injecting a clock; never call `time.Now()` in domain logic that has tests. `time.Now()` belongs in `main`/wiring; tests use a fake clock. The engine relies on the monotonic reading inside `time.Time`.
- Config schema version is `18`. The v12 migration discards legacy window geometry; the terminal owns its size and position. The v13 migration gives the mini timer its original `solid` background; v14 maps the retired tinted acrylic option to `acrylic`; v15 defaults `tray_tooltip` to `none` (native Windows tooltip); v16 replaces the TUI's `none` background with `acrylic` and disables readable bands on upgrade; v17 adds `aurora_veil_style`, defaulting to `free_ends` without changing `background`; v18 replaces the retired Aurora, Fireflies, Tide and Sunset backgrounds with Aurora Veil, preserving the style. Bump the schema and add a migration before adding/changing fields; back up a corrupt config and fall back to defaults. The mini timer starts enabled, picks an available taskbar automatically, stays off fullscreen and follows the TUI theme by default. `quick_countdown` (`open_tui` by default, or `background`) controls `tuicktack DURATION` and changes only through the daemon (`set_quick_countdown` from the `c` Settings modal); `w` stays the Mini timer settings key. `reduce_motion` and `completion_notifications` default off. The Windows completion toast is silent and shown only with the TUI closed or unfocused. The theme library lives in `internal/tui/theme` (13 dark palettes); `t` opens the live-preview picker and `midnight`/`ember`/`mono` are retired aliases migrated to Catppuccin/Ristretto/Vantablack. Do not add light themes without adapting fx, readable bands and the contrast tests.
- No cgo on Windows: build with `CGO_ENABLED=0`. The frozen macOS port still builds with cgo for the real menu bar (`systray`) and without cgo for the headless fallback, but only on manual dispatch; `systray` and `go-winio` are pure Go on Windows.
- No wide runes or emoji in the TUI. Every glyph must be one terminal cell; test layouts at 80×24 and 120×40.
- Settings and Advanced use up to 72 columns with at least two columns of outer margin on each side. Their footer describes the focused row and puts its applicable shortcuts on the same line as the clickable `[Esc] Close` or `[Esc] Back` when they fit. Disabled rows stay muted and explain why they are unavailable. A trailing `›` marks a subpanel; use `Settings › …` titles when opened from Settings.
- At 22–26 rows, the main view prioritizes the seven-row clock and uses a one-line header. Idle shows adjacent duration and preset rows and makes the Enter target explicit (typed duration or the highlighted preset). The progress bar appears with a session and aligns to the hero width; Pause and Resume share the same position. Long times fall back to four rows only when the seven-row clock would exceed the content width. Below 48×22 the plain-text fallback applies.
- All TUI rendering goes through `internal/tui/canvas`; do not scatter raw ANSI outside the canvas serializer.
- Backspace shares Escape's actions in the TUI and Windows tray menu. In the countdown duration input and preset form it deletes one character when the focused field contains text and follows Escape when it is empty. On the main screen, `h` opens Help unless it can add the hours unit to a duration; `h`, `Esc`, `Backspace` and `Enter` close Help.
- `systray.Run` must run on the main goroutine; do not call systray APIs before `onReady`. The rest of its API is safe from other goroutines. The Windows menu shows only the countdown controls that apply to its state, plus Open and Quit. Sound, volume, startup and Mini timer are in TUI Settings; `u` checks for updates. The frozen macOS menu is unchanged.
- Mini timer (Windows): `internal/minitimer` owns one `WS_EX_NOACTIVATE` popup and a `runtime.LockOSThread` message loop. It chooses an eligible horizontal taskbar (primary first), detects fullscreen by monitor, and lays out the same window in the target monitor’s DPI context. The overlay polls daemon snapshot/config, hides in idle or while the TUI has focus, and shows `DONE!` and one-shot confetti at finish. Its fades respect the Windows animation setting. `w` opens the TUI Mini timer settings; `M` and the widget share the on/off switch. Theme changes apply automatically, with rapid selections serialized; the daemon remains the only config writer. The TUI draws a sample with `canvas` and the same `bigfont`. macOS compiles the no-op.
- With rustyfiles 1.3.5, the Windows Mini timer can also follow the Dock on all four screen edges. It measures visible windows per monitor and positions its existing popup beside the controls. Check all four Dock styles during a countdown, including maximizing/restoring, magnification, auto-hide, panel opening and returning to the Windows taskbar. With the primary monitor fullscreen, open Start on the secondary and check that the widget moves beside it.
- When testing Dock motion, open and close Start in quick succession. The widget follows the available slot without fading, stays clear of panels and icons, and repositions instantly with Reduce motion or Windows animation effects off.
- Quick countdown from the terminal: `tuicktack DURATION` validates with `internal/duration` before touching IPC, connects via `Ensure`, sends `start_quick` and waits for `start_quick_result` or an error. The daemon starts only from idle/finished and rejects running/paused atomically (`timer_active`, leaving state and history untouched); `busy` during updates. `open_tui` runs the TUI in the current tab or focuses the existing one (never `RelaunchTUI` for this path); `background` prints `Started <label> countdown.` and exits without touching the TUI. `tuicktack` without arguments is unchanged. The preference is `quick_countdown`, changed by `set_quick_countdown` from the TUI `c` Settings modal (not available in compact mode; `w` remains Mini timer). `start_quick_result`, `set_quick_countdown` and the `quick_countdown` config pointer are additive and do not bump `Protocol`.
- The daemon must remain fully usable with the TUI closed (tray, timer, selected sound at the configured volume).
- TUI launch: when Windows Terminal is the default terminal, the tray and a direct launch reopen the TUI in a new Windows Terminal window with the user's default profile (`internal/wt`, read-only). A shared tab keeps its profile. The `acrylic` background is labeled Acrylic when it uses the active profile's blur and Solid when it uses the theme fallback. It never requires a separate profile. If Windows Terminal is not the default, new windows fall back to a normal console. Never write to Windows Terminal's settings or set the terminal's default colors (no OSC 10/11). Direct launches pass the internal `--launch-handled` marker so the relaunch cannot loop.
- The IPC protocol is versioned. Bump the protocol version for incompatible message changes; do not silently break the TUI/daemon pair.
- `PlaySoundW` uses a WAV file path with `SND_ASYNC`; do not use `SND_MEMORY` (it does not combine with async). Volume is applied by scaling the PCM samples into a cached WAV; never change the system or wave-out device volume.
- Updates are explicit and checksum-verified: `internal/update` checks the GitHub release once at startup and every 24 h and selects the stable assets for the platform. Windows uses `tuick-tack-setup.exe`, `tuick-tack.exe` and `SHA256SUMS.txt`; the frozen macOS port uses `tuick-tack-macos-universal.zip` and its `.sha256`. Nothing downloads until the TUI asks. The Windows installed copy downloads the setup, verifies it and lets `internal/updater` run it silently after the daemon/TUI exit; the Windows portable copy downloads the new `.exe` to Downloads. On the frozen macOS port the daemon saves the universal zip to `~/Downloads`, verifies it and reveals it in Finder; `install_update` answers `unsupported`. `internal/install` reads the Inno uninstall entry on Windows and detects the `.app` bundle on the frozen macOS port. Use `u` in the TUI for a manual check; the frozen macOS menu's **Check for updates** also raises a native notification. Do not move the download into the TUI: the daemon owns network and verification.
- Truecolor is assumed; Windows Terminal is the reference terminal. `conhost` is a fallback, not a design target.

## Platform bridges and the frozen macOS port

Windows is the only supported target. The macOS leaves stay in the tree, frozen: they are not
part of the normal CI, releases or QA, and no new macOS work is accepted unless the user
explicitly asks for a macOS build. The parity table in `SPEC.md` §4 is reference only.

- Shared code never imports `golang.org/x/sys/windows`, `github.com/Microsoft/go-winio`,
  `github.com/mtunjic/winrt-toast` or `fyne.io/systray`; a manual macOS build still enforces it.
- A platform capability is declared once in the shared layer and implemented in the leaves
  (`_windows.go` and `_darwin.go`). Windows changes only need the Windows leaf; do not add
  features or fixes to the frozen macOS leaf unless a macOS build is explicitly requested.
- Do not duplicate the daemon, the TUI, the tray or the protocol for macOS and do not create a
  parallel branch. The frozen port shares the same source.
- Platform-specific user-facing copy stays in `internal/tui/copy` with platform variants; the
  Windows strings are the baseline and must not change by accident.
- macOS specifics (frozen reference; do not change unless a macOS build is explicitly requested):
  - Data goes to `~/Library/Application Support/tuick-tack` and
    `~/Library/Caches/tuick-tack`; the LaunchAgent is
    `~/Library/LaunchAgents/com.juankyyy.tuick-tack.plist`.
  - The bundle is `Tuick-Tack.app` with `LSUIElement` (menu bar, no Dock); the wrapper
    `Contents/MacOS/launcher` starts the daemon, and the real binary is `tuick-tack`.
  - cgo only links the menu bar; `CGO_ENABLED=0 GOOS=darwin go build ./...` is the headless
    fallback. The real cgo build and packaging run only on macOS or a manual workflow dispatch.
  - The macOS update is a download only: `update.InstallSupported=false`, `install_update`
    answers `unsupported`, and the daemon saves the zip, verifies it and reveals it in Finder.
- A Windows feature is finished when the Windows checks are green. macOS checks are only
  required for a macOS release explicitly requested by the user.

## Convenciones

- **Idioma**: código, comentarios, mensajes de commit y notas de release en **inglés**.
  La UI está en **inglés**; todo el copy vive en `internal/tui/copy`, nunca en los
  widgets. Documentación de trabajo (`SPEC.md`, `AGENTS.md`, `README.md`): puede estar en
  español, salvo que el usuario pida lo contrario.
- **Commits**: convencionales, en inglés, con scope (`feat(tui): …`, `fix(engine): …`,
  `docs(spec): …`, `chore`, `ci`, `refactor`, `test`). El cuerpo explica el *porqué*; el
  diff ya dice el *qué*. Sin commits `WIP` en `dev`.
- **Tests**: `_test.go` junto al paquete; table-driven; deterministas (sin `time.Sleep`);
  reloj y RNG inyectados; tests de IPC con pipes de nombre único y limpieza. Los tests de
  UI comprueban 80×24 y 120×40 y que no haya runas anchas.

## Flujo de trabajo (acordado con el usuario)

La fuente funcional es `SPEC.md`; este documento manda en el proceso.

1. **Ramas**: todo el trabajo nuevo en la rama `dev`. El repo arranca en `main`; crear
   `dev` al empezar la implementación. Hacer push a `dev` **no publica nada**. `main`
   permanece estable y **solo se toca con autorización explícita del usuario**, después de
   verificar el bloque o la funcionalidad en su máquina. El agente nunca hace merge ni push
   a `main` por iniciativa propia.
2. **Paso a paso**: espera a que el usuario pida módulos o cambios concretos; no generes
   la app entera de golpe. Al terminar, indica qué debe probar el usuario.
3. **Aviso previo**: no se hacen commits ni pushes sin avisar antes. Propón el mensaje y
   espera el OK. «Haz los commits» autoriza commit **y push a `dev`** a la vez, sin lanzar
   ninguna release: el trabajo nunca se queda solo en local.
4. **`main` y releases, solo a petición**: `main` permanece estable y el agente nunca hace
   merge ni push a `main` por iniciativa propia, ni siquiera con «Haz los commits».
   «Verifica todo lo nuevo para crear una nueva release» (o «prepara/saca una release») es
   una petición explícita: autoriza el merge/push de `dev` a `main`, el tag `vX.Y.Z` y la
   publicación en GitHub en ese mismo momento. No preguntar si la release es local o de
   GitHub: **siempre es una release de GitHub** y se crea directamente con
   `gh release create`. Si no se indica versión, se sube el patch.
5. **Versiones y notas**: no hay manifiesto de versión en el repo. `internal/buildinfo.Version`
   vale `dev` por defecto; las builds de release la fijan con `-ldflags "-X ..."`. Las notas
   van en inglés, se escriben a mano y se pasan a `gh release create` (`--notes-file`). Un
   pedido de release ya autoriza tag y release; no hace falta confirmarlo otra vez.
6. **Documentación como parte del cambio**: actualiza `SPEC.md` si cambia el comportamiento
   o la arquitectura, y `README.md` si el cambio es visible para el usuario.

## Releases

- **Artefacto**: carpeta `dist/` con `tuick-tack.exe` (portable) y `tuick-tack-setup.exe`
  (instalador por usuario en `Documentos\tuick-tack`) más `SHA256SUMS.txt`, generada por
  `scripts/build.ps1 -Version vX.Y.Z -Installer`. Sin firma; SmartScreen puede avisar.
  Mantener el portable como opción de la release; el setup es el recomendado.
- **Publicación**: siempre en GitHub, a petición del usuario y desde `main`. Tag `vX.Y.Z`
  (patch por defecto si no se indica versión); adjuntar los dos `.exe` y `SHA256SUMS.txt`.
  Las releases normales son **solo Windows**: no se despacha `macos.yml` como parte de una
  release. Notas en inglés, manuales, con el formato de las releases anteriores e indicando
  que quien venga de una versión sin actualizador debe instalar esta una vez.
- **Release macOS (solo si se pide expresamente)**: es independiente de la release Windows.
  Crear primero la release/tag, luego despachar a mano `.github/workflows/macos.yml` con
  `tag=vX.Y.Z` (el workflow nunca crea la release). Compila el commit del tag y adjunta
  `tuick-tack-macos-universal.zip` y su `.sha256`. Sin QA en una Mac, marcarla como
  experimental. No despacharla por iniciativa propia.
- **Notas en la app**: el diálogo de actualización muestra la sección `## What's new` del
  `body` de la release, desde ese encabezado hasta el siguiente `##`; mantenerla al
  principio de cada release. Si falta, la app cae al body completo. `internal/update`
  recorta el body a 16 KiB y lo envía como `notes` (campo aditivo; no sube `Protocol`).
- **Encoding de las notas**: el fichero de notas se escribe en UTF-8 (editor o
  herramienta de escritura) y se pasa tal cual a `gh release create --notes-file`;
  nunca se genera a través de un pipeline de la consola de PowerShell/cmd, porque
  con la página de códigos 850 un `—` se sube como `ÔÇö` (mojibake). Tras publicar,
  releer el body y comprobar que no queda ningún `ÔÇö`.
- **Sección Download (obligatoria)**: las notas de cada release Windows terminan con
  la tabla de descarga de v0.4.2/v0.4.3, idéntica en formato y textos; solo cambian
  el tag de las URLs (`vX.Y.Z`) y los tamaños reales de los assets de esa release
  (los `.exe` como `~X.X MB` y `SHA256SUMS.txt` en bytes exactos):
  ```md
  ## 📦 Download

  | File | Size | What it is |
  |---|---:|---|
  | [`tuick-tack-setup.exe`](https://github.com/Juankyyy/tuick-tack/releases/download/vX.Y.Z/tuick-tack-setup.exe) | ~5.8 MB | Per-user installer; recommended |
  | [`tuick-tack.exe`](https://github.com/Juankyyy/tuick-tack/releases/download/vX.Y.Z/tuick-tack.exe) | ~11.2 MB | Portable console TUI and daemon |
  | [`SHA256SUMS.txt`](https://github.com/Juankyyy/tuick-tack/releases/download/vX.Y.Z/SHA256SUMS.txt) | 170 B | SHA-256 checksums for both executables |

  Windows 10/11 x64. The build is unsigned, so SmartScreen may warn on first launch. Windows Terminal is recommended; `conhost` works as a fallback.
  ```
- **Procedimiento**: verificar `dev` (diff `main..dev`, `go vet`, `go test`, `go build`),
  actualizar `winres/winres.json` (FileVersion/ProductVersion) y regenerar el `.syso`,
  actualizar docs, merge/push a `main`, tag, compilar desde `main` con `-Installer`,
  `gh release create`. Comprobar que el setup compila con Inno Setup 6 (`ISCC.exe`). No
  despachar `macos.yml` en este procedimiento; solo se hace a mano si el usuario pide una
  release macOS.
- **Nada automático**: no hay workflow que cree releases, secrets ni artefactos firmados. La
  publicación la hace el agente a mano con `gh`; el workflow macOS solo se ejecuta a mano y
  solo adjunta el zip a una release existente. No añadir CI de release sin pedirlo.
- **Nunca** push/tag/merge a `main` por iniciativa propia; la única excepción es una
  release pedida por el usuario.

## QA manual

Los runners del CI son headless: validan compilación y tests, pero no GUI, notificaciones ni
autostart. Antes de anunciar una release Windows:

**Windows (única plataforma soportada)**

- [ ] TUI a 48×22, 80×24 y 120×40; sin runas anchas ni solapes.
- [ ] Tray: icono y tooltip por estado; clic izquierdo abre/enfoca. Clic derecho abre un menú Catppuccin Mocha con borde discreto y esquinas redondeadas (menú nativo en Alto contraste). Probar el submenú con ratón y teclado a 100/125/150 %. Start con presets en idle/finished, cabecera de estado y Pause o Resume y Stop en running/paused, Dismiss en finished. Quit cierra la TUI.
- [ ] Tray: con la TUI cerrada, a los ~30 s del fin el daemon vuelve a `idle`, el icono vuelve a play, el tooltip indica `ready` y Dismiss desaparece. Al reabrir la TUI, aparece la pantalla inicial sin repetir la celebración.
- [ ] **Settings → Taskbar → Tray tooltip**: cambiar entre None, Compact y Detailed, probar el hover y ambos clics con el icono visible y en el área de desbordamiento, y comprobar escala, Alto contraste, reinicio de Explorer y persistencia. Compact y Detailed muestran un `READY` de una línea con punto circular; Detailed usa el reloj 5×7 durante el countdown.
- [ ] `q` cierra solo la TUI; `Shift+Q` cierra la TUI y el daemon (bandeja y mini timer incluidos) desde cualquier pantalla salvo el nombre de un preset, y sin relanzar un daemon.
- [ ] Mini timer: interruptor en Settings (por defecto on, persiste) y tecla `M` en la TUI; Help muestra `[M] toggle mini timer`; widget sobre la barra con tiempo+barra en running/paused/finished y confeti de fin una vez, padding de 2 celdas (1 en barras cortas), esquinas redondeadas y sin parpadeos negros al repintar, fundido + subida de 160 ms al abrir/cerrar (respeta el ajuste de animaciones de Windows), hover con mano y borde accent con transición de 160 ms, oculto en idle y con la TUI enfocada; 100/125/150 %.
- [ ] Abrir `[c] Settings` con teclado y ratón a 48×22; recorrer las filas, cancelar una vista previa de tema, volver al ajuste de origen y dejar terminar un countdown con Sound abierto para comprobar la alarma y la celebración.
- [ ] Comprobar Start with Windows en Settings; dejar terminar una cuenta con la TUI enfocada, desenfocada y cerrada para probar el toast opcional. Con Reduce motion no hay confeti ni destellos. Redimensionar la TUI y comprobar que se adapta al terminal sin guardar la geometría.
- [ ] **Settings → Mini timer** (o `w`): probar tema propio y **Follow TUI**, sincronización del interruptor con `M` y **Hide mini timer** y cambio automático a una barra secundaria y vuelta al principal (fundido y bajada en origen, fundido y subida en destino), con escalas distintas, fullscreen, auto-hide y desconexión de una pantalla.
- [ ] **Mini timer → Background**: en Windows 11 22H2 o posterior, comprobar que **Acrylic** deja ver el fondo desenfocado sobre fondos claros, oscuros y saturados, sin oscurecimiento perceptible ni cambios en el fondo al cambiar de tema. Revisar legibilidad, las cuatro esquinas y los fundidos a 100/125/150 %, y que al pasar el ratón solo cambie el borde. Volver a **Solid** y comprobar su aspecto y hover habituales. Probar clics, cambio de monitor y fondos sólidos de fallback con alto contraste, sin transparencia o en Windows 10.
- [ ] **Settings → Background**: comprobar Aurora Veil a 48×22, 80×24 y 120×40. En espera, ambos pliegues deben doblarse y girar sin arrastrar los extremos ni competir con el reloj. Ver la ondulación suave al iniciar, la pausa y reanudación sin saltos y el último pliegue al terminar: el velo debe abrirse y quedar suspendido en su sitio. Con Reduce motion, el velo queda fijo. Comprobar que la selección se conserva al reabrir la TUI.
- [ ] **Aurora Veil**: observar durante varios segundos en espera y con la cuenta en marcha. Las ráfagas, los arrastres y las pausas naturales deben entrar y salir con suavidad; el halo debe acompañar cada giro sin destellos.
- [ ] **Aurora Veil → Style**: recorrer los cinco estilos con las flechas y el ratón, cancelar una vista previa, aplicar otra y volver a Aurora Veil tras cambiar de fondo. Confirmar que el estilo se conserva y que el reloj y los presets se leen a 48×22.
- [ ] Timer con la TUI cerrada, sonido al volumen elegido y fin una sola vez.
- [ ] Autostart on/off; `--daemon --hidden` no abre consola.
- [ ] Update: setup y portable, aviso de countdown, fallo de red y checksum incorrecto.
- [ ] Instalar, actualizar y desinstalar el setup; config e historial intactos.

**macOS (port congelado; solo si se pide una release macOS)**

No forma parte de la QA normal: el workflow `macos.yml` solo se ejecuta a mano. Si se pide una
release macOS, revisar:

- [ ] `Tuick-Tack.app` en `~/Applications` abre sin Dock y muestra el menu bar; Gatekeeper se
      resuelve con clic derecho > Open o `xattr -dr com.apple.quarantine`.
- [ ] `Open` lanza la TUI; una segunda TUI no duplica el daemon; el icono cuenta atrás y alerta.
- [ ] Sonido con `afplay`, notificación con `osascript` y autostart con LaunchAgent.
- [ ] `u` muestra una sola acción `download for macOS`, descarga y verifica el zip, lo revela en
      Finder y no intenta instalar; `install_update` responde unsupported.
- [ ] 48×22, 80×24 y 120×40; el zip es universal y `codesign --verify --deep --strict` pasa.
- [ ] Config e historial en `~/Library`; sustituir el `.app` conserva los datos.

Sin QA en una Mac, la release macOS se marca **experimental** y no anuncia paridad visual
completa.

## Antes de decir que algo está terminado

- [ ] `go vet ./...`, `go test ./...` y `go build ./...` (o `scripts/build.ps1 -Installer`) en verde.
- [ ] Pruebas de `internal/minitimer` verdes; overlay probado a 100/125/150 %, con auto-hide, fullscreen, reinicio de Explorer y la TUI enfocada.
- [ ] Opcional, solo si se toca el puerto congelado: `CGO_ENABLED=0 GOOS=darwin go build ./...` y `GOOS=darwin go vet ./...` limpios. No es requisito para Windows.
- [ ] Assets generados regenerados y commiteados; `.syso` regenerado si cambió el icono; imágenes del instalador regeneradas con `go generate ./...`.
- [ ] `SPEC.md` / `README.md` / `AGENTS.md` actualizados si cambió el comportamiento o la UI.
- [ ] La respuesta dice qué debe probar el usuario y qué quedó fuera.
- [ ] El `.exe` compila; el daemon no abre consola con `--hidden`; QA manual a 80×24 y 120×40.
- [ ] Instalador probado (instalar, actualizar, desinstalar, autostart) y actualización TUI probada en copia instalada y portable, incluido el aviso de countdown y un fallo de red/checksum.
- [ ] macOS: solo si se pidió una release macOS; zip universal verificado, `.app` abre y QA de menu bar/update/autostart; si no hay Mac, se marca experimental.
- [ ] Sin `time.Now()` en lógica de dominio; sin runas anchas en la TUI.
