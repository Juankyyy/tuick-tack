# Tuick-Tack — SPEC

> **Estado:** v1 Windows + mini timer; port macOS congelado · **Fecha:** 2026-11-26
> **Plataformas:** Windows 10/11 x64 (soportada) · macOS 13+ universal (congelada, builds manuales) · **Licencia:** GPL-3.0 (repo)
> **Stack:** Go 1.26+ + Bubble Tea v2 + Lipgloss v2 + systray + go-winio (Windows) / Unix socket (macOS, congelado)
> **Repo:** `tuick-tack` (v1 Windows; port macOS congelado en `dev`; builds locales `portable`/`setup`; el zip macOS solo se genera a mano)

> **Port macOS congelado:** no forma parte del CI, las releases ni la QA normal. Las secciones
> macOS se conservan como referencia para un build manual puntual; no son criterios de
> aceptación de Windows y no se amplían sin una petición explícita.

---

## 1. Resumen

Tuick-Tack es una app de escritorio para Windows 10/11 (el port macOS está congelado) con dos caras:

1. **TUI** en la terminal (Bubble Tea) para elegir presets, escribir minutos, ver el countdown, pausar, ajustar y gestionar presets.
2. **Icono en la bandeja** (menu bar en el port macOS congelado) gestionado por un daemon en segundo plano que es dueño del temporizador, del sonido y del menú.

El countdown, el sonido y el icono siguen funcionando aunque se cierre la TUI. Al llegar a 0 suena el sonido elegido al volumen configurado y, si la TUI está abierta, se celebra con confeti a pantalla completa. Presets por defecto 5/10/15 min, presets personalizados con nombre y duración, y entrada libre de minutos.

El comando `tuicktack DURATION` (por ejemplo `tuicktack 5m`) arranca un countdown desde la terminal. Por defecto abre la TUI en la misma pestaña o enfoca la ya abierta; el ajuste **Settings → Quick countdown** (tecla `c`) puede cambiarlo a **Run in background**, que imprime la confirmación y deja el countdown en la bandeja. Ningún modo sustituye un countdown que ya esté corriendo o pausado.

En Windows, el daemon también puede dibujar un **mini timer** sobre el hueco izquierdo de una barra de tareas: tiempo restante (o `DONE!`) y barra de progreso. Por defecto prefiere la pantalla principal y cambia a otra barra disponible si se tapa. **Settings → Mini timer** (o `w`) abre sus ajustes de pantalla, fullscreen, fondo y tema. Se oculta en idle, cuando la TUI tiene el foco o a los 10 s de terminar.

Windows es la única plataforma soportada y no cambia de comportamiento. El port macOS está congelado: comparte la base de código y conserva sus bridges (bandeja, IPC, sonido, autostart y actualización), documentados en §4, pero no se compila en CI, no se publica con las releases normales y no se amplía.

## 2. Decisiones clave

| Área | Decisión |
|---|---|
| Lenguaje | Go 1.26+ (las versiones pinneadas de Bubble Tea v2 y go-winio lo requieren); `CGO_ENABLED=0` en Windows |
| Plataformas | Windows 10/11 x64 (soportada); macOS 13+ universal (congelada, build manual) sobre una sola base de código |
| TUI | `charm.land/bubbletea/v2` v2.1.1 + `charm.land/lipgloss/v2` v2.1.0 |
| Bandeja | `fyne.io/systray` v1.12.2: Go puro en Windows; cgo/Cocoa en macOS. Sin cgo en macOS, tray no-op |
| Mini timer | Overlay Win32 `WS_EX_NOACTIVATE` sobre una barra horizontal; ajustes en **Settings → Mini timer** o con `w`; control también con `M` o desde el widget; solo Windows |
| IPC | Named pipe de `github.com/Microsoft/go-winio` en Windows; Unix domain socket en macOS; mensajes JSON iguales |
| Instancia | Mutex con nombre de Win32 en Windows; `flock` en macOS |
| Autostart | Registro `HKCU\...\Run` en Windows; LaunchAgent en `~/Library/LaunchAgents` en macOS |
| Notificaciones | WinRT toast con AUMID en Windows; `osascript` en macOS |
| Instalación | Inno Setup por usuario en Windows; `.app` portable en `~/Applications` o `/Applications` en macOS |
| Actualización | Setup o `.exe` portable en Windows; zip universal + `.sha256` y sustitución manual del `.app` en macOS |
| Win32 | `golang.org/x/sys/windows` (`PlaySoundW`, mutex, registro) |
| macOS nativo | syscalls de `golang.org/x/sys/unix`, socket Unix, `afplay`, `open` y LaunchAgent (congelado) |
| Icono del .exe | `go-winres` generando un `.syso` (solo Windows) |
| Arquitectura | Un ejecutable con dos modos (TUI y daemon), una sola cuenta atrás activa |
| Idioma | UI en inglés; código, comentarios y commits en inglés; documentación en español |
| Temas | `catppuccin` (por defecto) + 12 paletas oscuras (§10); selector con preview |
| Aviso al terminar | Sonido elegible (0,55–3,4 s) con volumen 0–100 + icono de bandeja/menu bar en alerta + confeti en la TUI |
| Estadísticas | Historial local `history.jsonl` (2000 registros), agregados por período en el daemon y pantalla `s` con resumen, calendario interactivo, ranking de presets e historial filtrable |
| Comando rápido | `tuicktack DURATION` parsea con `internal/duration` y usa `start_quick`; `quick_countdown` (`open_tui` por defecto o `background`) se elige con `c` en la TUI; nunca reemplaza un timer activo |
| Toast nativo | Solo para el resultado de una comprobación manual de actualizaciones: WinRT en Windows y `osascript` en macOS (congelado, sin clic); el aviso de fin sigue siendo sonido + TUI |

Las filas macOS de esta tabla describen el port congelado; no son requisitos de la release
Windows y solo se validan en un build manual pedido expresamente.

**Por qué un ejecutable y dos procesos:** un solo archivo evita que el usuario tenga que emparejar dos binarios. Por debajo siguen siendo dos procesos porque la TUI vive en una terminal: si fuese un solo proceso, cerrar la terminal mataría el icono, el countdown y el sonido. El daemon posee el estado; la TUI es una vista/controlador que se puede abrir y cerrar. En Windows ambos modos viven en `tuick-tack.exe`: sin argumentos arranca la TUI y con `--daemon` el daemon. En el port macOS congelado el mismo binario vive dentro de `Tuick-Tack.app/Contents/MacOS/` y el wrapper `launcher` arranca el daemon al abrir el bundle.

**Por qué Go + Bubble Tea:** `systray` cubre exactamente el requisito (menú, submenús, tooltip, clic izquierdo/derecho, actualización dinámica) sin bucle de eventos propio; Bubble Tea/Lipgloss permite iterar el acabado visual rápido. Rust/ratatui se descartó por más ceremonia en la bandeja y el render.

## 3. Objetivos y no objetivos

### Objetivos

- Countdown preciso (reloj monotónico), con pausa/reanudación exactas.
- Presets 5/10/15 min editables + presets personalizados persistidos.
- Entrada libre de duraciones (`25`, `12:30`, `90s`, `1h30m`).
- Icono de bandeja con menú contextual para lanzar cualquier preset.
- Sonido de fin del pack (0.6–3.4 s) al llegar a 0.
- Celebración con confeti en la TUI al llegar a 0.
- Estilo cuidado: fondo ambiental a pantalla completa, cabecera de dos alturas, dígitos grandes con degradado y barra de progreso viva con checkpoints.
- El countdown y el sonido sobreviven al cierre de la TUI.
- La TUI, el daemon, los presets, los temas, los fondos, las estadísticas y el aviso de actualización en Windows; el port macOS congelado conserva la misma base y sus bridges.
- Mini timer opcional en Windows: tiempo restante (o `DONE!` al terminar) y barra sobre el hueco izquierdo de la barra, oculto en idle y con la TUI enfocada.
- Configuración persistente, temas, autostart opcional, build reproducible del `.exe` portable y de un setup por usuario en Windows. El `.app` universal queda como referencia congelada y solo se genera a mano.

### No objetivos v1

- Varios timers simultáneos o cola de timers.
- Persistencia del timer en curso tras reiniciar el daemon.
- Linux (la app cubre Windows; macOS está congelado).
- Mini timer nativo o embebido en la barra de tareas; es un overlay independiente y no se inyecta en Explorer.
- Toast nativo de Windows para el fin del countdown (las comprobaciones de actualizaciones sí usan uno, ver §12).
- MSIX, descarga o instalación automática sin confirmación, firma de código.
- Notarización y Developer ID en macOS, auto-reemplazo silencioso de `Tuick-Tack.app` e instalador/desinstalador tipo Inno en macOS (fuera de alcance mientras el port siga congelado).
- Hotkeys globales, integración con calendario, sync en la nube.
- UI mouse-first (el ratón funciona para chips/botones, pero el teclado manda).

## 4. Arquitectura

```
        una base de código, dos procesos
┌───────────────────────────┐  pipe /    ┌──────────────────────────────────────┐
│ TUI (sin argumentos)      │◄─socket───►│ tuick-tack --daemon                  │
│ TUI (consola)             │  JSON      │ systray (menu bar congelado)         │
│ Bubble Tea v2             │  frames    │ TimerEngine · IPC server · config    │
│ canvas + bigfont + fx     │            │ sonido · volumen · iconos · menú     │
└───────────────────────────┘            └──────────────────────────────────────┘
```

- **Ejecutable** = Windows `tuick-tack.exe`, app de consola. Sin argumentos arranca la TUI; con una duración (`tuicktack 5m`, `1h30m`, `12:30`, `90s`…) ejecuta el comando rápido; con `--daemon`, el daemon; con `--daemon --hidden`, el daemon sin consola (autostart). En macOS el binario vive en `Tuick-Tack.app/Contents/MacOS/tuick-tack`; el wrapper `launcher` arranca el daemon al abrir el bundle y la TUI se abre desde el menu bar. El mismo binario incluye el modo interno `--apply-update`, que solo usa el helper de Windows.
- **Instalador** = `tuick-tack-setup.exe`, generado con Inno Setup. Instala por usuario en `Documentos\tuick-tack`, sin admin, con acceso al menú Inicio y desinstalador. El portable sigue siendo `tuick-tack.exe`. En macOS no hay instalador: el zip contiene `Tuick-Tack.app` y se mueve a `~/Applications` o `/Applications`.
- **Daemon** = proceso `--daemon`. Es la única fuente de verdad: motor, config, sonido, bandeja/menu bar. En Windows, al arrancar desde el registro libera su consola con `--hidden`; en macOS `--hidden` se acepta como no-op y el LaunchAgent arranca el binario con `--daemon --hidden`.
- **TUI** = proceso sin argumentos. Se conecta por el pipe o el socket; si el daemon no está, lanza una copia oculta de sí mismo con `--daemon` y reintenta. En macOS el daemon escribe `open-tui.command` en `~/Library/Application Support/tuick-tack/` y lo abre con `open`, para no pedir permisos TCC de AppleScript.
- **Comando rápido (`tuicktack DURATION`)** = `cmd/tuick-tack/quick.go` parsea y valida el único argumento con `internal/duration` antes de tocar el daemon: un argumento ausente/extra muestra `usage: tuicktack DURATION…` y una duración inválida su error, ambos con salida 2 sin arrancar daemon ni TUI. Con una duración válida conecta o arranca el daemon oculto con `Ensure`, envía `start_quick {seconds, label}` y espera `start_quick_result` (o `error`). Si el modo es `background`, imprime `Started <label> countdown.` y vuelve al prompt sin abrir ni enfocar la TUI. Si es `open_tui`, ejecuta `runTUI`: adquiere el mutex de la TUI; si ya existe enfoca la ventana con `FocusTUI`, y si no, ejecuta la TUI en esta misma pestaña (no pasa por `RelaunchTUI`, que podría mover la ventana). Un timer `running`/`paused` recibe `timer_active` y se conserva intacto; un daemon actualizando responde `busy`; un daemon viejo responde `invalid_command`, que el comando muestra como «no soporta quick countdowns». La preferencia `open_tui`/`background` viaja en `quick_countdown` y solo la cambia el daemon.
- Una sola TUI por sesión. En Windows el tray enfoca la ventana abierta; en macOS una segunda TUI activa Terminal con `open -a` como best effort (sin localizar la ventana) y sale. Los comandos afectan al único timer.
- **Mini timer (Windows):** el daemon crea una sola ventana `WS_POPUP` con `WS_EX_TOOLWINDOW|WS_EX_TOPMOST|WS_EX_NOACTIVATE` sobre el hueco izquierdo de una barra de tareas. Tiene su propio hilo y message loop (`runtime.LockOSThread`), separado de `systray`; consulta snapshot/config del daemon, elige monitor según disponibilidad y preferencias, y pinta el tiempo (o `DONE!` al terminar) + barra con `canvas`/`bigfont`. No es una segunda fuente de verdad ni una integración nativa en Explorer.
- **Dock de rustyfiles 1.3.5:** el Mini timer reconoce las islas y el fondo del Dock por sus ventanas de Windows y sus regiones visibles, por pantalla. Sigue los modos de tres islas, una barra al maximizar, una barra siempre y una sola isla, en cualquiera de los cuatro bordes. Prefiere el hueco que sigue a la primera isla, busca otro hueco si ese está ocupado y, si hace falta, se coloca hacia el interior junto al Dock. En modo **Automatic**, si una app en pantalla completa bloquea el monitor principal, abrir Inicio en el secundario solo cambia el hueco disponible en ese monitor. Si no hay sitio o el Dock se oculta, se vuelve a evaluar la barra nativa y los demás monitores permitidos. El Mini timer sigue siendo una ventana independiente e interactiva; se recoloca sin reiniciar y mantiene el texto horizontal. No requiere acceso a la configuración de rustyfiles.
- **Movimiento dentro del Dock:** el sondeo visible mantiene el intervalo de 80 ms; mientras se recoloca, la ventana se desliza hacia el hueco más reciente con pasos de unos 16 ms, sin rehacer su forma en cada paso. Si un panel obstruye el trayecto, parte del punto libre más cercano con paso hacia el destino y mantiene la opacidad. Con **Reduce motion** o las animaciones de Windows desactivadas, la recolocación es inmediata.
- **IPC:** en Windows el pipe es local, por usuario y sesión: `\\.\pipe\tuick-tack-<usuario>-<sesión>`, con ACL para el usuario actual y acceso remoto denegado. En macOS es un Unix domain socket en `~/Library/Caches/tuick-tack/daemon-<uid>.sock`, con modo `0600`; si la ruta supera 100 bytes el daemon falla con un error claro (no hay fallback). Un socket huérfano se borra si el connect falla.
- **Instancia única:** mutex con nombre (`CreateMutexW`) + fallo al escuchar el pipe en Windows; `flock` sobre `daemon.lock`/`tui.lock` en `~/Library/Caches/tuick-tack` en macOS. Si ya hay daemon, el segundo proceso sale con código 0.
- Si el daemon se reinicia se pierde el timer en curso (documentado).

### Plataformas (macOS congelado)

La lógica compartida no llama a APIs de plataforma. Cada capacidad vive detrás de un bridge pequeño con una hoja `_windows.go` y otra `_darwin.go`; Windows es la única plataforma soportada. El port macOS está congelado: sus hojas `_darwin.go` se conservan para un build manual puntual, pero no se mantienen, no están en el CI normal y no son criterios de aceptación. No hay fork ni rama paralela: ambas comparten el mismo repositorio.

| Capacidad | Windows | macOS |
|---|---|---|
| TUI, daemon, motor, presets, temas, fondos, stats | Igual | Igual |
| IPC | Named pipe `go-winio`, ACL por usuario | Unix socket `0600` en `~/Library/Caches/tuick-tack/daemon-<uid>.sock` |
| Instancia única | `CreateMutexW` + pipe | `flock` de `daemon.lock`/`tui.lock` |
| Menú | Icono ICO en `systray`; clic izquierdo abre/enfoca la TUI y clic derecho abre el menú redondeado Catppuccin | Menu bar `systray` con cgo y PNG 32 px; el clic abre el menú y `Open Tuick-Tack` abre la TUI |
| Mini timer | Overlay `WS_EX_NOACTIVATE` en el hueco izquierdo de la barra; Settings, menú del widget o `M` | No hay overlay; el menu bar ya muestra el tiempo |
| Segunda TUI | Enfoca la ventana existente | Activa Terminal con `open -a` (best effort) y sale |
| Sonido | `PlaySoundW` con WAV escalado | `afplay` con el mismo WAV escalado |
| Autostart | `HKCU\...\Run`, `--daemon --hidden` | LaunchAgent `com.juankyyy.tuick-tack.plist` |
| Notificación de update | WinRT toast con AUMID; el clic abre la release | `osascript display notification`; sin clic |
| Abrir TUI | Windows Terminal o consola; `termwin` localiza la ventana para enfocarla | `.command` + `open`; activa Terminal sin localizar la ventana |
| Instalación | Inno Setup por usuario | `.app` en `~/Applications` o `/Applications` |
| Update | Setup o portable `.exe` | Zip universal + `.sha256`; descarga y Finder, sin reemplazo automático |
| Perfil de terminal | Lee el `defaultProfile` de Windows Terminal | No aplica |
| Datos | `%APPDATA%` y `%LOCALAPPDATA%` | `~/Library/Application Support` y `~/Library/Caches` |
| Iconos | ICO multi-tamaño, rejilla 7×7 | PNG 32 px, rejilla 7×7 |
| Build | `CGO_ENABLED=0`, `.syso`, Inno | cgo para systray, `lipo`, codesign ad-hoc y zip (manual) |
| Firma | Sin firma; SmartScreen puede avisar | Ad-hoc, sin notarizar; Gatekeeper avisa en descargas |
| CI | `windows-latest` en push/PR | Solo manual (`workflow_dispatch`) |

Reglas de mantenimiento:

- El código compartido nunca importa `golang.org/x/sys/windows`, `go-winio`, `winrt-toast` ni `systray`; un build manual de macOS lo impide.
- Una capacidad nueva se declara en el bridge y se implementa en las hojas soportadas. Para Windows, la hoja `_windows.go` es la única obligatoria; el port macOS congelado no recibe features nuevas.
- No se duplica el daemon, la TUI ni la bandeja para macOS. El port congelado comparte la misma base.
- La tabla de paridad es referencia del port congelado y solo se actualiza si se toca ese port. Una feature de Windows está terminada con el CI de Windows verde; macOS solo se valida si se pide una release macOS.

## 5. Ciclo de vida

> Las menciones a macOS en este ciclo describen el port congelado; el flujo normal es Windows.

1. El usuario abre la app. En Windows es `tuick-tack.exe`; en macOS abre `Tuick-Tack.app`, cuyo wrapper arranca el daemon. Si ya hay una TUI (mutex `<pipe>-tui-mutex` en Windows, `flock` en macOS), en Windows la nueva instancia enfoca la ventana existente y sale; en macOS activa Terminal con `open -a` como best effort y sale (sin localizar la ventana).
2. La TUI intenta conectar al pipe o socket. Si falla:
   - Windows: lanza una copia oculta de `tuick-tack.exe --daemon` detached con `CREATE_NO_WINDOW`.
   - macOS: lanza el binario con `--daemon --hidden` con `Setsid` y stdio a `/dev/null`; el daemon escribe su propio log y se mantiene sin terminal.
   - Reintenta durante ~3 s (100 ms entre intentos).
3. El daemon arranca: logger, config, lock, engine + servidor IPC en goroutines, `systray.Run` en el hilo principal. En macOS el LaunchAgent opcional lo arranca al iniciar sesión.
4. La TUI recibe `hello` + config y renderiza.
5. Al llegar a 0, el daemon incrementa `finish_seq`, reproduce el sonido elegido y actualiza la bandeja o el menu bar. La TUI detecta el nuevo `finish_seq` y lanza la celebración.
6. `q` cierra solo la TUI; el daemon sigue. `Shift+Q` cierra la TUI y el daemon: la TUI envía `quit_daemon`, el daemon sigue el mismo cierre que `Quit` en la bandeja/menu bar y avisa `daemon_closing` a las TUIs conectadas; la TUI sale sin reintentar (si reintentase, `Ensure` relanzaría el daemon). La excepción es el campo nombre del formulario de presets, donde `Q` se escribe. En terminales sin el protocolo de teclado kitty no se distingue `Shift+Q` de `Q` con Bloq Mayús: ambas cierran. Si el envío falla o el pipe se pierde durante el cierre, la TUI sale igualmente sin reconectar. Sin conexión viva intenta un dial corto para cerrar un daemon que responda —nunca para arrancar uno— y, si ya había un intento de conexión en curso, le pide el cierre al daemon en cuanto conecta; un timeout de 6 s garantiza que la TUI salga aunque nadie responda.
7. Al salir desde el menú: `systray.Quit()`, parar el loop, enviar `daemon_closing` a los clientes (se espera la escritura, con timeout), cerrar el pipe/socket y parar el sonido. Un cierre de systray sin `Quit` (logoff) no envía el aviso.

## 6. Motor del temporizador

Estados: `idle` → `running` ⇄ `paused` → `finished` → `idle` (dismiss/stop o plazo automático en Windows). Un nuevo start pasa directamente a `running`.

- Deadline monotónico: `deadline := time.Now().Add(duration)` (el `time.Time` de Go incluye lectura monotónica). `remaining = deadline.Sub(now)`.
- Pausa: `remaining` se guarda; `resume` fija `deadline = now + remaining`.
- Ticker de 100 ms. Al cruzar 0: estado `finished`, `finish_seq++`, se emite **una** vez.
- `adjust ±60 s`: mueve el deadline/remaining, con clamp a 0; si llega a 0, finaliza.
- `start` con un timer activo **reemplaza** el actual en la TUI (toast “replaced”) y el menú congelado de macOS. El menú de Windows solo permite iniciar presets desde `idle` o `finished`.
- `restart`: repite la última duración/etiqueta.
- `dismiss`: vuelve a idle; para el sonido.
- En Windows, el daemon devuelve `finished` a `idle` a los 30 s del fin si sigue en ese estado. Difunde `idle` a los clientes, actualiza el icono y el tooltip y deja de ofrecer **Dismiss**. Se conservan el historial y los datos del último countdown para el comando `restart`.
- Un solo timer. La UI no calcula la verdad: pinta el estado del daemon e interpola localmente entre snapshots para que la barra vaya suave.

Campos de estado:

```json
{
  "status": "running",
  "duration_ms": 300000,
  "remaining_ms": 271500,
  "label": "5 min",
  "preset_id": "p5",
  "finish_seq": 3,
  "end_at_unix_ms": 1762839120000
}
```

`end_at_unix_ms` es informativo para “ends at HH:MM”; la precisión se basa en el monotónico del daemon.

## 7. Protocolo IPC

- Transporte: named pipe de go-winio en Windows y Unix domain socket en macOS; los mensajes JSON consecutivos usan `json.Encoder`/`json.Decoder` sobre `net.Conn`. Los buffers del pipe de Windows son explícitos (64 KiB): con los tamaños por defecto una escritura puede esperar a que el cliente lea, y eso bloquearía los snapshots o el aviso final.
- Handshake: cliente `hello {protocol: 1}` ↔ servidor `hello {protocol: 1, app_version, config, update?, startup?}`. `config` incluye el fondo actual; un daemon viejo lo omite y la TUI conserva su elección local. El protocolo sigue en v1: una TUI antigua desactiva el guardado de geometría si `hello` omite `window`, y una TUI nueva ignora ese campo de un daemon antiguo.
- El servidor acepta N clientes; broadcast de estado a 10 Hz mientras corre (y en cada cambio), y config solo al cambiar.
- Errores: `{ "type": "error", "code": "...", "message": "..." }`.
- La TUI reintenta la conexión cada 1 s si se cae; muestra banner de desconexión y deshabilita comandos.
- `daemon_closing` es la excepción: la TUI sale sin reintentar y sin lanzar un daemon nuevo, porque el cierre lo pidió el usuario desde la bandeja o el menu bar.
- Los mensajes de servidor desconocidos se decodifican como `IgnoredMessage` y se ignoran, para que un mensaje aditivo no rompa un cliente viejo. Por eso `update`, `update_progress`, `daemon_closing` y `start_quick_result` no suben `Protocol`. El campo `notes` (cuerpo de la release, recortado a 16 KiB) es aditivo dentro de `update` y `update_result`: un daemon viejo no lo envía y una TUI vieja lo ignora. `install_update` y `download_portable` son comandos nuevos: un daemon viejo responde `invalid_command`, que la TUI muestra como actualización no disponible. `set_background` es aditivo: la TUI solo lo envía si el `config` del handshake trae un fondo no vacío; si no, cicla el efecto solo para esa sesión. `readable_text` es un puntero aditivo en `config` y `set_readable_text` un comando aditivo: la TUI solo lo envía si el puntero está presente; con un daemon viejo conserva el ajuste local. `quick_countdown` es un puntero aditivo en `config` y `set_quick_countdown` un comando aditivo: sin ese puntero se deshabilita solo la fila **Quick countdown** de Settings. `start_quick` tiene su propia respuesta `start_quick_result` solo para el cliente que lo pidió, y un daemon viejo contesta `invalid_command`.

Cliente → daemon:

| Comando | Campos |
|---|---|
| `start` | `seconds`, `label`, `preset_id?` |
| `start_quick` | `seconds`, `label`; inicia solo si no hay countdown `running`/`paused`, responde `start_quick_result` o `error` (`timer_active`, `busy`) al cliente que lo pide |
| `pause` / `resume` / `stop` / `dismiss` / `restart` | — |
| `adjust` | `delta_seconds` |
| `preset_add` | `label`, `seconds` |
| `preset_update` | `id`, `label`, `seconds` |
| `preset_delete` | `id` |
| `presets_restore_defaults` | — |
| `set_theme` | `name` |
| `set_background` | `name` (`aurora_veil`, `stars`, `rain`, `none`) |
| `set_aurora_veil_style` | `name` (`free_ends`, `lower_echo`, `side_embrace`, `diagonal_drift`, `classic`) |
| `set_readable_text` | `enabled` (`bool`) |
| `set_quick_countdown` | `name` (`open_tui` o `background`); guarda cómo presentan el countdown los comandos de terminal |
| `set_reduce_motion` | `enabled` (`bool`) |
| `set_completion_notifications` | `enabled` (`bool`); solo Windows |
| `set_startup` | `enabled` (`bool`); cambia el autostart de Windows |
| `set_tui_focus` | `enabled` (`bool`, foco de la terminal) y `focus_seq` (secuencia creciente por conexión) |
| `toggle_mini_timer` | `name` opcional (`primary_only` o `allow_fullscreen`); sin campo alterna Enabled; solo Windows |
| `set_mini_timer` | `mini_timer` (objeto parcial: `enabled`, `primary_only`, `allow_fullscreen`, `theme`, `background`; solo Windows) |
| `set_sound` | `enabled` |
| `set_sound_name` | `sound_name` |
| `set_volume` | `volume` |
| `preview_sound` | — |
| `stop_sound` | — (detiene únicamente la vista previa; no silencia la alarma de fin) |
| `check_update` | — |
| `install_update` | `force?` (obligatorio si hay countdown activo) |
| `download_portable` | — (en macOS descarga el zip universal y emite `update_progress` de tipo `portable`) |
| `get_state` | — |
| `get_stats` | — (pide el agregado del historial; solo responde al cliente que lo pide) |
| `quit_daemon` | — |

En macOS (port congelado) `install_update` responde `setup`/`failed`/`unsupported` y la TUI no lo ofrece; `download_portable` guarda `tuick-tack-vX.Y.Z-macos-universal.zip` en Downloads y el mensaje `done` lleva esa ruta. El resto de comandos es idéntico en las dos plataformas.

Daemon → cliente:

| Mensaje | Contenido |
|---|---|
| `hello` | `protocol`, `app_version`, `config`, `update?`, `startup?` (estado de autostart en Windows) |
| `state` | snapshot del §6 |
| `config` | `presets`, `theme`, `background`, `readable_text?`, `quick_countdown?`, `reduce_motion?`, `completion_notifications?`, `sound`, `sound_name`, `volume`, `mini_timer?` |
| `start_quick_result` | `quick_countdown` (`open_tui` o `background`); respuesta solo al cliente que envió `start_quick` cuando el countdown arrancó |
| `startup` | `enabled`; difunde el ajuste de autostart de Windows cuando cambia |
| `update` | `latest`, `url`, `setup?`, `portable?`, `notes?` |
| `update_result` | `current`, `latest?`, `url?`, `setup?`, `portable?`, `notes?`, `error?` |
| `update_progress` | `kind` (`setup`/`portable`), `phase`, `received?`, `total?`, `path?`, `error?` |
| `stats` | `daily` (371 días locales), `older_days` (días activos anteriores), `periods` (horas, días de semana y etiquetas de 7/30/90 días y todo el historial), `history` (hasta 2000 sesiones, más reciente primero), `records`, `totals`, `retained`; conserva `hourly`, `weekday`, `labels` y `recent` para clientes anteriores |
| `stats_changed` | — (invalida el historial visible tras registrar una sesión detenida o reemplazada) |
| `daemon_closing` | `reason?` (`quit`/`update`; la TUI sale sin reintentar) |
| `error` | `code`, `message` |

`notes` es el `body` de la release (Markdown UTF-8) recortado a 16 KiB. No es estado de la app: la TUI extrae su sección `What's new`, la limpia y la pinta en el diálogo; el daemon solo lo cachea y lo transporta.

En Windows, `hello.config` y los broadcasts `config` incluyen el objeto opcional `mini_timer` (`enabled`, `primary_only`, `allow_fullscreen`, `theme`, `background`). Para cambiarlo, `set_mini_timer` actualiza solo los campos enviados; `theme` vacío vuelve a sincronizarlo con la TUI. El daemon publica los cambios, incluidos los del menú del widget. Sin ese objeto, la TUI no abre el panel y mantiene el atajo `toggle_mini_timer`; si solo falta `background`, el selector de fondo se muestra como no disponible. No sube `Protocol`.

`hello.startup` publica el estado de autostart del registro. Los booleanos opcionales `reduce_motion` y `completion_notifications` llegan en `hello.config` y `config`. Son cambios aditivos: si falta una capacidad, Settings deshabilita esa fila.

`get_stats`, `stats`, sus campos nuevos y `stats_changed` son aditivos. Si el daemon no ofrece Estadísticas, la pantalla muestra un error; si solo ofrece el resumen antiguo, pide cerrar Tuick-Tack con `Shift+Q` y volver a abrirlo. El daemon responde solo al cliente que lo pidió. La TUI pide un snapshot al abrir la pantalla, reconectar o recibir `stats_changed` con la pantalla abierta. Un final cierra Estadísticas para enseñar la celebración; al reabrir, se pide el historial actualizado.


`start_quick` es atómico bajo el mismo lock que `start`/`pause`/`stop`/`update`: si el estado es `running` o `paused` rechaza con `timer_active` sin escribir estado ni historial; si el daemon está aplicando una actualización responde `busy`. Desde `idle` o `finished` inicia el countdown con el camino normal (`start` + broadcast de estado), deja el label `duration.Short(d)` sin `preset_id` y responde al solicitante con el modo guardado (o `open_tui` si faltara). Un cliente viejo ignora `start_quick_result`, y un daemon viejo rechaza `start_quick` con `invalid_command`. `quick_countdown` ausente en el `config` de un daemon viejo no rompe a la TUI nueva: oculta el ajuste y conserva su último valor local.

Validación: duración 1..86400 s; etiqueta 1..32 caracteres; máximo 16 presets; tema válido; fondo válido (`aurora_veil`, `stars`, `rain`, `none`); `quick_countdown` válido (`open_tui`, `background`); sonido válido (`chime`, `marimba`, `digital`, `deep`, `pulse`, `coin`, `wave`, `blip`); volumen 0..100. Comando inválido → error, sin cambiar estado.

## 8. Configuración y presets

Rutas (por usuario, sin admin):

| Datos | Windows | macOS |
|---|---|---|
| Config | `%APPDATA%\tuick-tack\config.json` | `~/Library/Application Support/tuick-tack/config.json` |
| Historial | `%APPDATA%\tuick-tack\history.jsonl` | `~/Library/Application Support/tuick-tack/history.jsonl` |
| Caché y logs | `%LOCALAPPDATA%\tuick-tack\` (`sounds\`, `logs\`, `updates\`) | `~/Library/Caches/tuick-tack/` (`sounds/`, `logs/`, `updates/`) |
| Autostart | `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` | `~/Library/LaunchAgents/com.juankyyy.tuick-tack.plist` |

Rutas de config e historial vía `os.UserConfigDir`/`os.UserCacheDir`; el historial es JSONL solo-añadir, escrito únicamente por el daemon.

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

- Semilla de defaults en el primer arranque; presets editables/borrables; “Restore defaults” en el gestor.
- `theme` es uno de los 13 IDs de §10; `catppuccin` es el default. `t` abre el selector con preview en vivo, `Enter` aplica y `Esc` revierte; el daemon lo guarda y lo difunde. La migración v8 traduce los tres temas retirados. No hay temas claros en esta versión.
- `background` es el fondo ambiental: `aurora_veil` (Aurora Veil, por defecto), `stars`, `rain` o `acrylic`. IPC conserva `none` como identificador de Acrylic para los clientes y daemons anteriores. `b` cicla los fondos y el daemon guarda el ajuste. En v16, el fondo `none` migra a `acrylic` y las bandas quedan apagadas; v18 sustituye `aurora`, `fireflies`, `waves` y `grid` por `aurora_veil` sin alterar el estilo guardado.
- `aurora_veil_style` guarda de forma independiente la composición de Aurora Veil. La migración a v17 agrega `free_ends` sin cambiar el fondo seleccionado. `config` incluye un puntero aditivo; la TUI omite Aurora Veil al recorrer el catálogo si el daemon conectado admite cambios de fondo pero no anuncia este campo. Si ya estaba seleccionado, aún puede previsualizarse sin guardar.
- La preferencia `acrylic` se muestra como **Acrylic** si la TUI detecta el acrílico del perfil activo, y como **Solid** si dibuja el fondo sólido del tema. Settings, el toast y las notas de bandas usan el nombre visible; ID, posición en el ciclo y persistencia son los mismos.
- `readable_text` (por defecto `false`) activa las bandas negras ajustadas al texto. Solo se dibujan con Acrylic y no cubren el contador. `n` alterna las bandas y el daemon guarda el ajuste; también se puede cambiar en **Settings → Appearance → Advanced → Readable bands**. Al estar apagadas, la vista principal muestra discretamente `[n] Enable readable bands` en la fila de estado si está libre y no hay un panel abierto.
- `quick_countdown` (por defecto `open_tui`) elige cómo presenta el countdown un comando de terminal con duración: `open_tui` abre la TUI en la misma pestaña o enfoca la existente; `background` imprime la confirmación y deja el countdown en la bandeja. Se cambia con `c` → **Settings** en la TUI, que envía `set_quick_countdown`; el daemon es el único que lo guarda y lo difunde. Un valor ausente se normaliza a `open_tui`, uno desconocido invalida la config como cualquier otro ajuste.
- `mini_timer` (por defecto `true`) activa el overlay en Windows. `mini_timer_primary_only` lo limita a la pantalla principal, `mini_timer_fullscreen` permite intentar dibujarlo sobre fullscreen (ambos por defecto `false`) y `mini_timer_theme` selecciona un tema propio (vacío sigue la TUI). `mini_timer_background` admite `solid` (por defecto) o `acrylic`. La migración a v14 convierte `tinted_acrylic` a `acrylic`. Son preferencias de presentación.
- `tray_tooltip` (Windows): `none` conserva el tooltip nativo con texto breve; `compact` muestra tiempo y estado en una línea; `detailed` añade barra, duración total y hora local de fin mientras corre. Se cambia en **Settings → Taskbar → Tray tooltip** mediante `set_tray_tooltip`; el campo de configuración de IPC es aditivo. La migración a v15 elige `none`.
- Sonido por defecto `digital`; volumen por defecto 80, rango 0..100 y pasos de 5 en la UI.
- **Settings → General → Start with Windows** controla la entrada del registro que arranca el daemon oculto al iniciar sesión; no se guarda en JSON.
- **Settings → Alerts → Completion notifications** muestra un toast silencioso solo cuando termina la cuenta y la TUI no tiene el foco. El daemon usa el último evento de foco de la conexión activa; si el terminal aún no ha reportado foco, usa la detección de ventana de Windows. Es independiente de Sound y está desactivado inicialmente.
- **Settings → Appearance → Advanced → Reduce motion** mantiene fijo el fondo, desactiva pulsos, destellos y confeti sin alterar el contador. El mini timer omite el confeti y los destellos, y sus transiciones de ventana siguen respetando el ajuste de Windows.
- Las migraciones conservan las demás preferencias y descartan los antiguos `window_width`, `window_height` y `window_position`; v1 fija `sound_name=digital` y `volume=80`; v1–v4 fijan `background=aurora_veil`; v1–v6 fijan `mini_timer=true`; v1–v7 traducen `midnight`→`catppuccin`, `ember`→`ristretto` y `mono`→`vantablack`. v9 conserva el interruptor `mini_timer` y añade los valores por defecto automático, fullscreen off y tema sincronizado. v10 añade `quick_countdown=open_tui` por defecto. v11 añade `reduce_motion=false` y `completion_notifications=false`. El daemon guarda la config migrada al arrancar.
- Escritura atómica (temporal en el mismo directorio + rename). Config corrupta: backup `config.bad-<timestamp>.json` y defaults.
- Historial de sesiones: una línea JSON por countdown terminado (`started_ms`, `planned_ms`, `elapsed_ms`, `paused_ms?`, `label`, `preset_id?`, `outcome`). `outcome` es `completed` (llega a 0, también ajustando), `stopped` (stop explícito) o `replaced` (un `start` lo sustituye). No se registra un daemon que muere con el timer vivo, igual que el timer no se restaura. Cap 2000 registros con recorte atómico e histéresis (256); las líneas inválidas se saltan y un fichero ilegible se respalda como `history.bad-<timestamp>.jsonl` y arranca vacío. **No vive en `config.json`**: es un log de datos, no ajustes versionados, y no se añade un segundo store de configuración ni una base de datos.
- El daemon es el único escritor. Para el historial guarda el inicio de pared al arrancar, acumula las pausas y suma los ajustes al planificado, de modo que el registro refleja el objetivo final y el tiempo real. El cálculo de días, horas y rachas usa la zona local y un reloj inyectable en tests.
- El daemon es el único escritor. La TUI manda comandos; el daemon guarda, actualiza el menú y hace broadcast del estado compartido.
- En Windows el registro se usa solo para autostart (`HKCU\...\Run`) y para el AUMID de las notificaciones (`HKCU\Software\Classes\AppUserModelId\Juankyyy.TuickTack`, valor `DisplayName`); nunca para estado de la app. En el port macOS congelado el autostart es un LaunchAgent que apunta al binario del `.app`; el plist se reescribe al arrancar si la app se movió.
- Etiqueta y duración visibles en el menú; el orden es el almacenado (defaults primero; los nuevos al final).
- Duraciones: parser en §9. Límite 1 s..24 h.

## 9. TUI

### Pantallas y estados

- **Idle:** cabecera `READY`, dígitos fantasma `00:00`, campo de duración, presets y atajos bajo los presets. Mientras escribes una duración válida, el reloj la previsualiza.
- **Running:** cabecera `RUNNING` con `ends at HH:MM` cuando cabe; dígitos grandes, barra, botones y atajos. Los botones (pause, +1 min, −1 min, Stop) se recorren con `←/→` y se pulsan con `Enter`; el foco empieza en pause y un clic lo sincroniza.
- **Paused:** como running en ámbar, cabecera `PAUSED` con `on hold` y barra atenuada, también sin fila meta (el botón anuncia `resume` y los atajos de controles anuncian `[Space] resume`).
- **Finished / celebración:** flash + confeti + una palabra grande al azar (`TIME'S UP!`, `DONE!`, `FINISHED!`, `TIME OUT!`, `THE END!`, `BINGO!`); la cabecera muestra `TIME'S UP!` y, si hay segunda línea, `at HH:MM`. El resumen muestra el nombre y la duración cuando son distintos. `r` ejecuta Restart y `Enter` cierra. A los 10 s del finish la TUI manda `dismiss` y vuelve a idle por sí sola; si hay un modal abierto espera a que se cierre, y un `r` o un cierre manual cancelan el plazo.
- **Gestión de presets:** lista, añadir (`a`), editar (`e`), borrar (`d` con confirmación), restore defaults (`r`), start (`Enter`), close (`Esc`). `Tab` lleva el foco a la barra de acciones; `←/→` eligen acción y `Enter` la ejecuta. Las acciones que necesitan un preset se atenúan y se saltan si la lista está vacía.
- **Sonido:** **Settings → Sound** o el atajo `v` abre el panel con on/off, lista de ocho (Chime/Marimba/Digital/Deep/Pulse/Coin/Wave/Blip, en ese orden), volumen 0–100 en pasos de 5, preview con `Space` y mute con `m`. Elegir sonido o cambiar volumen previsualiza si el sonido está activo. Cerrar el panel detiene solo la vista previa, incluso si el daemon ya la sustituyó por la alarma de fin. La hoja crece con el catálogo: su altura y las filas de volumen/hints dependen de `len(config.Sounds)`.
- **Fondos ambientales:** `b` cicla los fondos con toast y persistencia. Aurora Veil conserva las motas laterales. Acrylic deja las celdas vacías al terminal si el perfil de Windows Terminal usa acrílico con opacidad inferior al 100%; si la TUI no detecta ese perfil, pinta un fondo sólido del tema. Los paneles, controles y la sombra del contador conservan sus fondos. La app nunca fija `BackgroundColor` ni `ForegroundColor`. Sobre el acrílico del terminal, la respuesta a OSC 11 permite adaptar la tinta al fondo claro (7:1 para texto, 4.5:1 para secundario y 3:1 para grande o decorativo); sobre el fallback sólido se conserva la paleta del tema. En compacto se aplica el mismo fondo y las bandas se ajustan a cada línea. `b` se ignora mientras hay texto en el input y en modo compacto.
- **Confirmación de parada:** overlay “Stop the countdown? Enter yes · Esc no”.
- **Pie de Settings:** Settings y Advanced se ensanchan hasta 72 columnas con un margen exterior mínimo de dos por lado. La fila activa muestra una nota breve y las teclas que se aplican a ella: cambiar, alternar o abrir. El botón clicable `[Esc] Close` o `[Esc] Back` se alinea a la derecha de los atajos cuando caben juntos; si no, ocupa la línea inferior. Queda una fila vacía bajo el botón. Background con Aurora Veil indica cómo cambiar de fondo y cómo abrir el selector de estilo; las flechas `←` y `→` del valor se pueden pulsar, y el `›` final abre el selector. Los valores `Unavailable` se atenúan incluso con foco, muestran el motivo y solo anuncian la navegación. Los subpaneles abiertos desde Settings usan el título `Settings › …`. Cuando sobra una fila para el pie, un filete separa la ayuda de los ajustes.
- **Ayuda:** `h` abre el overlay "Help" desde la pantalla principal. En espera, si la duración admite una unidad, `h` escribe horas (por ejemplo, `1h30m`). `h`, `Esc`, `Backspace` o `Enter` cierran Help. El overlay tiene dos columnas agrupadas —Timer, Duration, Panels, Display y App— con las teclas en una columna fija, las acciones alineadas y las notas en gris. Panels incluye `[c] Settings` y `[s] Statistics`; cada panel muestra sus controles internos. Siguen listados los accesos directos `t`, `v`, `b`, `n`, `m` y, en Windows, `w` y `M`. `[q]` cierra solo la TUI y `[Shift+Q]` cierra la TUI y el daemon (salvo en el nombre de un preset, donde escribe `Q`). Por debajo de 80 columnas usa una variante de una columna; no hay scroll.
- **Settings:** `c` o clic en **[c] Settings** abre el panel central desde idle, running, paused y finished, a partir de 48×22, también desde la ayuda. Los grupos General, Appearance, Alerts y Taskbar van separados por una línea en blanco cuando la altura lo permite (en 48×22 y 48×23 se omite ese hueco para dejar aire al pie), con títulos en `accent2` negrita y un filete; las etiquetas de fila empiezan en una columna fija y los valores terminan en otra columna fija a la derecha, y la fila activa lleva marcador `›`, resalte y etiqueta en negrita. `↑/↓` recorren las filas, `←/→` cambian valores y `Enter`/`Space` o clic activan la fila; `Esc` o `c` cierran. **General** incluye **Quick countdown** (`Open TUI`/`Run in background` y ejemplo `tuicktack 5m`; envía `set_quick_countdown` y muestra el valor confirmado por el `config` del daemon) y, en Windows, **Start with Windows**. **Appearance** incluye **Theme**, **Background** (ciclo en ambos sentidos mediante flechas) y **Advanced**. **Advanced** abre un subpanel con el mismo aspecto y dos interruptores: **Readable bands** (editable con cualquier fondo, valor `On`/`Off`; con otro fondo la nota indica que solo surte efecto con Acrylic), **Reduce motion** (`On`/`Off`). En Advanced, `↑/↓` recorren las filas, `←/→`, `Enter`/`Space` o clic cambian el valor, y `Esc` o **Back** vuelven a Settings conservando la fila Advanced. **Alerts** abre **Sound** (sonido, volumen, mute y prueba) e incluye **Completion notifications** en Windows. **Taskbar** abre **Mini timer** en Windows. Desde los demás subpaneles, `Esc` o **Back** devuelven el foco a la fila de origen; aplicar el tema también vuelve. Los atajos directos `t` (idle), `v` y `w` abren los mismos paneles y salen directamente al contador. Los ajustes que requieren una capacidad ausente o el daemon conectado se deshabilitan individualmente; se conserva la alternativa local para fondo y bandas. Si se pierde la capacidad de mini timer con su panel abierto, se vuelve a Settings cuando se abrió desde ahí. Un nuevo final del countdown muestra la celebración y cancela las vistas previas sin pedir que se detenga el sonido de fin. En compacto no se dibuja Settings y `c` se ignora.
- **Estadísticas:** `s` abre una pantalla con navegación arriba y un período común de 7, 30, 90 días o todo el historial retenido. `t` o clic cambia el período; `←/→`, `Tab`, `1..4` o clic cambia de sección. **Overview** muestra tarjetas de tiempo real de foco, sesiones y tasa de finalización (`completed / (completed + stopped)`; las reemplazadas solo cuentan para foco y sesiones), comparación con el período anterior cuando existe una base, tendencia de todo el período y récords históricos de rachas y sesión más larga. La tendencia usa barras diarias, de tres días (90 días) o agrupadas a lo largo del historial. **Activity** muestra un calendario de hasta 53 semanas visibles con detalle al pasar el ratón; clic o `[`/`]` selecciona un día (`{`/`}` saltan una semana), y `Enter` abre sus sesiones. Los gráficos por hora de inicio y día de semana se calculan para el período seleccionado. **Presets** ordena por foco acumulado, agrupa por etiqueta histórica, muestra el promedio y la tasa de la selección, y abre sus sesiones con `Enter` o clic. **Sessions** agrupa por fecha de inicio, muestra foco real y duración prevista, filtra por resultado con `f` o clic y recorre páginas con `[`/`]` o clic. `Esc` vuelve desde una consulta de día o preset y cierra desde el resto; `s` siempre cierra. `PgUp`/`PgDn`, `Home`/`End` y la rueda desplazan el contenido. Hay estados separados de carga, historial vacío, filtros sin resultados y desconexión. Bajo 48×22 la pantalla no se dibuja; a 120×40 los gráficos y récords aprovechan las columnas. Consultar Estadísticas no interviene en el countdown ni cambia el formato de `history.jsonl`.
  En **Sessions**, los encabezados y la fecha de las primeras filas quedan visibles al desplazar la tabla. Cada fecha tiene una banda tenue; las columnas separan hora de inicio, nombre, tiempo real, planificado y resultado. A 48×22 se abrevia la cabecera y se recorta primero el nombre.
- **Desconectado:** banner “Daemon disconnected — retrying…” y comandos deshabilitados.
- **Actualización disponible:** a la derecha de la marca y su versión, en la fila de la cabecera, `[Update available →]` en degradado animado entre `accent` y `accent2` del tema (Pulse, negrita; la fase avanza ~1,4 rad/s con el tick de 10 Hz). Es clicable y abre el diálogo de actualización; al pasar el ratón por encima se pinta un fondo suave en toda la etiqueta. La flecha `→` es la pista estática de que abre algo. Si el estado no deja sitio, cae a `[Update →]`; si tampoco entra, no se dibuja. En los temas grises (Vantablack) el barrido se ve como un degradado de grises. El modo compacto añade una línea de texto sin click.
- **Buscar actualizaciones:** `u` en la pantalla principal pide una comprobación manual al daemon. Si ya hay una release conocida, `u` abre el diálogo en vez de volver a comprobar. Mientras comprueba, la línea de estado dice `Checking for updates…`; al terminar muestra un toast interno: `vX available`, `Up to date (latest vX)` o `Update check failed`. `u` funciona también en el modo compacto, pero allí no se dibuja el diálogo; la instalación requiere una ventana de al menos 48×22.
- **Diálogo de actualización:** modal `Update available` con la transición `vActual → vNueva` en el tono apagado del texto secundario (estática en el diálogo de elección; en progreso un brillo suave la recorre), una etiqueta `Installed · <carpeta>` o `Portable · tuick-tack.exe` (Windows) y los dos tipos en una fila compacta: la copia en uso primera y seleccionada (`› Setup · Installed` o `› Portable · In use`) y la otra al lado (`Portable · Not in use`, `Not installed` o `Not available` si falta el asset). A 44 columnas los dos chips se apilan. `Tab` cambia de copia cuando la release trae ambos assets; el hint anuncia `[Tab] type` cuando cabe. `←`/`→` mueven el foco entre la fila horizontal `install`/`download`, `github` y `later`; `Enter` ejecuta. Si el otro tipo falta, su fila muestra `Not available` y no se puede seleccionar. Al elegir la otra copia aparece una sola línea en ámbar, `This is not the copy you use; settings carry over.` (dos líneas por debajo de 50 columnas); no hay confirmación aparte. Si la release trae notas utilizables, el modal crece a 22 filas a 80×24 y a 30 filas a 120×40 y añade un panel `What's new in vNueva` con cabecera de sección en acento, viñetas, 8/16 líneas visibles y barra de scroll; `↑`/`↓` (una línea), `PgUp`/`PgDn` (una página), `Home`/`End` y la rueda desplazan las notas sin cambiar la copia ni las acciones. Sin notas el diálogo vuelve a 18 filas y no reserva el panel. El hint completo es `[Enter] select · [Tab] type · [↑/↓] notes · [Esc] later`; si no cabe, se quitan por este orden `[g] github`, las notas y `[Tab]` (`g` sigue abriendo GitHub y el botón `github` está a la vista). `g` abre GitHub, `Esc` cierra; `d`/`i` ya no existen y `←`/`→` no se anuncian como atajo. Mientras se instala, el modal pasa a progreso (`Downloading…`, `Verifying…`, `Installing…`) con barra, porcentaje y pasos `Download · Verify · Install · Reopen`. Si hay un countdown corriendo o pausado, aparece `Countdown active` con el tiempo que se perderá y `[Enter] continue` / `[Esc] back`; el daemon exige el `force` de esa segunda confirmación. El resultado del portable muestra la ruta en Descargas, `[o] open folder` y `[Enter] close`; un fallo muestra `Update failed` con `[Enter] try again`, `[g] github` y `[Esc] close`. En macOS no hay chips ni `Tab`: el diálogo muestra una sola acción `download for macOS`, el badge `Installed · <ruta>` o `Portable · Tuick-Tack.app` y los textos `macOS update` y `Unzip it and replace the current Tuick-Tack.app.`; el progreso usa `Download · Verify · Done`.

### Layout

- Alt screen, cursor oculto, mouse en modo all-motion para chips/botones y el hover del aviso de actualización.
- **Tamaño del terminal:** la TUI adapta el layout y las animaciones al tamaño que comunica el terminal. El terminal decide el tamaño y la posición al abrir.
- Mínimo con estilos 48×22. El reloj usa siete filas con sombra y escala horizontal 2 si cabe, o 1 si no. De 22 a 26 filas, un tiempo que exceda el ancho útil pasa a cuatro filas mediante medios bloques, con separadores de una columna y sin sombra. En una vista alta y estrecha los tiempos con dos dígitos de horas pueden usar los márgenes laterales.
- De 22 a 26 filas, la cabecera ocupa una fila, con marca y versión a la izquierda, estado a la derecha y `ends at` junto al estado si cabe durante una cuenta.
- Sin panel ni marco: el fondo ambiental ocupa toda la pantalla y el contenido vive en una columna centrada de máximo 100 celdas.
- Desde 27 filas la cabecera puede añadir una segunda línea de estado (`ends at` / `on hold` / `at`). El bloque central crece en separación, con la misma jerarquía que en la vista baja.
- En idle, el reloj pixelado previsualiza una duración válida. El campo muestra `Duration (25m)` al estar vacío y acepta texto directamente. `[Enter] Start` inicia el valor escrito; si el campo está vacío y hay un preset seleccionado, se resalta ese preset y la pista cambia a `[Enter] Start preset`. Se puede hacer clic en la pista o en cualquier preset; `[+ Add]` abre el formulario. Los errores se muestran debajo sin ocultar los presets.
- En running/paused/finished, la barra se alinea con el ancho del reloj o de la palabra de celebración y la etiqueta va debajo. Pause/Resume y Stop mantienen sus posiciones al pausar y reanudar; Stop conserva la confirmación. Al terminar, el resumen muestra la duración junto al nombre cuando son distintos, y Restart repite la sesión (`r`); Enter cierra la celebración. Reduce motion sigue suprimiendo el confeti y los destellos.
- El aviso de actualización vive en la fila de la marca, no añade filas: `● tuick·tack vX.Y.Z  [Update available]` con el estado a la derecha. La versión sigue a la marca en un tono apagado (el muted mezclado con el fondo al 85%) y cede su hueco si no deja sitio para la forma corta del aviso; el aviso se calcula contra el punto de estado y nunca lo pisa.
- `u` sigue comprobando actualizaciones manualmente y se anuncia en Help. La pantalla principal solo incluye el enlace de actualización cuando hay una versión disponible.
- La cabecera se alinea a la medida y el bloque de reloj, acciones y atajos se centra verticalmente. La fila inmediatamente superior a los atajos aloja errores de entrada, el estado de conexión y avisos temporales. Las motas decorativas de los fondos tranquilos quedan en los laterales.
- Por debajo de 48×22 (anchura < 48 o altura < 22) la TUI pasa a modo texto compacto: fondo plano, sin fondo ambiental, polvo, confeti, bigfont, chips ni botones. Muestra por prioridad el reloj, la etiqueta, el estado y los atajos esenciales, y recorta las líneas de menor prioridad hasta dejar solo el reloj en una fila. Los modales de gestión no se dibujan y sus teclas se ignoran; la confirmación de parada se muestra como texto. Al recuperar el mínimo se restaura la vista anterior.
- Los modales se dibujan sobre un scrim que atenúa el escenario y una hoja plana sin marco, con el mismo contenido y botones.

### Teclas

Las pistas de la TUI usan el formato `[tecla] acción` (por ejemplo, `[Space] pause`); los botones conservan sus propios corchetes.
`Backspace` tiene las mismas acciones que `Esc`. En el campo de duración de la
pantalla inicial y en el formulario de presets, borra un carácter si hay texto
y actúa como `Esc` si el campo activo está vacío.

| Contexto | Acción |
|---|---|
| Idle | dígitos y `:` escriben; `h`/`m`/`s` agregan una unidad si la duración la admite; `Backspace` borra; `Enter` inicia; `←/→` seleccionan preset; `p` gestor; `t` tema; `v` sonido; `m` mute; `s` estadísticas; `M` mini timer; `c` settings; `u` busca actualizaciones; `h` ayuda; `q` salir de la TUI |
| Running | `Space` pausa; `←/→` mueven el foco entre botones; `Enter` pulsa el botón enfocado; `Esc` pide confirmación para parar; `+`/`-` ±1 min; `v` sonido; `m` mute; `s` estadísticas; `M` mini timer; `c` settings; `u` busca actualizaciones; `h` ayuda; `q` salir |
| Paused | `Space` reanuda; `←/→` mueven el foco entre botones; `Enter` pulsa el botón enfocado; `Esc` pide confirmación para parar; `+`/`-` ±1 min; `v` sonido; `m` mute; `s` estadísticas; `M` mini timer; `c` settings; `u` busca actualizaciones; `h` ayuda |
| Finished | `Enter`/`Esc` cierran; `r` repite; `v` sonido; `m` mute; `s` estadísticas; `M` mini timer; `c` settings; `u` busca actualizaciones; `h` ayuda |
| Settings | `↑/↓` recorren; `←/→` cambian valores; `Enter`/`Space` o clic cambian un valor o abren un panel; `Esc`/Back vuelven del panel; `c`/`Esc` cierran Settings |
| Estadísticas | `←/→`/`Tab` o `1..4` sección; `t` período común; `[`/`]` día o página, `{`/`}` semana; `↑/↓` selecciona preset; `Enter` abre sesiones; `f` resultado; rueda/`PgUp`/`PgDn`/`Home`/`End` desplazamiento; `Esc` volver/cerrar o `s` cerrar |
| Sonido | `↑/↓` sonido; `←/→` volumen ±5; `Space` preview; `m` mute; `Esc`/`Enter` cerrar |
| Gestor | `↑/↓` mover; `Tab` acciones; `←/→` elegir acción; `Enter` iniciar (lista) o ejecutar (acción); `a` añadir; `e` editar; `d` borrar; `r` defaults; `Esc` cerrar; en formulario `Tab` campo, `Enter` guardar, `Esc` cancelar |
| Actualización | `←/→` acción; `↑/↓` `PgUp`/`PgDn` `Home`/`End` rueda notas; `Enter` ejecutar; `g` GitHub; `Esc` cerrar. En Windows, `Tab` cambia Setup/Portable; en el port macOS congelado hay una sola acción `download for macOS` |

`M` (mini timer) solo existe en Windows; en macOS el overlay no existe, así que la tecla y la fila de Help no se muestran. En modo compacto no hay botones dibujados: las flechas y el `Enter` de los botones del timer no aplican. `Space` en running/paused siempre pausa/reanuda, tenga el foco donde tenga.

### Parser de duraciones

| Entrada | Interpretación |
|---|---|
| `25` | 25 minutos |
| `25m` | 25 minutos |
| `90s` | 90 segundos |
| `1h30m` | 1 h 30 min |
| `12:30` | 12 min 30 s |
| `1:02:03` | 1 h 2 min 3 s |

- Sin decimales; `,` y `.` no son separadores.
- Clamp 1 s..24 h; error inline si no es válido.
- Formato de display: `MM:SS` bajo 1 h; `H:MM:SS` desde 1 h; segundos restantes redondeados hacia arriba.
- Hora de fin en formato local 24 h.

### Sincronización

- Snapshot a 10 Hz; la TUI interpola `remaining` con su propio reloj entre snapshots y corrige al recibir el siguiente.
- `finish_seq` evita celebrar dos veces. Si la TUI conecta con el timer ya en `finished`, celebra una ráfaga corta.
- Si llega el final con un modal abierto, se cierra el modal y se celebra.
- El cierre de la TUI no toca el daemon. Al salir se restaura la terminal y se imprime “The countdown is still running in the tray.” en Windows o “The countdown is still running in the menu bar.” en macOS.
- Si el daemon se cierra desde la bandeja o el menu bar, envía `daemon_closing`, la TUI sale sin reintentar y sin relanzar el daemon, e imprime “The daemon quit; closing.” en vez del aviso del timer.

## 10. Dirección visual

### Paletas

Trece temas oscuros. Los IDs son estables y el orden de `config.Themes` es el del selector.
Catppuccin Mocha es el tema por defecto.

| Tema (ID) | bg | panel | text | muted | accent | accent2 | warn | danger |
|---|---|---|---|---|---|---|---|---|
| Catppuccin Mocha (`catppuccin`) | `#1E1E2E` | `#313244` | `#CDD6F4` | `#A6ADC8` | `#89B4FA` | `#CBA6F7` | `#F9E2AF` | `#F38BA8` |
| Tokyo Night (`tokyo-night`) | `#1A1B26` | `#24283B` | `#C0CAF5` | `#9AA5CE` | `#7AA2F7` | `#BB9AF7` | `#E0AF68` | `#F7768E` |
| Dracula (`dracula`) | `#282A36` | `#343746` | `#F8F8F2` | `#93A0DD` | `#BD93F9` | `#FF79C6` | `#F1FA8C` | `#FF6B7A` |
| Material Palenight (`material-palenight`) | `#292D3E` | `#333747` | `#A6ACCD` | `#96A0C8` | `#82AAFF` | `#C792EA` | `#FFCB6B` | `#F28B90` |
| Gruvbox (`gruvbox`) | `#282828` | `#3C3836` | `#EBDBB2` | `#BDAE93` | `#7DAEA3` | `#D8A657` | `#D8A657` | `#EF7E75` |
| Nord (`nord`) | `#2E3440` | `#3B4252` | `#D8DEE9` | `#A3B0C6` | `#88C0D0` | `#C39BD3` | `#EBCB8B` | `#E3A1A8` |
| Everforest (`everforest`) | `#2D353B` | `#343F44` | `#D3C6AA` | `#A9B3A9` | `#7FBBB3` | `#A7C080` | `#DBBC7F` | `#EC8F91` |
| Kanagawa (`kanagawa`) | `#1F1F28` | `#2A2A37` | `#DCD7BA` | `#9A9580` | `#7E9CD8` | `#A792C9` | `#E6C384` | `#E87A85` |
| Rose Pine (`rose-pine`) | `#191724` | `#26233A` | `#E0DEF4` | `#908CAA` | `#C4A7E7` | `#EB6F92` | `#F6C177` | `#EB6F92` |
| Osaka Jade (`osaka-jade`) | `#111C18` | `#23372B` | `#C1C497` | `#8CA894` | `#6FB89A` | `#2DD5B7` | `#E5C736` | `#FF6B5F` |
| Ristretto (`ristretto`) | `#2C2525` | `#3D2F2A` | `#E6D9DB` | `#B0A0A2` | `#F38D70` | `#A8A9EB` | `#F9CC6C` | `#FD6883` |
| Matte Black (`matte-black`) | `#121212` | `#1E1E1E` | `#BEBEBE` | `#8A8A8D` | `#E68E0D` | `#F59E0B` | `#FFC107` | `#E27A7A` |
| Vantablack (`vantablack`) | `#000000` | `#1A1A1A` | `#FFFFFF` | `#A4A4A4` | `#CECECE` | `#B0B0B0` | `#CECECE` | `#A4A4A4` |

`BG2` y `border` salen de la paleta de cada tema; el resto de tokens sigue la tabla. Cada tema
lleva seis colores de confeti de su propia paleta. Los tonos `muted`, `accent2` y `danger` se
aclararon solo donde el panel lo exigía: el contraste mínimo es 4.5 contra `bg`, 4.5 para text y
accent contra `panel`, 4.0 para los secundarios y danger contra `panel`, y 4.5 para el texto de
un botón accent. Rose Pine usa la variante Main oscura; Omarchy publica Dawn en claro. No hay
temas claros: los de Omarchy con fondo claro (Latte, Flexoki, Lupine, Dawn, White) quedan fuera de
esta versión.

`t` en idle abre el selector: el cursor previsualiza el tema en toda la TUI sin escribir la config,
`Enter` lo aplica por el daemon y `Esc` restaura el persistido. La lista se desplaza con
`↑`/`↓`/`PgUp`/`PgDn`/`Home`/`End` o la rueda; las filas llevan tres muestras (accent, accent2,
warn) y el punto marca el tema guardado. Un daemon viejo que omita o rechace un ID hace que la TUI
caiga al tema por defecto.

### Elementos

- **Fondos ambientales:** `stars` es un campo en perspectiva con punto de fuga centrado: las estrellas salen hacia los bordes con estelas de puntos (cabeza `+`/`*`), arranca con 80 y va revelando hasta 320 al 100% del progreso, con la misma velocidad de cabeza y estelas que crecen con el progreso y el pulso de los últimos 10 s, más una fugaz ocasional; `rain` cae en columnas de glifos ASCII. Los efectos animados usan los colores del tema, se mueven a 10 Hz y mantienen el contraste por debajo del texto. Con Acrylic se omite el flash y se mantiene el confeti; Aurora Veil conserva el polvo ambiental.
- **Aurora Veil** (`aurora_veil`): cinta en la parte superior con halo difuso por celdas y luz atenuada detrás del reloj. Los extremos se mantienen en su sitio mientras dos pliegues se doblan y giran a ritmos distintos, alternando entre cara y canto. En espera se acentúa la curvatura. Al observar un inicio confirmado, una ondulación suave la recorre una sola vez. Al pausar, el velo desacelera hasta quedar suspendido y al reanudar retoma la misma fase. Al terminar hace un último giro, se abre y queda suspendido en su sitio mientras cae el confeti, sin flash en el fondo. Reduce motion muestra un velo fijo en todos los estados.
  El halo se ensancha de cara y se estrecha de canto. En espera y durante la cuenta se alternan, a intervalos irregulares y con semilla de la sesión, ráfagas locales, arrastres con respuesta retardada del tramo vecino y pausas naturales con un leve aleteo localizado. Los gestos tienen menor amplitud durante la cuenta y se disipan antes de la ondulación inicial o del último pliegue.
  En **Settings → Background**, Enter sobre Aurora Veil abre **Style**. Las flechas cambian la vista previa, Enter aplica y Esc cancela. **Free Ends** baja los extremos por turnos; **Lower Echo** suma un reflejo tenue; **Side Embrace** curva la cinta por ambos bordes; **Diagonal Drift** cambia la inclinación, y **Classic** conserva el velo arriba.
- **Escenario abierto:** sin panel, sin marco y sin borde. El contenido flota directamente sobre el fondo ambiental en una columna centrada de hasta 100 celdas; no hay caja que simule una ventana.
- **Cabecera de dos alturas:** marca y dot a la izquierda; estado en mayúsculas y dot a la derecha; sub-línea derecha con `ends at HH:MM`, `on hold` o `at HH:MM` cuando hay sesión. Sin píldora de estado.
- **Dígitos:** fuente de bloques 7×5, escala horizontal 2 cuando cabe y 1 en caso contrario, degradado por fila, sombra de 1 celda (abajo-derecha) y halo tenue; se mantiene también con Acrylic, con la sombra en un gris claro cuando el fondo de la terminal es claro. Las palabras de celebración usan la misma fuente y la escala 2 desde 100 columnas con espaciado proporcional (recorta los huecos laterales de cada glifo) para que las frases largas quepan sin volver a 1×; los dígitos siguen monoespaciados para mantener el mismo ancho al cambiar de número.
- **Barra de progreso:** 1 fila, relleno con degradado accent→accent2, pista oscura, cabeza blanca brillante y checkpoints `┆` cada 25%.
- **Detalles vivos:** colon parpadeante, dot de estado pulsante, ~30 motas de polvo lentas, pulso ámbar en los últimos 10 s.
- **Sin emoji ni runas de doble ancho.** Todo el contenido usa glifos de una celda y box-drawing.
- **Truecolor**; Windows Terminal recomendado. `conhost` moderno también soporta 24-bit.

### Anti-patrones

- No llenar la pantalla de cajas y bordes.
- No simular una ventana: ni panel centrado, ni marco redondeado, ni píldora de estado.
- No cambiar el color del texto completo por estado; solo acentos, barra y cifras.
- No animar a 60 fps el idle: 10 Hz para polvo/estado/fondos; 30 fps solo en la celebración.

## 11. Celebración y confeti

### Secuencia

1. `finish_seq` cambia → flash de fondo (~120 ms) + arranca el sonido del daemon.
2. Ráfagas de confeti + una de seis palabras en bloques grandes (`TIME'S UP!`, `DONE!`, `FINISHED!`, `TIME OUT!`, `THE END!`, `BINGO!`), elegida al azar una vez por `finish_seq` y sin repetir la del finish anterior.
3. ~6 s de animación; el sonido dura entre 0,55 y 3,4 s según el pack.
4. Pantalla de celebración tranquila: “Deep work completed · 5 min”, `r` Restart, `Enter` Close. A los 10 s del finish la TUI manda `dismiss` y vuelve a idle por sí sola, salvo que haya un modal abierto (espera a que se cierre).
5. `Enter`/`Esc` → idle y parar sonido; `r` → repetir la misma duración y volver al countdown.

### Confeti

- ~110 partículas base; la cifra escala por área hasta ~160 en 120×40, con tope 240.
- Ráfagas: popper central (32) a t=0, cañones izquierdo y derecho (15 cada uno) a 0.12/0.26 s, lluvia superior (35) a 0.55 s y segunda oleada (13) a 2.4 s. En una TUI que conecta con el temporizador ya terminado, una ráfaga corta de ~52.
- Física de papel: gravedad 11–16 filas/s² escalada, rozamiento dependiente de la orientación (de canto cae rápido; plano frena), caída terminal ~3–7 filas/s, deriva sinusoidal, bob vertical, giro 2.5–6 rad/s y `dt` limitado a 50 ms.
- Cada papel es una ficha de 2×1 celdas: cuerpo plano del color de la paleta, brillo `▘` arriba a la izquierda y sombra `▄` abajo a la derecha, más una sombra proyectada `▀` una celda abajo-derecha. Solo glifos de bloque `█ ▀ ▄ ▌ ▘`; nada de dithers, rombos, destellos tipográficos, emoji ni runas de doble ancho.
- Cuatro frames de giro derivados del ángulo: ficha completa, media ficha superior `▀▀`, canto `▌` y media ficha inferior `▄▄`. Los destellos son una cruz de 5 bloques con centro blanco.
- Sin mezcla continua con el fondo: el fade quita celdas (primero la sombra proyectada y la mitad derecha, luego la izquierda) en el último 15% de vida y en el fundido global de 5.0 a 5.7 s.
- Al redimensionar, las posiciones se remapean proporcionalmente; las piezas que salen de pantalla se recortan.
- Dibujo por capas: fondo → polvo → sombras proyectadas → fichas → destellos → texto. La palabra y el resumen se dibujan encima para que el confeti pase por detrás.
- 30 fps con `tea.Every(33ms, …)` durante la celebración; después vuelve el tick de 100 ms.
- RNG con semilla en tests; en producción semilla temporal. La palabra de celebración se deriva de `seed + finish_seq`, se fija al empezar el finish y se mantiene hasta el siguiente.

## 12. Bandeja (menu bar macOS congelado)

> El menu bar de macOS pertenece al port congelado: no se compila en el flujo normal y solo se valida en un build manual.

`systray.Run(onReady, onExit)` ocupa el hilo principal; engine + IPC viven en goroutines. La API es global y segura desde goroutines. En Windows es la bandeja del sistema (ICO); en macOS (congelado) es el menu bar (PNG 32 px con cgo). Sin cgo, macOS compila un tray no-op que mantiene la API del daemon.

### Menú

En Windows, el clic izquierdo abre o enfoca la TUI. El derecho abre una ventana Win32
Catppuccin Mocha con esquinas redondeadas de 8 px y borde discreto de 1 px, escalados por
DPI, también en el submenú de presets. Se puede usar con ratón o con flechas, `Enter` y
`Esc` o `Backspace`, que vuelven del submenú o cierran el menú principal.
Se usa el menú nativo si está activo Alto contraste, se detecta un lector de pantalla
o no se puede abrir la ventana. `Shift` + clic derecho también abre el menú nativo.
La cabecera solo aparece en `running` y `paused` y muestra la etiqueta si existe, el
tiempo restante y el estado. El tooltip nativo muestra `Ready`, `12:30 left`,
`08:42 · Paused` o `Done!`. Los estilos Compact y Detailed detectan el movimiento sobre el
icono de bandeja y muestran, tras una pausa breve, una ventana Catppuccin sin activación ni
captura de clics, posicionada junto al icono y ajustada al monitor. Compact usa texto
monoespaciado y un punto circular; Detailed toma el reloj de bloques 5×7 de la TUI y
añade una barra con degradado y marcas al 25 %, 50 % y 75 % que se ocultan cuando el progreso
las alcanza. En reposo ambos se reducen a una línea `READY`. Se cierra al salir del
icono o al desaparecer el área de desbordamiento. En alto contraste o si falla la ventana
se usa el tooltip nativo y el daemon registra el motivo.

| Estado | Controles visibles, en orden |
|---|---|
| `idle` | **Start** |
| `running` | **Pause**, **Stop** |
| `paused` | **Resume**, **Stop** |
| `finished` | **Start**, **Dismiss** |

**Start** lista solo los presets guardados y se oculta si no hay ninguno. El daemon rechaza
la selección de un preset de bandeja si entretanto se inició otra cuenta. **Dismiss**
limpia el estado terminado sin cancelar una cuenta activa. **Open Tuick-Tack** aparece
después de los controles y **Quit** al final, tras un separador. Sonido, volumen, inicio
con Windows y mini timer se gestionan en Settings; las actualizaciones, con `u` en la TUI.

El menú congelado de macOS conserva el clic para abrirlo, el tiempo junto al icono y sus
opciones anteriores, incluidas **Check for updates**, **Custom…**, sonido, volumen y
**Start at login**. Su aviso **Update available** abre la release en el navegador.

- **Quit:** cierra el loop y llama a `systray.Quit()`; avisa `daemon_closing` a las TUIs conectadas antes de cerrar el pipe/socket, para que la TUI se cierre en vez de relanzar un daemon. Después para el sonido.

### Mini timer (solo Windows)

Windows 11 no permite incrustar widgets de terceros en la barra de tareas: los deskbands desaparecieron y el panel de Widgets exige MSIX e identidad de paquete. El mini timer es una **ventana propia**: se superpone al hueco izquierdo de `Shell_TrayWnd` o `Shell_SecondaryTrayWnd`.

- **Ventana:** `WS_POPUP` con `WS_EX_TOOLWINDOW|WS_EX_TOPMOST|WS_EX_NOACTIVATE|WS_EX_LAYERED`, sin entrada en Alt+Tab ni en la barra, mostrada con `SW_SHOWNOACTIVATE`. Tiene su propio hilo y message loop (`runtime.LockOSThread`), separado del loop de `systray`, y se destruye al cerrar el daemon. La opacidad se aplica con `SetLayeredWindowAttributes`; el frame se pinta en un DC de memoria y se presenta con un solo `BitBlt`, para que el repintado rápido no muestre frames a medias. Las esquinas son redondeadas con una región (`SetWindowRgn`/`CreateRoundRectRgn`) de radio una celda; la región se reaplica al cambiar el tamaño o el DPI y se mantiene durante la animación.
- **Acrílico:** en Windows 11 22H2 o posterior, **Acrylic** usa la política de acrílico de `SetWindowCompositionAttribute`, que conserva el desenfoque sin foco y mantiene los fundidos. Deja ver el fondo real desenfocado, sin tinte del tema ni oscurecimiento perceptible: usa el alfa mínimo de 1/255 porque un alfa de cero puede anular el efecto. El desenfoque se recorta a la misma silueta redondeada que el borde. Los dígitos, la barra y el borde son opacos; al pasar el ratón solo se resalta suavemente el borde. Se usa el fondo sólido en Windows 10, alto contraste, con los efectos de transparencia desactivados o si falla la preparación.
- **Posición:** barra horizontal (inferior o superior) a 8 px del borde izquierdo y centrada en vertical. A 100 % la base mide 140×41 px: rejilla de 42×9 celdas de 3 px, padding de 2 celdas (6 px) en los cuatro lados, borde de 1 px y barra de 108×3. El padding baja a 1 celda si la barra de tareas es corta (p. ej. 40 px a 100 % o 50 px a 125 %), de modo que el widget siempre cabe con 2 px de holgura; se recalcula al cambiar la altura de la barra. El ancho crece a 155 px cuando el tiempo es `10:00:00`–`24:00:00` (47 celdas); la barra sigue centrada y no se estira. A 125 % la celda es de 4 px (186×54 con padding de 2) y a 150 % de 5 px (232×67); todo escala en bloques enteros (sin interpolación).
- **Contenido:** solo el tiempo restante en el bigfont 5×7 de la TUI (`MM:SS` o `H:MM:SS`) o, al terminar, `DONE!` desde `internal/tui/copy` con espaciado proporcional; sombra de una celda y la barra de progreso. Sin etiqueta, transcurrido ni texto de estado.
- **Colores:** fondo `Panel`, borde `Border`, dígitos `Accent → Accent2`, sombra `Scale(BG, 0.5)`, track `Lerp(Panel, BG, 0.35)`, relleno `Accent → Accent2` y cabeza `Text`. En pausa, dígitos y barra en `Warn`. Al terminar, `DONE!`, barra llena y texto `Warn → Danger`. En los últimos 10 s el relleno puede pulsar como el TUI. Con el ratón encima, el borde se mezcla al 70 % con `Accent` y el panel al 6 % mediante una transición de 160 ms (smoothstep), y el puntero cambia a mano (`IDC_HAND`). El tema se lee del config y un cambio repinta en el siguiente tick.
- **Fin:** al pasar a `finished`, la barra se aclara 160 ms y una explosión de 28 piezas en dos oleadas recorre la rejilla durante 1,6 s: salen de la barra, caen sobre el texto y no se repiten para el mismo `FinishSeq` (tabla fija, sin RNG). Además, el panel y el borde del widget se encienden 140 ms y se apagan en otros 120 ms (fondo hacia `Danger`, borde hacia `Warn`), el golpe que se nota de reojo. Solo se pinta una vez, al inicio del fin: si el widget estaba oculto (TUI con foco, fullscreen, flyout), al aparecer ya no repite la explosión. Durante esos 1,6 s el repintado baja a 33 ms, la animación de apertura/cierre usa 16 ms y luego vuelve a 250 ms; fuera de esa animación, la geometría solo se recoloca si cambia el layout o el rect de la barra.
- **Visibilidad:** requiere sesión `running`, `paused` o `finished` y una barra horizontal elegible. La TUI con foco, la pantalla bloqueada y el modo presentación ocultan el widget en todas las pantallas. En `Automatic` se usa la pantalla principal si está disponible, se mantiene la secundaria actual mientras siga disponible y se elige otra si hace falta; al liberarse la principal, vuelve. Al cambiar de monitor, el widget se desvanece bajando en el origen, se recoloca oculto con el DPI del destino y aparece subiendo, sin reiniciar el contador ni su animación de fin. Si el origen se desconecta, se omite la salida. Si Windows tiene las animaciones desactivadas, el traslado es instantáneo.
- **Animación:** al aparecer, el widget va de alfa 0 a 255 y arranca hasta 2 celdas por debajo de su posición final (recortado al hueco libre bajo la ventana: 4 px en una barra de 48 px a 100 %), subiendo hasta ella en 160 ms con suavizado; al ocultarse hace lo inverso. Cualquier transición de visibilidad se anima (inicio, fin + auto-hide de 10 s, foco de la TUI, `M`, Hide, auto-hide, fullscreen) y un cambio a mitad invierte desde la opacidad y posición actuales, sin saltos. La transición del hover comparte el repintado a 16 ms mientras dura y también se invierte si el ratón vuelve a entrar. `SPI_GETCLIENTAREAANIMATION` decide si hay animación: si Windows tiene desactivado **Animation effects**, la apertura/cierre y el hover cambian al instante; se relee en `WM_SETTINGCHANGE`.
- **Foco:** cada 500 ms comprueba título y clase de la ventana activa. Si es `Tuick-Tack` con clase `ConsoleWindowClass` o `CASCADIA_HOSTING_WINDOW_CLASS`, el widget se desvanece. Una pestaña inactiva de Windows Terminal no lo oculta.
- **Auto-hide y fullscreen:** una barra auto-oculta solo es elegible bajo el cursor y si hay espacio para el widget. Se localizan las barras de Explorer y se detecta fullscreen por monitor con los límites y el orden Z de las ventanas visibles. Una ventana sin barra de título ni marco redimensionable que cubre todo el monitor y rebasa el área de trabajo puede contar como fullscreen aunque Windows siga marcándola como maximizada. `SHQueryUserNotificationState` solo se usa para detectar estados que bloquean el widget en todo el escritorio. Se reutiliza un único callback de `EnumWindows`. Maximizar una ventana deja el widget donde está si la barra sigue disponible. Un flyout del shell bloquea solo los huecos que solapa. **Show over fullscreen** admite la superposición cuando Windows lo permite; el fullscreen exclusivo puede impedirla.
- **Interacción:** clic izquierdo abre o enfoca la TUI y desvanece el widget; clic derecho abre un menú nativo con **Open**, **Pause/Resume**, **Stop** y **Hide mini timer**. Pasar el ratón por encima ilumina el borde y cambia el puntero a mano, sin activar la ventana. Hide desactiva `mini_timer` y persiste. La tecla `M` de la TUI, en las pantallas principales (idle, running, paused y finished), envía `toggle_mini_timer` y hace lo mismo sin abrir la bandeja. No hay arrastre.
- **Configuración:** **Settings → Mini timer** (o `w`) muestra **Enabled**, **Display** (`Automatic` o `Primary only`), **Show over fullscreen**, **Background** (`Solid` o `Acrylic`) y **Theme** (`Follow TUI` o un tema de la biblioteca). Las flechas de teclado o los botones cambian el tema y lo envían automáticamente al daemon; no hay paso de aplicación. Los cambios rápidos se envían en orden, conservando la última selección, incluso al cerrar el panel. Si falla el envío o el guardado se muestra el error y se recupera el último valor confirmado. El panel alinea las filas con Settings, explica el ajuste activo y separa la muestra del reloj; esta usa bloques de media altura para conservar las proporciones y un fondo neutro para representar el acrílico. Los demás controles guardan el cambio al activarlos. El daemon es el único escritor.
- **Confirmación:** el daemon anuncia en la configuración su capacidad aditiva `mini_timer_theme_confirm`. El TUI etiqueta cada selección con `request_seq` y espera el `config` dirigido al cliente con la misma secuencia (también si no hubo cambio); `request_failed` señala un fallo de guardado. No cambia `Protocol`. Con un daemon anterior, la fila Theme queda deshabilitada y pide actualizar el daemon, pues sus difusiones no permiten confirmar inequívocamente un cambio. Si se pide salir durante un cambio pendiente, la salida espera la confirmación hasta tres segundos; si no llega, se informa del fallo y la TUI permanece abierta. Un envío en curso conserva su turno hasta completarse.
- **Límites:** se necesitan barras horizontales y, para usar una secundaria, que Windows la tenga habilitada. El widget puede tapar el botón de Widgets si coincide con su hueco.

### Actualizaciones

- El daemon comprueba `https://api.github.com/repos/Juankyyy/tuick-tack/releases/latest` al arrancar (en segundo plano, sin bloquear tray/IPC) y después cada 24 h. Si falla (offline, proxy, 403 por rate limit), reintenta a las 6 h; solo queda en el log, sin toast.
- La comprobación manual se pide en la TUI con `u`, o con **Check for updates** en el menú congelado de macOS. El daemon serializa las comprobaciones, actualiza la caché y responde `update_result` al cliente que la pidió.
- La comprobación iniciada desde el menú de macOS muestra el resultado en el menú y en una notificación nativa con `osascript`. Las comprobaciones automáticas y las iniciadas desde la TUI no muestran un toast del sistema; la TUI ya tiene su propio aviso.
- En Windows el toast usa el AUMID `Juankyyy.TuickTack`, registrado una vez en `HKCU\Software\Classes\AppUserModelId` con `DisplayName=Tuick-Tack`. No requiere admin ni acceso directo en el menú Inicio para mostrarse; el `CustomActivator` solo haría falta para recibir callbacks, que no se usan (los toasts con release usan activación por protocolo). Focus Assist o las notificaciones desactivadas para la app pueden ocultarlo; el estado de la bandeja sigue siendo la fuente de verdad. En macOS las notificaciones las muestra el sistema y el usuario puede desactivarlas en Ajustes.
- Solo builds de release: `buildinfo.Version == "dev"` no comprueba automáticamente; la comprobación manual sí funciona en `dev`, pero `install_update` y `download_portable` se rechazan en builds `dev` porque el ejecutable es temporal. `tuick-tack --check-updates` hace una pasada y la imprime.
- Comparación semver propia (`internal/update`): acepta `v`, ignora metadata de build, pre-release antes que release; `dev` ordena antes que cualquier versión.
- Las releases de Windows exponen los assets estables `tuick-tack-setup.exe`, `tuick-tack.exe` y `SHA256SUMS.txt`; una release macOS puntual expone `tuick-tack-macos-universal.zip` + `.sha256`. `internal/update` los localiza por nombre y calcula el SHA-256 con el `digest` del asset o con el fichero de checksums de la plataforma. Si faltan, la acción correspondiente queda deshabilitada y solo se ofrece la página de la release.
- El resultado se cachea en memoria (con los assets y el `body` de la release), viaja en el `hello` y se emite como `update` cuando aparece. La TUI lo revalida contra su propia versión.
- **Notas de la release:** `internal/update` lee `body` del JSON, normaliza los saltos de línea y lo recorta a 16 KiB por límite de rune. La TUI muestra la sección entre el primer `##` que menciona `What's new` y el siguiente `##`; si no existe, cae al body completo. El renderizado (`internal/tui/notes`) quita Markdown, HTML, entidades, ANSI, emojis y cualquier runa que no sea de una celda, y envuelve a 56/34 columnas con sangría colgante.
- **Instalar update (Windows):** el daemon descarga el setup en `%LOCALAPPDATA%\tuick-tack\updates`, verifica el SHA-256 y exige `force` si hay un countdown corriendo o pausado. Después copia el ejecutable actual a un helper temporal, lo arranca oculto y cierra el daemon con `daemon_closing{reason:"update"}`. El helper espera a que el daemon y la TUI liberen sus mutex, ejecuta el setup con `/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /CLOSEAPPLICATIONS`, busca la copia instalada (entrada de desinstalación de Inno) y reabre la TUI. Si el setup falla, relanza la copia anterior y muestra un toast. En el port macOS congelado `install_update` responde `unsupported` y la TUI no lo ofrece.
- **Descargar portable (Windows):** el daemon descarga `tuick-tack.exe`, verifica el SHA-256 y lo guarda como `tuick-tack-vX.Y.Z.exe` en la carpeta Downloads del usuario (`FOLDERID_Downloads`). No reinicia ni cierra nada; la TUI muestra la ruta y ofrece abrirla en Explorer.
- **Descargar para macOS (port congelado):** el daemon descarga `tuick-tack-macos-universal.zip`, verifica el SHA-256 (digest del asset o `.sha256`), lo guarda como `tuick-tack-vX.Y.Z-macos-universal.zip` en `~/Downloads` y lo revela con `open -R`. No reinicia ni sustituye el `.app`; la TUI muestra la ruta y recuerda descomprimir y reemplazar `Tuick-Tack.app`.
- Privacidad: una petición HTTPS anónima por comprobación, `User-Agent: tuick-tack/<versión>`, sin telemetría propia. Las descargas solo ocurren tras una confirmación explícita.
- El setup es por usuario, sin admin. Instala en `{userdocs}\tuick-tack`, crea el acceso al menú Inicio (y opcionalmente al escritorio) y registra el desinstalador; conserva la configuración y el autostart existente. La primera instalación manual debe hacerse con la app vieja cerrada (o el setup pedirá cerrarla); las siguientes actualizaciones desde la TUI ya coordinan el cierre. Sigue sin firma de código. En el port macOS congelado no hay setup: la app se distribuye como `.app` dentro del zip, firmada ad-hoc y sin notarizar; el usuario la mueve a `~/Applications` o `/Applications`.
- La tarea **Add the tuicktack command to your user PATH** está desmarcada en una instalación nueva. Añade `{app}\bin` a `HKCU\Environment\Path` para que `tuicktack.cmd` ejecute `tuick-tack.exe` con sus argumentos en la terminal actual (incluido `tuicktack 5m`). El cambio se ve al reabrir la terminal. Las actualizaciones conservan la selección; al desmarcarla o desinstalar, el setup quita solo la entrada que registró como propia, sin modificar las entradas preexistentes. El portable no modifica el `PATH`.

### Iconos

- Iconos de bandeja/menu bar de píxeles duros, rejilla 7×7 con una celda de margen y sin antialiasing; estados play, agujas, pausa y 0 en el color del estado.
- Windows: 4 ICO embebidos (`idle`, `running`, `paused`, `finished`) con 16/20/24/32/40/48/56/64 px. `systray` carga el HICON de 2× (32/40/48/56/64) y el shell lo reduce a 16/20/24/28/32; la rejilla y el margen están pensados para esa reducción.
- macOS (congelado): 4 PNG de 32×32 (`assets/icons/idle.png`, etc.) con la misma rejilla. El fork de Fyne fija el tamaño a 16 pt; el PNG de 32 px se ve nítido en Retina.
- El `.ico` del ejecutable (`assets/icon.ico`) es una loseta navy de 16×16 celdas con anillo mint y agujas blancas, con 16/24/32/40/48/64/96/128/256 px. `winres` lo embebe completo en el `.syso`; `assets/icon.png` es el máster de 256 px para previews.
- No se regenera el icono cada segundo: systray escribe cada icono nuevo en un archivo temporal. El tiempo va en el tooltip.
- En Windows el icono sigue el estado real del daemon. A los 30 s del fin, si el timer sigue en `finished`, todo vuelve a `idle` (play), y reabrir la TUI muestra la pantalla inicial. En macOS (congelado) solo el icono vuelve a play tras 30 s.
- Tooltip: `Tuick-Tack · ready`, `Tuick-Tack · 04:31 remaining (5 min)`, `Tuick-Tack · time's up!`.
- Actualización de título/estado/habilitados en cada snapshot (1 Hz) y reconstrucción del submenú de presets solo al cambiar config.

### Abrir la TUI

- El tray lanza `os.Executable()` (el propio `tuick-tack.exe`). Si Windows Terminal es el terminal por defecto (`HKCU\Console\%%Startup`, CLSID estable o Preview), `internal/wt` lee `defaultProfile` de su `settings.json` (estable/Preview, empaquetado/desempaquetado, tolerante a JSONC) y abre una ventana nueva con `wt -w -1 new-tab --useApplicationTitle -p <perfil> <exe> --launch-handled`. Acrylic respeta el perfil elegido por el usuario, tanto en ventanas nuevas como en pestañas abiertas. Para decidir si el fondo queda transparente, la TUI consulta `WT_PROFILE_ID` y lee el perfil y sus valores heredados. Identifica la edición empaquetada por el dueño de la consola cuando es posible; si no puede identificarla y los ajustes disponibles discrepan, usa el fondo sólido. La app no escribe en la configuración de la terminal. `--useApplicationTitle` deja que la TUI fije el título `Tuick-Tack` que `termwin` necesita.
- Si Windows Terminal no es el terminal por defecto, no está instalado, su alias está desactivado o el perfil no se puede leer, el lanzamiento cae a `windows.CreateProcess` con `CREATE_NEW_CONSOLE` (comportamiento anterior): la app nunca deja al usuario sin TUI ni cambia su terminal por su cuenta. El fallback de consola usa `CreateProcess` y no `os/exec` porque este último conecta stdin/stdout/stderr a `NUL` y activa `STARTF_USESTDHANDLES`, dejando la consola nueva vacía. `wt` sí usa `os/exec`/`winproc.StartHidden` porque es una app GUI: no necesita consola.
- **Acceso directo, Explorer o instalador:** el proceso arranca en una ventana que Windows Terminal crea con el perfil **Defaults** (sin el acrílico del usuario). Antes de adquirir el mutex de la TUI, `RelaunchTUI` comprueba que la TUI sea dueña de su consola (`termwin.OwnsConsole`), que no venga ya marcada con `--launch-handled` y que WT sea el terminal por defecto; si todo encaja, lanza la ventana con `wt -p` y termina. La ventana inicial se cierra y el parpadeo es breve. En una pestaña compartida con un shell no se relanza: ya tiene el perfil del usuario. Si el lanzamiento con WT falla, sigue en la ventana actual.
- La comprobación de instancia es la misma en ambos caminos: `TUIRunning` antes de lanzar y el mutex `<pipe>-tui-mutex` al arrancar. Una segunda apertura enfoca la TUI existente y no crea otra.
- La TUI mantiene el mutex `<pipe>-tui-mutex`; una segunda instancia llama a `FocusTUI()` y sale.
- `FocusTUI` busca una ventana visible con título exacto `Tuick-Tack` y clase `ConsoleWindowClass` o `CASCADIA_HOSTING_WINDOW_CLASS`, la restaura si está minimizada, suelta el foreground lock con un toque de Alt y usa `SetForegroundWindow`; si falla, `SwitchToThisWindow`. El título exacto y la clase evitan coincidir con editores o con OpenChamber.
- Limitación: si la TUI está en una pestaña no activa de Windows Terminal, el título de la ventana no coincide; no se duplica, pero puede no enfocarse.
- **macOS (congelado):** `Open Tuick-Tack` en el menu bar escribe `~/Library/Application Support/tuick-tack/open-tui.command` (chmod 0700) y lo abre con `open`; el script hace `exec` del binario real para que la TUI herede la terminal del usuario. Esto evita el permiso TCC de AppleScript. No se intenta localizar la ventana de Terminal; una segunda TUI activa Terminal con `open -a` como best effort y sale.
- No hay búsqueda de un segundo binario: TUI y daemon son el mismo archivo.

## 13. Sonido

- Pack de ocho WAV originales, 44.1 kHz, 16-bit, mono, generado por `tools/gen-sounds` (sin samples con copyright). Cada sonido tiene su propio gesto melódico (no comparten un mismo arpegio con distinto timbre) y una duración entre 0.55 s y 3.4 s:
  - `digital`: motivo chiptune de cuadrada suave con sub-grave, 1.35 s (predeterminado).
  - `chime`: campana de cristal descendente y pausada, 3.4 s.
  - `marimba`: golpes de madera rítmicos en registro medio-grave, 1.65 s.
  - `deep`: golpe grave único con caída de tono, 3.2 s.
  - `pulse`: dos blips cuadrados ascendentes, 0.55 s.
  - `coin`: gesto de moneda en dos tonos con eco ligero, 1.4 s.
  - `wave`: arpegio triangular descendente con delay horneado, 1.35 s.
  - `blip`: un glide descendente suave 880→392 Hz, 0.65 s.
- Loudness normalizado en el generador: limitador suave (techo 0.89) y escalado para que el RMS de la región activa sea 0.14 en los ocho sonidos; cambiar de sonido no cambia el volumen percibido. `TestSoundPackLoudnessNormalized` (daemon) fija pico ≤0.89 y RMS activo 0.14 ±10 % para todo el catálogo. Los cuatro IDs originales conservan su identidad, así que no hay migración: la config sigue en v10 y el defecto sigue siendo `digital`.
- Los WAV viven en `assets/sounds/` y se embeben con `//go:embed`; `go generate ./assets` los regenera de forma determinista.
- Al preparar la reproducción, el daemon escala las muestras PCM por `volume/100` y escribe una variante en `%LOCALAPPDATA%\tuick-tack\sounds\<sonido>-<volumen>.wav` en Windows o `~/Library/Caches/tuick-tack/sounds/<sonido>-<volumen>.wav` en macOS (escritura atómica, limpieza de variantes antiguas).
- Reproducción Windows: `winmm.dll!PlaySoundW(path, 0, SND_FILENAME|SND_ASYNC|SND_NODEFAULT)`.
- Reproducción macOS: `afplay <ruta>` con el mismo WAV escalado; el proceso se mata al parar, cambiar de sonido o volumen, o al dismiss.
- Parar: `PlaySoundW(nil, 0, 0)` en Windows y matar `afplay` en macOS, al dismiss, repetir, nuevo start, cerrar el modal o cambiar de sonido/volumen.
- Volumen 0 no reproduce nada. `sound=false` silencia el fin; el preview explícito funciona salvo a volumen 0.
- Elegir sonido o cambiar volumen desde la TUI o el menú congelado de macOS previsualiza si `sound=true`; el preview no altera el volumen del sistema.
- Fallo de caché o audio → log y seguir; la bandeja/menu bar y la TUI avisan igual.
- `SND_MEMORY` no se usa (no combina con `SND_ASYNC`); se usa archivo.

## 14. Render por celdas

- `internal/tui/canvas`: rejilla de celdas `{ch rune; fg, bg color.RGBA; bold bool}` con `Set`, `Text`, `Box`, `Fill`, `Gradient`, `Blit`, `Center`, `Dim` (scrim de modales, solo sobre colores presentes) y `Render() string` (ANSI SGR 24-bit, reset por fila, sin runas anchas). `Render` emite solo los atributos que existen: una celda sin `FG`/`BG` conserva el fondo de la terminal, lo que permite mostrar su acrílico.
- `internal/tui/bigfont`: fuente 7×5 para `0-9`, `A-Z` y `: ' ! . - ?`; dibuja con gradiente por fila y sombra, y tiene un modo proporcional para las palabras de celebración (recorta los huecos laterales; los dígitos siguen monoespaciados).
- `internal/tui/theme`: tabla de las 13 paletas indexada por los IDs de `config`, `Get` con fallback al default y utilidades de mezcla/lerp, incluidos `Luminance`, `Contrast` e `Ink` para adaptar la tinta al fondo de la terminal. `internal/tui/themepicker.go` contiene el modal y su preview; el aviso de actualización usa un barrido accent→accent2 en vez de un arcoíris fijo.
- `internal/tui/stage.go`: bandas de lectura negras (`band`, `drawCenteredBand`) con Acrylic y `readable_text`; `stageColor` adapta la tinta sobre el acrílico del terminal.
- `internal/tui/notes`: extrae la sección `What's new` del body de la release, quita Markdown/HTML/ANSI/emoji y envuelve el texto a celdas; el resultado lo pinta el diálogo de actualización con scroll.
- `internal/tui/fx`: `Backdrop` y sus fondos (`aurora_veil`, `stars`, `rain`, `acrylic`), el polvo ambiental y el sistema de partículas del confeti. `Draw` es una función del tiempo y de una semilla, sin estado acumulado, para que pausar, redimensionar o redibujar no desincronice el efecto.
- `View()` de Bubble Tea devuelve `tea.NewView(canvas.Render())`; alt screen y mouse se declaran según la API v2.
- Se redibuja solo cuando hay cambios o tick: 10 Hz normal, 30 fps en celebración, 10 Hz para el polvo.
- Hot loop sin allocations por celda (buffers reutilizados); frame < 8 ms a 120×40.
- Tests de ancho: ninguna línea supera el ancho; todas las runas son de una celda.

## 15. Estructura del proyecto

```
go.mod
cmd/
  tuick-tack/main.go          # entrada: TUI sin args, daemon con --daemon, comando rápido con duración
  tuick-tack/quick.go         # tuicktack DURATION: parseo, StartQuick, presentación y errores
  tuick-tack/tui.go           # ejecutar/enfocar la TUI en el proceso actual
  tuick-tack/rsrc_windows_amd64.syso
internal/
  config/                     # load/save/validate, defaults
  duration/                   # parser
  engine/                     # timer state machine + tests
  protocol/                   # mensajes serde
  ipc/                        # server/client: named pipe (Windows), Unix socket (macOS, congelado)
  stats/                      # historial JSONL + agregados de la pestaña
  daemon/                     # wiring, sound, autostart, logging, update orchestration, quick.go y hojas _windows/_darwin (macOS congelado)
  minitimer/                  # overlay de la barra de tareas (Windows); no-op en macOS
  update/                     # release check, assets por GOOS, download + SHA-256
  updater/                    # helper de Windows que ejecuta el setup (no-op en macOS congelado)
  install/                    # registro de Inno en Windows; detección de bundle .app en macOS congelado
  instance/                   # mutex (Windows) / flock (macOS congelado) de daemon y TUI
  winproc/                    # CreateProcess oculto (Windows) y Setsid (macOS congelado)
  wt/                         # lee el perfil por defecto de Windows Terminal y abre la ventana
  termwin/                    # localizar la ventana real de la consola (Windows; no-op en macOS congelado)
  explorer/                   # abrir Downloads con el fichero seleccionado (Explorer; Finder en el port congelado)
  browser/                    # ShellExecuteW / open (macOS congelado)
  notify/                     # toasts WinRT (Windows) y osascript (macOS congelado)
  tray/                       # systray menu/menu bar, iconos, tooltip; no-op sin cgo (macOS congelado)
  tui/
    app.go                    # Bubble Tea model/update
    view.go                   # pantallas y layout
    stats.go                  # pestaña de estadísticas y sus gráficas
    settings.go               # entrada común a los ajustes de la TUI
    themepicker.go            # selector de temas con preview en vivo
    copy/                     # todo el copy de la UI
    notes/                    # sección What's new -> líneas de una celda
    canvas/
    bigfont/
    theme/
    fx/                       # backdrops + dust + confetti
assets/
  sounds/ chime.wav marimba.wav digital.wav deep.wav pulse.wav coin.wav wave.wav blip.wav
  icon.ico                    # ICO multi-tamaño del ejecutable (winres)
  icon.png                    # máster 256 px para previews
  icon.iconset/               # entradas del .icns de macOS (congelado)
  icons/ idle.ico running.ico paused.ico finished.ico
  icons/ idle.png running.png paused.png finished.png   # menu bar de macOS (32 px, congelado)
  banner.txt                  # ASCII 2x del nombre (branding, no se embebe)
  banner-compact.txt          # ASCII 1x para terminales de 80
  banner.png                  # PNG transparente, celdas cuadradas
tools/
  gen-sounds/main.go
  gen-icons/main.go
  gen-banner/main.go          # banner desde el 5×7 de bigfont
  gen-installer/main.go       # imágenes de marca del asistente de Inno
installer/
  tuick-tack.iss              # setup por usuario (Inno Setup 6)
  wizard-large.png            # panel de marca 164×314
  wizard-small.png            # cabecera 55×55
macos/
  Info.plist                  # bundle, LSUIElement, versión (congelado)
  launcher                    # wrapper que arranca el daemon (congelado)
  README.txt                  # Gatekeeper, datos y upgrade (congelado)
scripts/
  build.ps1                   # build de release de Windows
  build-macos.sh              # build cgo + .app universal + zip + .sha256 (congelado, manual)
winres/
  winres.json                 # icono, manifiesto y versión del ejecutable
  generate.go                 # directiva go:generate del .syso
.github/workflows/
  ci.yml                      # Windows en push/PR; job macOS solo manual
  macos.yml                   # build/paquete/adjunto macOS, solo workflow_dispatch
```

Módulo Go provisional: `tuick-tack` (local). Se puede cambiar a una ruta de GitHub al publicar.

## 16. Build y distribución

- `scripts/build.ps1 -Version <ver>` (por defecto `dev`):
  1. comprobar `go`;
  2. `go generate ./assets` (sonidos, iconos y banner) y `go generate ./tools/gen-installer` (imágenes del asistente);
  3. `go generate ./winres` (icono y metadatos del .exe; si falla, sigue con el `.syso` ya commiteado);
  4. `go test ./...`; `go vet ./...`; comprobar `gofmt -l`;
  5. `go build -trimpath -ldflags "-s -w -X ...Version=<ver>" -o dist/tuick-tack.exe ./cmd/tuick-tack`;
  6. borrar cualquier `dist/tuick-tack-tray.exe` obsoleto;
  7. generar `dist/SHA256SUMS.txt` y mostrar la versión.
- `-Installer` (requiere una versión numérica y Inno Setup 6/`ISCC.exe`):
  8. compilar `installer/tuick-tack.iss` con `/DAppVersion=<ver sin v>` y `/DRepoRoot=<repo>`;
  9. verificar `dist/tuick-tack-setup.exe` e incluirlo en `SHA256SUMS.txt`.
- El setup es por usuario (`PrivilegesRequired=lowest`), instala en `{userdocs}\tuick-tack`, crea el acceso al menú Inicio y, como tarea opcional, el del escritorio; registra el desinstalador y conserva un autostart existente incluso en una actualización silenciosa (`InitializeSetup` + `CurStepChanged`). `[Run]` no lanza la app en modo silencioso: la reabre el helper.
- `tools/gen-installer` genera las dos imágenes de marca del asistente (`wizard-large.png` 164×314 con el icono, `12:30` en el 5×7 y el wordmark; `wizard-small.png` 55×55) desde `assets/icon.png` y una paleta de marca Midnight fija, no del tema activo. `go generate ./...` las regenera sin cambiar la identidad visual.
- `go-winres` genera un único `rsrc_windows_amd64.syso` desde `winres/winres.json` (icono multi-tamaño `assets/icon.ico`, manifiesto y versión); el `.syso` se commitea para que `go build` funcione sin regenerarlo. El script no reescribe `winres.json`: antes de una release hay que actualizar `FileVersion`/`ProductVersion` a la versión y regenerar el `.syso` (la versión del setup sale de `-Version`).
- `tools/gen-banner` genera `assets/banner.txt` (2x, 118 columnas), `assets/banner-compact.txt` (1x, 59) y `assets/banner.png` (celdas cuadradas) desde el mismo 5×7 de `bigfont` que el countdown. El PNG es transparente y el banner no se embebe en el ejecutable.
- Windows: `CGO_ENABLED=0`; no se necesita compilador C. Inno Setup solo se usa en build; el ejecutable no lo necesita para arrancar.
- Entrega Windows: carpeta `dist/` con `tuick-tack.exe`, `tuick-tack-setup.exe` (con `-Installer`) y `SHA256SUMS.txt`. Sin firma; SmartScreen puede avisar.
- **macOS (port congelado, manual):** `scripts/build-macos.sh build -version <ver> -arch <arm64|amd64>` compila con `CGO_ENABLED=1` (systray/cgo) y `-trimpath`; `package` combina las dos arquitecturas con `lipo`, monta `Tuick-Tack.app` desde `macos/Info.plist`, `macos/launcher` y `assets/icon.iconset`, firma ad-hoc binario y bundle, verifica con `codesign`, y escribe `dist/tuick-tack-macos-universal.zip`, `tuick-tack-macos-universal.zip.sha256` y `dist/SHA256SUMS.txt` (solo el zip). Un `CGO_ENABLED=0 GOOS=darwin go build ./...` debe compilar el fallback sin menu bar.
- La compilación real con cgo y el empaquetado se hacen en macOS o en un dispatch manual del workflow; el CI normal no compila macOS. `go generate ./...` incluye winres e Inno: no ejecutarlo en macOS ni en CI. `go generate ./assets` genera también los PNG de 32 px de la bandeja/menu bar.
- **Release Windows:** los dos `.exe` y `SHA256SUMS.txt` se publican con `gh release create`. El workflow `macos.yml` no se despacha en la release normal. Solo si se pide una release macOS, se despacha a mano con `tag=vX.Y.Z`, compila el commit del tag, verifica el zip y lo adjunta con su `.sha256` a una release existente; nunca crea la release. Firma de código/notarización fuera de alcance: la app es ad-hoc y Gatekeeper puede avisar en una descarga del navegador.
- `tuick-tack --version`; `tuick-tack --check-updates` (una comprobación de release y sale); `tuick-tack --install-startup` / `--uninstall-startup` escriben el autostart del propio ejecutable (registro en Windows; LaunchAgent en el port macOS congelado). `tuick-tack DURATION` inicia un countdown con los mismos formatos que la entrada de la TUI; un argumento extra o una duración inválida falla antes de conectar y no abre la TUI ni arranca el daemon. `--apply-update` es interno del helper de Windows y no se documenta como CLI de usuario.
- README: requisitos, build, uso, teclas, presets, autostart, instalador/zip, actualizaciones, arquitectura, troubleshooting y licencia.

## 17. Tests y QA

### Automáticos

- `duration`: tabla de formatos válidos/inválidos, clamps.
- `config`: defaults, carga/guardado, corrupto → backup, migraciones v16 (Acrylic con bandas apagadas), v17 (Free Ends) y v18 (fondos retirados), validación de presets y preferencias.
- `engine`: reloj falso; start/pause/resume/adjust/finish una vez/replace/restart; `finish_seq`.
- `protocol`: round-trip JSON, versión, errores, comandos de sonido y volumen, `set_background` válido/inválido y compatibilidad con un `config` viejo sin el campo, `set_readable_text` válido/sin `enabled` y `readable_text` puntero (presente/ausente), `quick_countdown` puntero (presente/ausente), `set_quick_countdown` válido/inválido, `start_quick` válido y `start_quick_result`, `toggle_mini_timer` válido, compatibilidad con el campo `window` de un `hello` antiguo y rechazo de los comandos retirados, `update`, `check_update`/`update_result`, `install_update`/`download_portable`, `update_progress`, `daemon_closing` con motivo, `get_stats`/`stats` y tolerancia a tipos desconocidos.
- `stats`: alta y recarga de JSONL, rechazo de registros inválidos, líneas corruptas saltadas, respaldo de un fichero ilegible, recorte al cap, agregados (día local, hora, día de la semana, totales por rango, top de etiquetas, recientes ordenados, récords) y rachas con huecos y mañana sin sesiones.
- `ipc`: pipe de test con nombre único, handshake con `update`, start/pause/stop, broadcast, múltiples clientes, reconexión y aviso final entregado antes de cerrar el pipe; en el port macOS congelado, socket Unix con ruta corta y limpieza.
- `update`: comparación semver y pre-releases, GET contra `httptest` (200/404/403/JSON roto/timeout), `User-Agent`, assets estables/digest, asset macOS congelado y checksum `.sha256`, `body`/notas con normalización de CRLF y recorte a 16 KiB en límite de rune, descarga TLS con progreso, SHA-256 correcto e incorrecto, checksums y rechazo de URLs no HTTPS.
- `install`: nombre visible, `InstallLocation`/`DisplayIcon`/`UninstallString`, comparación de rutas y detección del `.app` en `/Applications`/`~/Applications`.
- `updater`: copia del helper a un directorio temporal; en el port macOS congelado `Apply`/`Spawn` devuelven unsupported y `UpdateDir` apunta al caché; el lanzamiento real del setup se prueba a mano.
- `notify`: construcción del `Notification` (AUMID, título, cuerpo, URL de activación, duración) y validación; en el port macOS congelado, los argumentos de `osascript`; el COM real se prueba a mano.
- `browser`: solo `https`, rechazo de `http`, `file` y `javascript`.
- `canvas`/`bigfont`: dimensiones, clipping, ancho de runas, gradiente; `Render` de celdas transparentes (sin `FG`/`BG` no emite color, con reset al volver a una celda vacía) y `Dim` que solo toca colores presentes.
- `fx`: RNG con semilla, física, caducidad, sin NaN, límites; fondos deterministas, sin runas anchas, resize y contraste para los 13 temas; estrellas y Aurora Veil animados; Acrylic permite dejar el canvas intacto y transparente.
- `theme`: tabla completa (todos los IDs de `config.Themes` tienen paleta), fallback al default, seis colores de confeti y contraste WCAG de text/muted/accent/accent2/warn/danger contra bg y panel. `tui`: selector de temas con preview, cancelación, aplicación, offline, rueda/click, broadcast de config y render a 48×22/80×24/120×40.
- `daemon`: nombres de mutex y `TUIRunning` (crear/consultar/liberar) con un pipe único; persistencia de `set_background`, `set_readable_text`, `set_quick_countdown` y `mini_timer`; `start_quick` con daemon cerrado/inyectado, modo persistido tras reiniciar, rechazo atómico de `running`/`paused` sin cambios, `busy` durante update, dos peticiones concurrentes donde solo una arranca, reemplazo de `finished` y respuesta con el modo al solicitante; parseo y migración del valor de autostart; catálogo de sonidos, escalado PCM y caché; caché de la release (incluidas las notas) y comprobación manual (up to date / available / failed) contra `httptest`; notificación inyectada solo para la bandeja; `Quit` idempotente y marcado como cierre pedido por el usuario; payload con capacidades setup/portable y notas; rechazos de instalación (`unavailable`, `busy`, `unsupported`, `timer_active`) y descarga+spawn con un `spawnUpdater` inyectado; historial con reloj inyectado: completed/stopped/replaced, pausas acumuladas, ajustes en el planificado, `onFinish` repetido no duplica y `get_stats` sale del store.
- `minitimer`: matriz de visibilidad (activado, estado, barra visible/horizontal, fullscreen, TUI con foco, flyout del shell); ventana de 10 s del finished, que se reabre con un `FinishSeq` nuevo y se limpia al salir del estado; layout y DPI (3/4/5/6 px por celda, 140×41 a 100 %), con padding de 2 celdas que baja a 1 en barras cortas y conserva 2 px de holgura; animación de apertura/cierre (estado de fade con smoothstep, rearme del mismo destino sin reiniciar el plazo, inversión a mitad sin salto, snap para el camino sin animación y subida de 2 celdas recortada al hueco de la barra); tinte de hover (sin hover conserva panel/borde; con amounts 0/0.5/1 y clamp aplica las mezclas del accent); texto MM:SS y H:MM:SS, y `DONE!` proporcional al terminar (cabe en la rejilla base); progreso 0..1 con clamp y lleno al terminar; paleta por tema y estado; render del tiempo o la palabra y la barra sin salirse de la rejilla; explosión de confeti del fin (una vez por `FinishSeq`, solo en finished, 28 piezas en dos oleadas, destello del panel/borde, determinista sin RNG, ligada a la barra centrada y dentro de la rejilla).
- `cmd/tuick-tack`: argumentos inválidos/extra rechazados antes de conectar; modos `open_tui` y `background` (confirmación en background, sin abrir TUI; en open_tui ejecutar en la pestaña o enfocar la TUI existente); errores del daemon (`timer_active`, `busy`, daemon viejo y fallo genérico); `manageTUI` enfoca sin duplicar, imprime el aviso si falla el foco y sigue tras un error de lock.
- `tui`, Settings: enlace visible y clicable en los cuatro estados y en la ayuda, a 48×22/80×24/120×40; `c`, navegación por teclado y ratón, retorno al foco original, vuelta/cancelación de vistas previas y cierre al presentar una celebración nueva; `set_quick_countdown` por teclado y ratón y valor confirmado por el broadcast; caída de capacidades sin cerrar el panel central, apertura sin conexión y bloqueo en compacto.
- `tui`, pantalla principal: layouts sin runas anchas en 48×22/80×24/120×40, textos de los cuatro estados, arranque por teclado y clic con duración o preset, controles en la misma posición al pausar y alineación de barra y reloj. Celebración una vez por `finish_seq`; cierre por `daemon_closing` (quit/update) sin reconexión. `M` envía `toggle_mini_timer` y se anuncia en Help; modal de sonido; `termwin` se prueba a mano por depender de la ventana real.
- `tui`, fondos: `b` cicla con toast, persistencia y fallback con daemon viejo; layout sin runas anchas para cada fondo en 80×24/120×40. Acrylic muestra el acrílico del perfil o usa el fondo sólido del tema, también en compacto. Bandas optativas solo con Acrylic, sin cubrir el contador, con pista cuando están apagadas; `n` persiste el valor y funciona con daemon viejo. Se comprueba la adaptación de contraste sobre un terminal claro.
- `tui`, actualizaciones: aviso de cabecera con degradado animado, flecha, fallback corto, hover y clic; `u` abre el diálogo si hay release o comprueba si no, también permite comprobar en compacto. Diálogo a 48×22/80×24/120×40 con chips de tipo (copia en uso primero, estados `Installed`/`Not installed`/`In use`/`Not in use`/`Not available`; apilados a 44 columnas), selección con `Tab`, acciones con `←`/`→`, aviso de la otra copia, confirmación si hay countdown, progreso, resultado portable y fallo. Panel `What's new`, scroll por teclado/rueda, barra de scroll, hint dinámico según ancho y assets, vuelta a 18 filas sin notas y acciones `Enter`/`g`/`Esc`.
- `tui`, estadísticas: `s` abre en idle (solo cuando no es sufijo), running, paused y finished; `25m`/`90s` siguen tecleándose; `m` mutea; `s`/`Esc` cierran. Secciones con `←/→`/`Tab`/`1..4`, `t` cicla el rango, scroll y rueda, tabs clicables, refresco al reconectar y al parar con la pestaña abierta, cierre con aviso si el daemon es viejo, estado vacío, `s` ignorada en compacto y layout sin runas anchas en 48×22/80×24/120×40.
- `tui` (macOS, congelado): `singleUpdate` muestra una sola acción `download for macOS`, sin chips ni `Tab`, con badge `Portable · Tuick-Tack.app`, textos `macOS update`/`Unzip…` y progreso `Download · Verify · Done`; `New` activa el flag y `versionFromPath` entiende el sufijo del zip; el copy de autostart dice `Start at login` y el de menú bar, `menu bar`.
- `notes`: extracción de `What's new` (incluida la apóstrofe tipográfica) y fallback al body completo; tablas, enlaces, imágenes, énfasis, code fences, blockquotes y callouts; limpieza de ANSI, controles, emojis, CJK, bidi y entidades; wrapping con sangría colgante, palabras largas y anchos 20/36/56, todo de una celda.
- Comandos: `go test ./...`, `go vet ./...`, `gofmt -l .`; desde Windows, `CGO_ENABLED=0 GOOS=darwin go build ./...` y `GOOS=darwin go vet ./...` son una comprobación opcional del port congelado, no parte del CI normal.

### Manual — Windows

1. Abrir la TUI sin daemon → se arranca solo y conecta.
2. Iniciar 1 min; pausar/reanudar desde TUI y bandeja; ajustar ±1 min.
3. Cerrar la TUI con el timer corriendo → el tooltip cuenta; a 0 suena el sonido elegido; icono alerta.
4. Abrir la TUI después → pantalla de final con confeti; `r` repite; `Enter` cierra.
5. Con la TUI cerrada, abrir la bandeja en reposo y lanzar un preset. Comprobar **Pause**, **Resume** y **Stop** al cambiar de estado, sin **Start** mientras la cuenta está activa. Al terminar, comprobar el sonido y usar **Dismiss**; repetir dejando que vuelva a `idle` automáticamente. Sin presets, **Start** no aparece. Probar el menú y submenú oscuros con ratón, flechas, `Enter` y `Esc` a 100/125/150 % y comprobar los colores del sistema en Alto contraste.
6. Añadir/editar/borrar preset → el submenú se actualiza; persistencia tras reiniciar.
7. Entradas `25`, `12:30`, `90s`, `1h30m`, inválida.
8. Settings: abrir por teclado y ratón, entrar en **Theme** y recorrer los 13 temas; cancelar y aplicar, comprobando que vuelve a la fila y que el tema aplicado persiste. Abrir **Sound**, recorrer los ocho sonidos y probar 0/5/50/80/100 %; preview con `Space`; mute. Dejar que el contador llegue a cero con Sound abierto y comprobar que se ve la celebración y suena la alarma. Probar **Start with Windows** en Settings y **Quit** en la bandeja.
9. Migrar una config antigua a v18. Comprobar que conserva sonido, volumen y presets, elimina la geometría anterior y conserva el fondo del mini timer (`tinted_acrylic` pasa a `acrylic`). Si la TUI estaba en None, ahora elige Acrylic con bandas apagadas. Los fondos retirados pasan a Aurora Veil y se conserva el estilo guardado. Comprobar el perfil acrílico, el fallback sólido y que `n` persiste y oculta la pista. Aurora Veil usa Free Ends por defecto.
10. 48×22, 80×24 y 120×40; resize durante el confeti; con una TUI abierta, el clic en la bandeja la enfoca sin abrir otra; lanzar `tuick-tack.exe` a mano también la enfoca y sale.
11. El daemon (`--daemon --hidden`) no muestra consola; la TUI sí.
12. `dist/` contiene `tuick-tack.exe` y, con `-Version … -Installer`, `tuick-tack-setup.exe`; `go test`, build y ejecución desde `dist/`.
13. Instalar con `tuick-tack-setup.exe` en `Documentos\tuick-tack`: aparece el acceso al menú Inicio y la entrada de desinstalación; el asistente enseña el panel de marca y la versión. Desinstalar deja `%APPDATA%\tuick-tack` y `%LOCALAPPDATA%\tuick-tack` intactos.
14. Actualizar por encima de una instalación existente: se conserva el autostart y la config; la versión de Aplicaciones cambia. El setup silencioso no abre el asistente ni lanza la app por su cuenta.
15. Compilar con `-Version v0.3.0 -Installer`, salir antes del daemon de la bandeja y abrir: aparece `[Update available]` junto a la marca y el clic abre el diálogo. `--check-updates` imprime el resultado. Sin red, arranca normal y no avisa de errores.
16. Pulsar `u` a 80×24 y 80×27: la línea de estado muestra `Checking for updates…`, luego un toast interno (`vX available`, `Up to date…` o `Update check failed`). El atajo se anuncia en Help y el enlace de la cabecera solo se muestra cuando hay una versión disponible.
17. Diálogo de actualización en la copia portable: el chip `Portable` sale primero como `In use` y seleccionado; `Tab` elige `Setup` (`Not installed`), aparece la línea ámbar `This is not the copy you use; settings carry over.` y la fila horizontal pasa a `install`. Si la release trae notas, el panel `What's new in vNueva` aparece con 8 líneas visibles a 80×24 y 16 a 120×40; `↑`/`↓`, `PgUp`/`PgDn`, `Home`/`End` y la rueda recorren las notas, la barra de scroll avanza y `Tab` sigue cambiando de copia sin perder la posición. Sin notas, el diálogo vuelve a 18 filas. `Enter` en `download` guarda `tuick-tack-vX.Y.Z.exe` en Descargas, muestra la ruta y `[o] open folder`; el timer sigue corriendo y la app no se cierra. En la copia instalada ocurre al revés: `Setup` primero como `Installed`, `Portable` como `Not in use`; `Enter` en `install` descarga el setup, pide confirmación si hay countdown, cierra la app, ejecuta el setup en silencio y reabre la TUI. Probar también un fallo de red y un checksum incorrecto: la versión vieja sigue.
18. Desactivar las notificaciones de Tuick-Tack o activar Focus Assist: la comprobación sigue y muestra su resultado en la TUI.
19. Abrir el diálogo de actualización a 48×22: los chips de tipo se apilan, el panel de notas muestra menos líneas y el hint cae a la forma corta; comprobar que no hay runas anchas, solapes ni texto de control con una release que tenga emojis, enlaces y tablas. Repetir con una release sin sección `What's new`: debe caer al body completo, y con una sin `body`: el diálogo vuelve a 18 filas.
20. Con la TUI abierta (con y sin timer, y con un modal abierto), pulsar **Quit** en la bandeja: la TUI sale, el icono desaparece y no reaparece un daemon. `q` sigue cerrando solo la TUI; `Shift+Q` cierra la TUI y el daemon (bandeja y mini timer incluidos) desde cualquier pantalla y sin relanzar un daemon.
21. Actualizar con un countdown corriendo: la TUI pide confirmación, el timer se pierde si se continúa y la app vuelve con el nuevo binario; la config se conserva.
22. Mover y redimensionar la ventana de la TUI: el layout se adapta al tamaño. Cerrar con `q` y reabrir desde la bandeja: la app no restaura esa geometría ni la guarda en `config.json`. Comprobar que la bandeja sigue enfocando una TUI ya abierta.
23. Estadísticas: completar, detener y reemplazar tres cuentas. Comprobar que cuentan para foco y sesiones y que la finalización usa solo completadas y detenidas. Cambiar el período desde distintas pestañas y comprobar gráficos, ranking e historial. Seleccionar días con clic y teclado, abrir sus sesiones y volver con `Esc`; repetir desde un preset. Probar el filtro de resultado y varias páginas con más de 24 sesiones. Revisar carga, filtros vacíos y desconexión a 48×22, 80×24 y 120×40, con varios temas y con un countdown corriendo. Reiniciar el daemon y comprobar que el historial sigue disponible.
24. Mini timer: comprobar que **Settings → Mini timer → Enabled** viene activado y persiste tras reiniciar el daemon. Iniciar 1 min: el widget aparece con un fundido de ~160 ms y una subida de 3–4 px sobre el hueco izquierdo de la barra con `01:00` y la barra; pausar (ámbar), reanudar y esperar al final (`DONE!`, barra llena, confeti de fin una vez); el widget se desvanece solo a los 10 s y vuelve a aparecer al iniciar otro timer. Enfocar la TUI, apagar `mini_timer` o usar Hide debe desvanecerlo del todo, sin quedarse a medias. En idle desaparece. Enfocar la TUI lo desvanece en menos de un segundo; dejarla detrás lo vuelve a mostrar. Con la TUI en una pestaña inactiva de Windows Terminal debe seguir visible. Pulsar `M` en la TUI (idle, running, paused y finished): el interruptor en Settings cambia y el widget aparece/desaparece según el estado; Help (`h`) muestra `[M] toggle mini timer`.
25. Mini timer: clic izquierdo abre/enfoca la TUI y lo desvanece; clic derecho abre Open/Pause/Resume/Stop/Hide mini timer; Hide desactiva el checkbox y persiste. Pasar el ratón: el puntero se vuelve una mano y el borde/panel se iluminan con una transición de ~160 ms (70 % accent, 6 % panel), sin activar la ventana; al salir vuelven con la misma transición. Salir y volver a entrar a mitad para comprobar que se invierte sin saltos. Las esquinas redondeadas mantienen el cursor normal fuera del widget. Comprobarlo en running/paused/finished. Probar varios temas y 100/125/150 % (sin suavizado ni solapes); auto-hide (solo con el cursor sobre la barra), fullscreen, menú Inicio/flyouts, reinicio de Explorer, multi-monitor y el posible solape con el botón de Widgets. Con **Animation effects** desactivado en Windows, el widget aparece y desaparece al instante y el hover también es inmediato; activarlo con la app abierta debe recuperar ambas animaciones sin reiniciar. En la barra superior horizontal debe seguir colocándose; en una barra vertical no debe dibujarse.
26. Quick countdown: con el daemon cerrado, ejecutar `tuicktack 5m` → arranca el daemon oculto y abre la TUI en la misma pestaña (sin relanzar ni mover la ventana) con el countdown de 5 min ya en running. Cerrar la TUI, ejecutar `tuicktack 90s` → enfoca la TUI existente y no crea otra. Con la TUI abierta en otra ventana, probar `tuicktack 1h30m` y `tuicktack 12:30`. Pulsar `c`, cambiar **Quick countdown** a `Run in background`, comprobar que `config.json` guarda `quick_countdown: "background"`, reiniciar el daemon y ejecutar `tuicktack 1m` → imprime `Started 1 min countdown.`, vuelve al prompt sin abrir/enfocar la TUI, y la bandeja, el sonido y el mini timer funcionan con sus ajustes. Con un timer running y con uno paused, ejecutar `tuicktack 5m` en ambos modos → avisa de que hay un countdown activo, sale con error y no cambia tiempo, etiqueta, estado ni historial. Probar dos invocaciones concurrentes → solo una arranca. Probar `tuicktack nope`, `tuicktack 5m extra` y `tuicktack 0s` con el daemon cerrado → error, sin daemon ni TUI. Comprobar que `[c] Settings` se ve en la pantalla principal y en Help (`h`), que `w` sigue abriendo Mini timer y que Help, Settings y sus subpaneles no tienen runas anchas ni solapes a 48×22, 80×24 y 120×40.

### Manual — macOS (port congelado; solo si se pide una release macOS)

No forma parte de la QA normal. El CI ya no compila macOS en cada push; la compilación se valida en un dispatch manual de `macos.yml`. Esta lista cubre lo que un runner headless no puede comprobar. Sin una Mac disponible, la release macOS se marca como experimental.

- [ ] Mover `Tuick-Tack.app` a `~/Applications`, abrirla con clic derecho > **Open** (o quitar la cuarentena) y confirmar que aparece el icono en el menu bar y no una ventana de terminal.
- [ ] `Open Tuick-Tack` en el menu bar abre la TUI en Terminal; una segunda TUI activa Terminal (o muestra `already open` si no puede) y no duplica el daemon.
- [ ] `Start 5 min`, `Pause`, `Resume` y `Stop` desde el menú; el título del menu bar cuenta atrás y al llegar a 0 suena el WAV y el icono cambia a alerta.
- [ ] Cambiar sonido, volumen y preview desde el menú y desde la TUI; `Sound` apagado silencia el fin.
- [ ] Cerrar la TUI y comprobar que el daemon, el countdown y el icono siguen; reabrir la TUI y ver el estado.
- [ ] `Start at login` crea `~/Library/LaunchAgents/com.juankyyy.tuick-tack.plist`, el icono aparece tras cerrar sesión y volver a entrar, y desactivarlo lo elimina. Mover la app y comprobar que el plist se reescribe al arrancar.
- [ ] **Check for updates** desde el menu bar muestra una notificación del sistema con el resultado; las notificaciones se pueden desactivar en Ajustes y el estado del menú sigue.
- [ ] Con una release real, `u` en la TUI muestra una sola acción `download for macOS`, sin chips ni `Tab`; descarga el zip en `~/Downloads`, lo verifica y Finder lo revela. Comprobar un fallo de red y un checksum incorrecto: la versión actual sigue.
- [ ] Sustituir el `.app` por el zip nuevo (cerrando antes el menu bar) y comprobar que config, historial, presets, tema y autostart se conservan.
- [ ] Config e historial en `~/Library/Application Support/tuick-tack`, caché en `~/Library/Caches/tuick-tack`.
- [ ] Los 13 temas se previsualizan con `t`, `Enter` aplica, `Esc` revierte y la elección persiste; el mini timer y el confeti usan la paleta activa.
- [ ] 48×22 (compacto), 80×24 y 120×40 con los 13 temas; sin runas anchas, solapes ni recortes; la pestaña de estadísticas se desplaza a 48×22 y 80×24.
- [ ] Intel y Apple silicon: el zip es universal (`lipo -verify_arch arm64 x86_64`) y abre en ambas; `codesign --verify --deep --strict` pasa.

### Criterios de aceptación (v1)

- [ ] El timer es preciso y el finish ocurre una sola vez.
- [ ] Pausa/reanudación exactas; ajuste ±1 min.
- [ ] La bandeja sobrevive al cierre de la TUI; clic izquierdo abre la TUI o enfoca la abierta; clic derecho abre el menú.
- [ ] Una sola TUI: el tray y una segunda ejecución del exe enfocan la ventana existente sin duplicarla.
- [ ] Los presets (5/10/15 + personalizados) se inician desde TUI y bandeja; persisten.
- [ ] Sonido de fin de 0,55–3,4 s elegible entre ocho, con volumen 0–100 y silencio; preview desde la TUI.
- [ ] La config v1 migra a v18 (digital/80, Aurora Veil, Free Ends, bandas apagadas, mini_timer y quick_countdown) y las versiones anteriores conservan sonido/volumen/presets y traducen el tema (`midnight`→Catppuccin, `ember`→Ristretto, `mono`→Vantablack), sin perder el ajuste de mini timer al venir de v6.
- [ ] `tuicktack 5m` inicia el countdown: por defecto abre la TUI en la misma pestaña o enfoca la existente; con **Settings → Quick countdown** en `Run in background` imprime la confirmación y vuelve al prompt sin abrir ni enfocar la TUI. Un timer corriendo o pausado no se reemplaza, un argumento inválido o extra falla sin abrir la TUI ni arrancar el daemon, y `quick_countdown` persiste en `config.json`.
- [ ] El mini timer viene activado, se puede apagar desde Settings, con `M` en la TUI o con Hide, y persiste; Help muestra `[M] toggle mini timer`; aparece en running/paused y durante 10 s en finished, se abre y cierra con un fundido + subida de 160 ms que respeta el ajuste de animaciones de Windows, muestra una mano y un borde accent con transición al pasar el ratón, se oculta en idle, pasado ese tiempo y con la TUI enfocada, y respeta auto-hide/fullscreen.
- [ ] El mini timer muestra el tiempo, la barra y `DONE!` al terminar, con 140×41 px de base (155 px para horas de dos dígitos), los 13 temas y bloques enteros a 100/125/150 %.
- [ ] El mini timer abre/enfoca la TUI con clic izquierdo y su menú contextual ofrece Open, Pause/Resume, Stop y Hide.
- [ ] Confeti a 0 en la TUI, una vez por final, ~6 s, sin artefactos al redimensionar.
- [ ] La UI es usable a 48×22 (modo tight), a 80×24, y se ve bien a 120×40.
- [ ] La TUI se adapta al redimensionar y, al reabrirla, respeta la geometría que el terminal elige.
- [ ] Un solo `.exe` portable; el daemon no abre consola con `--hidden`; autostart opcional funciona. El setup per-user instala, actualiza y desinstala sin admin.
- [ ] El aviso de release aparece en la TUI; el diálogo ofrece instalar con el setup o descargar el portable, verifica SHA-256, avisa si se pierde un countdown y conserva la config; la comprobación manual funciona con `u`.
- [ ] Las estadísticas registran cada sesión (completed/stopped/replaced) con sus tiempos, sobreviven al reinicio del daemon y se leen en 48×22, 80×24 y 120×40.
- [ ] Tests, vet y gofmt limpios.

### Criterios de aceptación (macOS congelado, solo para un build manual)

No son criterios de la release Windows. Solo se revisan si el usuario pide una release macOS.

- [ ] `CGO_ENABLED=0 GOOS=darwin go build ./...` y `GOOS=darwin go vet ./...` limpios desde Windows (comprobación opcional).
- [ ] El workflow manual compila con cgo, pasa tests y produce el zip universal verificado.
- [ ] El `.app` abre y muestra el menu bar; `Open Tuick-Tack` lanza la TUI; una segunda TUI no duplica el daemon.
- [ ] Sonido con `afplay`, notificación con `osascript` y autostart con LaunchAgent funcionan en una Mac.
- [ ] La actualización descarga el zip, verifica SHA-256, lo revela en Finder y no intenta instalar; `install_update` responde unsupported.
- [ ] Datos en `~/Library/Application Support` y `~/Library/Caches`; el build de macOS no usa el registro ni la config de Windows.
- [ ] Sin runas anchas en la TUI y layouts correctos a 48×22, 80×24 y 120×40.
- [ ] Gatekeeper/notarización documentados; la release se marca experimental si no hay QA en una Mac.

## 18. Hitos

| Hito | Entregable | Hecho cuando |
|---|---|---|
| **M0 · Setup + spike bandeja** | Go instalado, módulo, esqueleto, spike systray | Icono, tooltip, clic izq/dcho, menú y submenú funcionan en Windows |
| **M1 · Núcleo** | config, duration, engine, protocol + tests | `go test ./...` verde; reloj falso cubre pause/finish |
| **M2 · Daemon + IPC** | pipe, motor, sonido, instancia única, autostart | Dos clientes ven el mismo estado; sonido a 0; sin consola |
| **M3 · TUI funcional** | canvas, bigfont, layout, input, presets, modales | Se puede iniciar/pausar/ajustar/gestionar desde la TUI |
| **M4 · Estilo + celebración** | aurora, polvo, barra, confeti, finish | Confeti a 0 una vez, 30 fps, 80×24 y 120×40 |
| **M5 · Integración + release** | menú completo, iconos, abrir TUI, build, README | Criterios de aceptación completos; `dist/` listo |
| **M6 · macOS (congelado)** | capa de plataforma, menu bar, `.app` universal, update y CI manual | Build manual verificado en su día; el port queda congelado, sin release pendiente |
| **M7 · Mini timer (Windows)** | overlay de barra, config v7, toggle de bandeja, foco y auto-hide | Tests verdes y QA manual en Windows 10/11 a 100/125/150 % |
| **M8 · Biblioteca de temas** | 13 paletas, selector con preview, migración v8 | Tests verdes y QA manual de los 13 temas |

M6 no forma parte del plan activo.

## 19. Riesgos y mitigaciones

| Riesgo | Mitigación |
|---|---|
| systray se comporta raro en Windows 11 | Spike M0; fallback `energye/systray` o tray Win32 mínimo |
| API/módulo de Bubble Tea v2 cambia | Versiones pinneadas; guía de upgrade v2; sin Bubbles |
| Fuente/or glyphs no disponibles | Windows Terminal + glifos box-drawing; fallback `* + •`; tests de ancho |
| Sin dispositivo de audio | Log y continuar; alerta visual/tooltip |
| .exe sin firmar / SmartScreen | Build local; firma fuera de alcance |
| Toast nativo poco fiable | Solo se usa para el resultado de la comprobación; el fin sigue con sonido + icono + TUI |
| Pérdida del timer al reiniciar el daemon | Documentado; futura persistencia |
| Pipe/instancia duplicada | Mutex + `first pipe instance`; test |
| `go-winres` falla | Build sin icono de .exe; icono de bandeja sigue |
| GitHub no responde, proxy o rate limit | Silencio; reintento a las 6 h; la app sigue normal |
| Descarga de actualización corrupta o manipulada | SHA-256 del asset/digest; se descarta y se conserva la versión actual |
| El setup falla o Windows bloquea el reemplazo | El helper registra en `update.log`, reabre la copia anterior y avisa con un toast; el portable no se toca |
| El usuario actualiza con un countdown activo | Aviso explícito y `force` en el protocolo; el timer se pierde solo tras confirmar |
| OneDrive sincroniza `Documentos` | La carpeta de instalación es configurable en el asistente; la config sigue en AppData |
| Notificaciones de Windows desactivadas o Focus Assist | El toast de fin no se ve; el estado del temporizador sigue visible en la bandeja |
| AUMID sin acceso directo | Verificado en Windows 10/11; si Windows lo rechazara, el estado de la bandeja sigue y el error queda en el log |
| Muchas animaciones consumen CPU | 10 Hz normal, 30 fps solo celebración; presupuesto < 8 ms/frame |
| Gatekeeper bloquea el `.app` descargado | Firma ad-hoc y README con clic derecho > Open o `xattr -dr com.apple.quarantine`; sin notarización asumida |
| cgo solo compila en macOS | Build manual en macOS; el CI normal no compila macOS |
| TCC al abrir Terminal desde el menu bar | `.command` en Application Support + `open`; no se usa AppleScript |
| Autostart con la app movida | El plist se reescribe al arrancar; se recomienda `~/Applications` |
| El update no puede reemplazar el `.app` solo | Descarga + verificación + Finder; el usuario cierra la app y sustituye |
| Intel desaparece en 2027 | Binario universal ahora; decidir después |
| La barra de tareas cambia de tamaño, DPI o se reinicia Explorer | Se vuelve a localizar `Shell_TrayWnd` y se recalcula la cápsula cada 500 ms; si no hay barra horizontal, se oculta |
| El overlay tapa el botón de Widgets/tiempo | Posición fija documentada; el usuario puede ocultar el mini timer desde Settings o el menú del widget |
| El overlay mantiene viva la barra auto-oculta | Con auto-hide solo se muestra con el cursor sobre la barra; al salir se oculta |
| fullscreen, presentación o flyouts del shell | `SHQueryUserNotificationState`, foco del shell y la ventana de la TUI se comprueban antes de mostrar |
| La ventana topmost roba el foco | `WS_EX_NOACTIVATE` + `SW_*NOACTIVATE`; solo el menú contextual usa `SetForegroundWindow` para cerrarse bien |

Las filas de macOS describen el port congelado y solo aplican si se retoma un build manual.

## 20. Fuera de alcance / futuro

> Las entradas de macOS están fuera de alcance mientras el port siga congelado; el código se
> conserva para un build manual puntual.

- Varios timers y cola.
- Persistencia/restauración del timer tras reinicio o crash.
- Mini timer en macOS o en una barra nativa vertical de Windows. El Dock vertical de rustyfiles sí puede servir de anclaje.
- Toast nativo de Windows con AUMID para el fin del countdown (el aviso de actualizaciones ya usa uno).
- Hotkeys globales.
- MSIX, actualización automática sin confirmación, firma de código.
- Linux.
- Notarización y Developer ID en macOS, auto-reemplazo silencioso del `.app`, instalador/desinstalador tipo Inno y App Store/sandbox.
- Sonidos personalizados por el usuario.
- Sincronización de presets entre máquinas.
- Entrada de estadísticas en el menú de la bandeja y exportación CSV (el historial guarda `paused_ms` para futuras métricas de pausas).

## 21. Anexos

### Ejemplo de config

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
    { "id": "p15", "label": "15 min", "seconds": 900 },
    { "id": "7f3c2a1e-…", "label": "Focus", "seconds": 1500 }
  ]
}
```

### Ejemplo de mensajes

```json
// cliente → daemon
{"type":"start","seconds":300,"label":"5 min","preset_id":"p5"}
{"type":"start_quick","seconds":300,"label":"5 min"}
{"type":"set_quick_countdown","name":"background"}
{"type":"preset_add","label":"Focus","seconds":1500}
{"type":"set_sound_name","sound_name":"marimba"}
{"type":"set_volume","volume":75}
{"type":"check_update"}
{"type":"install_update","force":true}
{"type":"download_portable"}
{"type":"get_stats"}

// daemon → cliente
{"type":"hello","protocol":1,"app_version":"v0.2.0","config":{...},
 "window":{"width":140,"height":45,"position":{"x":93,"y":100}},
 "update":{"latest":"v0.3.0","url":"https://github.com/Juankyyy/tuick-tack/releases/tag/v0.3.0","setup":true,"portable":true,"notes":"## What's new in v0.3.0\n..."}}
{"type":"start_quick_result","quick_countdown":"open_tui"}
{"type":"update","latest":"v0.3.0",
 "url":"https://github.com/Juankyyy/tuick-tack/releases/tag/v0.3.0","setup":true,"portable":true,"notes":"## What's new in v0.3.0\n..."}
{"type":"update_result","current":"v0.2.0","latest":"v0.3.0",
 "url":"https://github.com/Juankyyy/tuick-tack/releases/tag/v0.3.0","setup":true,"portable":true,"notes":"## What's new in v0.3.0\n..."}
{"type":"update_progress","kind":"setup","phase":"downloading","received":1048576,"total":5596614}
{"type":"update_progress","kind":"portable","phase":"done","path":"C:\\Users\\A\\Downloads\\tuick-tack-v0.3.0.exe"}
{"type":"update_progress","kind":"portable","phase":"done","path":"/Users/A/Downloads/tuick-tack-v0.4.0-macos-universal.zip"}
{"type":"stats","stats":{"daily":[{"date":"2026-11-18","ms":1500000,"n":2}],
 "hourly":[{"ms":0,"n":0}],"weekday":[{"ms":0,"n":0}],
 "labels":[{"label":"5 min","ms":1500000,"n":2,"completed":1,"stopped":1}],
 "records":{"streak_days":4,"best_streak_days":12,"longest_ms":3000000,
  "busiest_weekday":1,"busiest_hour":14},
 "recent":[{"started_ms":1762839120000,"planned_ms":300000,"elapsed_ms":300000,
  "label":"5 min","outcome":"completed"}],
 "totals":{"all":{"sessions":9},"d7":{"sessions":2},"d30":{"sessions":9},"d90":{"sessions":9}},
 "retained":9}}
{"type":"daemon_closing","reason":"update"}
{"type":"state","status":"running","duration_ms":300000,"remaining_ms":271500,
 "label":"5 min","preset_id":"p5","finish_seq":3,"end_at_unix_ms":1762839120000}
```

### Transporte local

- Windows: `\\.\pipe\tuick-tack-<usuario>-<sesión>` — usuario saneado a `[a-z0-9_]`; sesión obtenida con `ProcessIdToSessionId`.
- macOS (port congelado): `~/Library/Caches/tuick-tack/daemon-<uid>.sock`, modo `0600`; si la ruta supera 100 bytes el daemon falla con un error claro. El socket huérfano se borra si el connect falla.
