package tui

import (
	"errors"
	"fmt"
	"image/color"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"tuick-tack/internal/buildinfo"
	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/install"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/bigfont"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

type testClock struct{ t time.Time }

func (c *testClock) Now() time.Time          { return c.t }
func (c *testClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func testModel(w, h int) (*Model, *testClock) {
	clock := &testClock{t: time.Date(2026, 11, 11, 14, 0, 0, 0, time.Local)}
	m := newModel("", clock.Now, 42)
	m.connected = true
	m.connecting = false
	m.width, m.height = w, h
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(config.Default())})
	return m, clock
}

func stripANSI(s string) string { return ansi.ReplaceAllString(s, "") }

func render(m *Model) []string {
	return strings.Split(stripANSI(m.View().Content), "\n")
}

func assertFrame(t *testing.T, m *Model, w, h int) string {
	t.Helper()
	lines := render(m)
	if len(lines) != h {
		t.Fatalf("height = %d, want %d", len(lines), h)
	}
	for i, line := range lines {
		if got := canvas.Width(line); got != w {
			t.Fatalf("line %d width = %d, want %d (%q)", i, got, w, line)
		}
		for _, r := range line {
			if !canvas.SingleCell(r) {
				t.Fatalf("line %d contains a non-single-cell rune %q", i, r)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func applyRunning(m *Model) {
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "running",
		DurationMS: 300000, RemainingMS: 271500, Label: "5 min", PresetID: "p5",
	})
}

func TestDaemonClosingExitsWithoutReconnect(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	m.reconnecting = true

	cmd := m.handleServerEvent(serverEventMsg{msg: protocol.NewDaemonClosing()})
	if cmd == nil {
		t.Fatal("daemon closing should quit the TUI")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("daemon closing should return tea.Quit")
	}
	if m.connected || m.reconnecting || !m.DaemonClosing() {
		t.Fatalf("state after closing: connected=%v reconnecting=%v closing=%v",
			m.connected, m.reconnecting, m.DaemonClosing())
	}
	if m.HasActiveTimer() {
		t.Fatal("a quit daemon leaves no timer in the tray")
	}
}

func TestQuitAllKeyClosesEverythingFromEveryScreen(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Model)
	}{
		{"idle", func(*Model) {}},
		{"running", applyRunning},
		{"paused", func(m *Model) {
			m.applyState(protocol.StateMessage{
				Type: protocol.TypeState, Status: "paused",
				DurationMS: 300000, RemainingMS: 271500, Label: "5 min", PresetID: "p5",
			})
		}},
		{"finished", func(m *Model) {
			m.applyState(protocol.StateMessage{
				Type: protocol.TypeState, Status: "finished",
				DurationMS: 300000, Label: "5 min", PresetID: "p5", FinishSeq: 1,
			})
		}},
		{"help", func(m *Model) { m.modal = modalHelp }},
		{"confirm stop", func(m *Model) { m.modal = modalConfirmStop }},
		{"confirm delete", func(m *Model) { m.modal = modalConfirmDelete }},
		{"presets", func(m *Model) { m.modal = modalPresets }},
		{"sound", func(m *Model) { m.modal = modalSound }},
		{"update", func(m *Model) { m.modal = modalUpdate }},
		{"stats", func(m *Model) { m.modal = modalStats }},
		{"compact", func(m *Model) { m.width, m.height = 40, 20 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := testModel(80, 24)
			tt.setup(m)

			cmd := press(m, 'Q', "Q")
			if cmd == nil {
				t.Fatal("Shift+Q should return a command")
			}
			if !m.QuitAll() {
				t.Fatal("Shift+Q should quit the daemon too")
			}
			if m.connected {
				t.Fatal("Shift+Q should drop the TUI connection")
			}
			if m.modal != modalNone {
				t.Fatalf("modal = %v, want none", m.modal)
			}
		})
	}
}

func TestLowercaseQOnlyClosesTheTUI(t *testing.T) {
	m, _ := testModel(80, 24)
	cmd := press(m, 'q', "q")
	if cmd == nil {
		t.Fatal("q should return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q should return tea.Quit")
	}
	if m.QuitAll() {
		t.Fatal("q should leave the daemon running")
	}
}

func TestShiftQTypesInPresetNameInsteadOfQuitting(t *testing.T) {
	m, _ := testModel(80, 24)
	m.openForm(formAdd, config.Preset{})

	if cmd := press(m, 'Q', "Q"); cmd != nil {
		t.Fatal("Shift+Q in the preset name should not return a command")
	}
	if m.QuitAll() {
		t.Fatal("Shift+Q in the preset name should not quit the daemon")
	}
	if m.modal != modalPresetForm {
		t.Fatalf("modal = %v, want the form", m.modal)
	}
	if m.form.label != "Q" {
		t.Fatalf("label = %q, want Q", m.form.label)
	}

	press(m, tea.KeyTab, "")
	if m.form.focus != 1 {
		t.Fatalf("focus = %d, want the duration", m.form.focus)
	}
	press(m, 'Q', "Q")
	if !m.QuitAll() {
		t.Fatal("Shift+Q outside the name field should quit everything")
	}
}

func TestQuitAllFailedConnectStillTriesToQuitDaemon(t *testing.T) {
	m, _ := testModel(80, 24)
	m.quitting = true

	cmd := m.handleConnected(connectedMsg{err: errors.New("handshake")})
	if cmd == nil {
		t.Fatal("a failed connect while quitting should keep trying")
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("failed-connect command = %#v, want a two-command batch", msg)
	}
	if _, ok := batch[0]().(tea.QuitMsg); !ok {
		t.Fatal("the best-effort quit should end the TUI")
	}
}

func TestQuitAllSendFailureQuitsWithoutReconnect(t *testing.T) {
	m, _ := testModel(80, 24)
	m.quitting = true
	m.connected = true

	_, cmd := m.Update(sentMsg{err: errors.New("pipe closed")})
	if cmd == nil {
		t.Fatal("a failed quit send should quit the TUI")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("a failed quit send should return tea.Quit")
	}
	if m.reconnecting || m.connected {
		t.Fatalf("state after failure: reconnecting=%v connected=%v", m.reconnecting, m.connected)
	}
}

func TestQuitAllLostConnectionQuitsWithoutReconnect(t *testing.T) {
	m, _ := testModel(80, 24)
	m.quitting = true

	cmd := m.handleServerEvent(serverEventMsg{err: errors.New("pipe closed")})
	if cmd == nil {
		t.Fatal("a lost pipe while quitting should quit the TUI")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("a lost pipe while quitting should return tea.Quit")
	}
	if m.reconnecting {
		t.Fatal("quit-all should never reconnect")
	}
}

func TestQuitAllTimeoutQuitsTheTUI(t *testing.T) {
	m, _ := testModel(80, 24)
	m.quitting = true

	_, cmd := m.Update(quitAllTimeoutMsg{})
	if cmd == nil {
		t.Fatal("the quit timeout should quit the TUI")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("the quit timeout should return tea.Quit")
	}
	if m.connected {
		t.Fatal("the quit timeout should drop the connection")
	}
	if m.reconnecting {
		t.Fatal("the quit timeout should never reconnect")
	}
}

// quitBackend records the commands that reach the daemon side of the pipe.
type quitBackend struct {
	cmds chan protocol.ClientMessage
}

func (b *quitBackend) Config() config.Config           { return config.Default() }
func (b *quitBackend) Snapshot() engine.State          { return engine.State{} }
func (b *quitBackend) Update() *protocol.UpdatePayload { return nil }
func (b *quitBackend) Command(_ *ipc.Session, msg protocol.ClientMessage) {
	b.cmds <- msg
}

func TestQuitAllSendsQuitDaemon(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 1)}
	server := ipc.NewServer(pipe, "test", backend)
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer server.Close()

	client, _, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer client.Close()

	m, _ := testModel(80, 24)
	m.pipe = pipe
	m.client = client
	m.connected = true

	cmd := press(m, 'Q', "Q")
	if !m.QuitAll() {
		t.Fatal("Shift+Q should quit the daemon too")
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("quit command = %#v, want a two-command batch", msg)
	}
	if sent, ok := batch[0]().(sentMsg); !ok || sent.err != nil {
		t.Fatalf("quit send = %#v, want a successful sentMsg", sent)
	}

	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeQuitDaemon {
			t.Fatalf("daemon got %q, want %q", got.Type, protocol.TypeQuitDaemon)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the daemon did not receive quit_daemon")
	}
}

func TestQuitAllDuringReconnectQuitsTheNewDaemon(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 1)}
	server := ipc.NewServer(pipe, "test", backend)
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer server.Close()

	client, hello, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	m, _ := testModel(80, 24)
	m.quitting = true
	cmd := m.handleConnected(connectedMsg{client: client, hello: hello})
	if cmd == nil {
		t.Fatal("a late connection while quitting should exit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("a late connection while quitting should return tea.Quit")
	}

	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeQuitDaemon {
			t.Fatalf("daemon got %q, want %q", got.Type, protocol.TypeQuitDaemon)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the daemon started during the reconnect did not receive quit_daemon")
	}
}

func TestViewIdle(t *testing.T) {
	m, _ := testModel(80, 24)
	plain := assertFrame(t, m, 80, 24)
	for _, want := range []string{"tuick·tack", "5 min", copy.T(copy.DurationField), "[p] presets", copy.T(copy.ControlsIdle)} {
		if !strings.Contains(plain, want) {
			t.Errorf("idle view missing %q", want)
		}
	}
	m.width, m.height = 120, 40
	wide := assertFrame(t, m, 120, 40)
	if !strings.Contains(wide, "10 min") || !strings.Contains(wide, "15 min") {
		t.Error("wide idle view should show all default chips")
	}
}

func TestHeaderShowsVersion(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "v0.2.0"
	defer func() { buildinfo.Version = old }()

	want := copy.T(copy.Brand) + " v0.2.0"
	for _, size := range [][2]int{{48, 24}, {80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		plain := assertFrame(t, m, size[0], size[1])
		header := strings.Split(plain, "\n")[m.layout(size[0], size[1]).headerY]
		if !strings.Contains(header, want) {
			t.Fatalf("%dx%d header missing %q: %q", size[0], size[1], want, header)
		}
	}

	m, _ := testModel(80, 24)
	l := m.layout(80, 24)
	c := canvas.New(80, 24)
	m.drawContent(c, l)
	brandX := l.x + 2
	versionX := brandX + canvas.Width(copy.T(copy.Brand)) + 1
	versionCell := c.At(versionX, l.headerY)
	if versionCell.FG != headerVersionColor(m.pal) {
		t.Fatalf("version FG = %+v, want %+v", versionCell.FG, headerVersionColor(m.pal))
	}
	if versionCell.Bold {
		t.Fatal("the version suffix should not be bold")
	}
	if c.At(brandX, l.headerY).FG == versionCell.FG {
		t.Fatal("the version suffix should be quieter than the wordmark")
	}

	// The notice still fits next to the version at the reference widths.
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release"})
	plain := assertFrame(t, m, 80, 24)
	header := strings.Split(plain, "\n")[m.layout(80, 24).headerY]
	if !strings.Contains(header, want) || !strings.Contains(header, "["+copy.T(copy.UpdateAvailable)) {
		t.Fatalf("header should keep the version and the notice: %q", header)
	}
}

func TestUpdateHintAndClick(t *testing.T) {
	m, _ := testModel(80, 24)
	url := "https://github.com/Juankyyy/tuick-tack/releases/tag/v9.9.9"
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: url})
	opened := ""
	m.openURL = func(u string) error {
		opened = u
		return nil
	}

	label := "[" + copy.T(copy.UpdateAvailable) + " " + copy.T(copy.UpdateArrow) + "]"
	plain := assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, label) {
		t.Fatalf("update notice missing:\n%s", plain)
	}
	header := strings.Split(plain, "\n")[m.layout(80, 24).headerY]
	if !strings.Contains(header, copy.T(copy.Brand)) ||
		!strings.Contains(header, label) ||
		!strings.Contains(header, "READY") {
		t.Fatalf("header = %q", header)
	}
	if strings.Index(header, copy.T(copy.Brand)) > strings.Index(header, label) {
		t.Fatalf("the notice should follow the wordmark: %q", header)
	}

	var hit *hitbox
	for i := range m.hits {
		if m.hits[i].action == hitUpdate {
			hit = &m.hits[i]
		}
	}
	if hit == nil {
		t.Fatal("the update notice has no click target")
	}
	_, _ = m.Update(tea.MouseMotionMsg{X: hit.x, Y: hit.y})
	if !m.hoverUpdate {
		t.Fatal("motion over the notice did not set the hover state")
	}
	_, _ = m.Update(tea.MouseMotionMsg{X: 0, Y: 0})
	if m.hoverUpdate {
		t.Fatal("motion away from the notice did not clear the hover state")
	}
	_, _ = m.Update(tea.MouseClickMsg{X: hit.x, Y: hit.y, Button: tea.MouseLeft})
	if m.modal != modalUpdate {
		t.Fatalf("clicking the notice opened modal %v, want the update modal", m.modal)
	}
	assertFrame(t, m, 80, 24)
	var release *hitbox
	for i := range m.hits {
		if m.hits[i].action == hitUpdateRelease {
			release = &m.hits[i]
		}
	}
	if release == nil {
		t.Fatal("the update modal has no release target")
	}
	_, _ = m.Update(tea.MouseClickMsg{X: release.x, Y: release.y, Button: tea.MouseLeft})
	if opened != url {
		t.Fatalf("opened %q, want %q", opened, url)
	}

	m.openURL = func(string) error { return errors.New("no browser") }
	m.Update(tea.MouseClickMsg{X: release.x, Y: release.y, Button: tea.MouseLeft})
	if m.toast != copy.T(copy.ErrorOpenURL) {
		t.Fatalf("toast = %q, want %q", m.toast, copy.T(copy.ErrorOpenURL))
	}

	// A build that is already current shows nothing.
	m.setUpdate(&protocol.UpdatePayload{Latest: buildinfo.Version, URL: url})
	if m.update != nil {
		t.Fatalf("same version should clear the notice: %+v", m.update)
	}
	if m.modal != modalNone {
		t.Fatal("clearing the update should close the modal")
	}
}

func TestUpdateChooserRenders(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "v0.2.0"
	defer func() { buildinfo.Version = old }()

	transition := copy.T(copy.UpdateFromTo, "v0.2.0", "v9.9.9")
	for _, size := range [][2]int{{48, 22}, {64, 24}, {80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		m.setUpdate(&protocol.UpdatePayload{
			Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true,
		})
		m.installInfo = install.Info{Installed: true, Dir: `C:\Users\A\Documents\tuick-tack`}
		m.openUpdateModal()
		plain := assertFrame(t, m, size[0], size[1])
		for _, want := range []string{
			transition, "Installed",
			"Setup", "Portable", "Not in use", "install", "github", "later",
		} {
			if !strings.Contains(plain, want) {
				t.Errorf("%dx%d update chooser missing %q:\n%s", size[0], size[1], want, plain)
			}
		}
	}

	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	m.openUpdateModal()
	plain := assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, "Portable · tuick-tack.exe") {
		t.Fatalf("portable badge missing:\n%s", plain)
	}
	if !strings.Contains(plain, "[Enter] select · [Tab] type · [g] github · [Esc] later") {
		t.Fatalf("portable hint should advertise Tab and use the select wording:\n%s", plain)
	}
	if strings.Contains(plain, "[←") || strings.Contains(plain, "[→") {
		t.Fatalf("the arrow keys must not be advertised in the hint:\n%s", plain)
	}
	if m.updateType != updateTypePortable || m.updateFocus != hitUpdatePortable {
		t.Fatalf("portable copy should start on download, type=%q focus=%v", m.updateType, m.updateFocus)
	}
	if !strings.Contains(plain, "In use") || !strings.Contains(plain, "Not installed") {
		t.Fatalf("portable type statuses missing:\n%s", plain)
	}
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdateRelease {
		t.Fatalf("missing install action should be skipped, got %v", m.updateFocus)
	}
}

func TestUpdateTypeSelection(t *testing.T) {
	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	m.installInfo = install.Info{Installed: true, Dir: `C:\Users\A\Documents\tuick-tack`}
	m.openUpdateModal()
	if m.updateType != updateTypeSetup || m.updateFocus != hitUpdateInstall {
		t.Fatalf("installed copy should start on Setup/install, type=%q focus=%v", m.updateType, m.updateFocus)
	}

	// The arrows scroll the notes; Tab is the only key that changes the copy.
	press(m, tea.KeyDown, "")
	if m.updateType != updateTypeSetup || m.updateFocus != hitUpdateInstall {
		t.Fatalf("down must not change the copy, type=%q focus=%v", m.updateType, m.updateFocus)
	}
	press(m, tea.KeyUp, "")
	if m.updateType != updateTypeSetup || m.updateFocus != hitUpdateInstall {
		t.Fatalf("up must not change the copy, type=%q focus=%v", m.updateType, m.updateFocus)
	}

	press(m, tea.KeyTab, "")
	if m.updateType != updateTypePortable || m.updateFocus != hitUpdatePortable {
		t.Fatalf("Tab should select Portable/download, type=%q focus=%v", m.updateType, m.updateFocus)
	}
	plain := assertFrame(t, m, 80, 24)
	for _, want := range []string{
		copy.T(copy.UpdateOtherShort),
		"download",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("other-copy warning missing %q:\n%s", want, plain)
		}
	}

	press(m, tea.KeyTab, "")
	if m.updateType != updateTypeSetup || m.updateFocus != hitUpdateInstall {
		t.Fatalf("Tab should return to Setup/install, type=%q focus=%v", m.updateType, m.updateFocus)
	}
	plain = assertFrame(t, m, 80, 24)
	if strings.Contains(plain, copy.T(copy.UpdateOtherShort)) {
		t.Fatalf("current-copy view should not show the other-copy warning:\n%s", plain)
	}

	// A missing asset keeps the current type visible but unavailable and starts
	// on the only type that can actually be downloaded.
	m, _ = testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Portable: true})
	m.installInfo = install.Info{Installed: true}
	m.openUpdateModal()
	if m.updateType != updateTypePortable || !strings.Contains(assertFrame(t, m, 80, 24), "Not available") {
		t.Fatalf("missing setup should fall back to Portable, type=%q", m.updateType)
	}
}

func TestUpdateTypeTab(t *testing.T) {
	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	m.installInfo = install.Info{Installed: true, Dir: `C:\Users\A\Documents\tuick-tack`}
	m.openUpdateModal()
	if m.updateType != updateTypeSetup {
		t.Fatalf("installed copy should start on Setup, got %q", m.updateType)
	}

	press(m, tea.KeyTab, "")
	if m.updateType != updateTypePortable || m.updateFocus != hitUpdatePortable {
		t.Fatalf("Tab should select Portable/download, type=%q focus=%v", m.updateType, m.updateFocus)
	}
	plain := assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, copy.T(copy.UpdateOtherShort)) {
		t.Fatalf("Tab should show the other-copy warning:\n%s", plain)
	}
	if !strings.Contains(plain, copy.T(copy.UpdateHintTab)) {
		t.Fatalf("Tab should be advertised when both copies exist:\n%s", plain)
	}

	press(m, tea.KeyTab, "")
	if m.updateType != updateTypeSetup || m.updateFocus != hitUpdateInstall {
		t.Fatalf("Tab should return to Setup/install, type=%q focus=%v", m.updateType, m.updateFocus)
	}

	// A missing setup asset is not selectable; the portable copy is the only
	// available type and the hint must not advertise Tab.
	m, _ = testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Portable: true})
	m.openUpdateModal()
	press(m, tea.KeyTab, "")
	if m.updateType != updateTypePortable {
		t.Fatalf("Tab must not select a missing setup asset, type=%q", m.updateType)
	}
	plain = assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, "Not available") {
		t.Fatalf("unavailable type status missing:\n%s", plain)
	}
	if strings.Contains(plain, copy.T(copy.UpdateHintTab)) {
		t.Fatalf("Tab must not be advertised when only one copy exists:\n%s", plain)
	}
}

func TestUpdateTypeHorizontalActions(t *testing.T) {
	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	m.installInfo = install.Info{Installed: true}
	m.openUpdateModal()
	press(m, tea.KeyTab, "")
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdateRelease {
		t.Fatalf("right should move to github, got %v", m.updateFocus)
	}
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdateLater {
		t.Fatalf("right should move to later, got %v", m.updateFocus)
	}
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdatePortable {
		t.Fatalf("right should wrap to download, got %v", m.updateFocus)
	}
	press(m, tea.KeyLeft, "")
	if m.updateFocus != hitUpdateLater {
		t.Fatalf("left should wrap to later, got %v", m.updateFocus)
	}
}

func TestUpdateGitHubShortcut(t *testing.T) {
	m, _ := testModel(80, 24)
	url := "https://github.com/Juankyyy/tuick-tack/releases/tag/v9.9.9"
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: url, Setup: true, Portable: true})
	m.openUpdateModal()
	opened := ""
	m.openURL = func(u string) error { opened = u; return nil }

	press(m, 'g', "g")
	if opened != url {
		t.Fatalf("g opened %q, want %q", opened, url)
	}
	if m.modal != modalUpdate {
		t.Fatal("opening GitHub should keep the update chooser visible")
	}

	opened = ""
	press(m, 'o', "o")
	if opened != "" {
		t.Fatalf("o should not open GitHub anymore, got %q", opened)
	}

	m.updateStep = updateStepFailed
	m.updateErr = "network"
	press(m, 'g', "g")
	if opened != url {
		t.Fatalf("g in the failure view opened %q, want %q", opened, url)
	}
}

func TestUpdateChooserArrowFocus(t *testing.T) {
	m, _ := testModel(80, 24)
	url := "https://example.test/release"
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: url, Setup: true, Portable: true})
	m.installInfo = install.Info{Installed: true, Dir: `C:\Users\A\Documents\tuick-tack`}
	m.openUpdateModal()
	if m.updateFocus != hitUpdateInstall || m.updateType != updateTypeSetup {
		t.Fatalf("installed copy should start on Setup/install, type=%q focus=%v", m.updateType, m.updateFocus)
	}
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdateRelease {
		t.Fatalf("right should focus github, got %v", m.updateFocus)
	}
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdateLater {
		t.Fatalf("right should focus later, got %v", m.updateFocus)
	}
	press(m, tea.KeyRight, "")
	if m.updateFocus != hitUpdateInstall {
		t.Fatalf("right should wrap to install, got %v", m.updateFocus)
	}
	press(m, tea.KeyLeft, "")
	if m.updateFocus != hitUpdateLater {
		t.Fatalf("left should wrap to later, got %v", m.updateFocus)
	}

	opened := ""
	m.openURL = func(u string) error { opened = u; return nil }
	m.updateFocus = hitUpdateRelease
	press(m, tea.KeyEnter, "")
	if opened != url {
		t.Fatalf("enter on github opened %q, want %q", opened, url)
	}
	if m.modal != modalUpdate {
		t.Fatal("opening GitHub should keep the chooser visible")
	}

	m.updateFocus = hitUpdateLater
	press(m, tea.KeyEnter, "")
	if m.modal != modalNone {
		t.Fatal("enter on later should close the chooser")
	}

	// Without assets the only real action is the release page; Enter must not
	// fall back to a download that does not exist.
	m, _ = testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: url})
	m.openUpdateModal()
	if m.updateFocus != hitUpdateRelease {
		t.Fatalf("release-only chooser should start on github, got %v", m.updateFocus)
	}
	opened = ""
	m.openURL = func(u string) error { opened = u; return nil }
	press(m, tea.KeyEnter, "")
	if opened != url {
		t.Fatalf("release-only enter opened %q, want %q", opened, url)
	}
}

func TestUpdateTransitionAnimation(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "v0.2.0"
	defer func() { buildinfo.Version = old }()

	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release"})

	static := canvas.New(60, 3)
	m.drawUpdateTransition(static, 0, 1, 60, false)
	for x := 0; x < 60; x++ {
		cell := static.At(x, 1)
		if cell.Ch != ' ' && cell.FG != m.pal.Muted {
			t.Fatalf("static transition cell %d is not muted: %+v", x, cell)
		}
	}

	m.animTime = 0
	first := canvas.New(60, 3)
	m.drawUpdateTransition(first, 0, 1, 60, true)
	m.animTime = 1.2
	second := canvas.New(60, 3)
	m.drawUpdateTransition(second, 0, 1, 60, true)
	changed := 0
	for x := 0; x < 60; x++ {
		a, b := first.At(x, 1), second.At(x, 1)
		if a.Ch != b.Ch {
			t.Fatalf("transition text changed between frames: %q vs %q", a.Ch, b.Ch)
		}
		if a.FG != b.FG {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("the transitioning line did not animate")
	}
}

func TestUpdateKeyOpensChooser(t *testing.T) {
	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	press(m, 'u', "u")
	if m.modal != modalUpdate || m.updateStep != updateStepChoose {
		t.Fatalf("u opened modal %v step %v", m.modal, m.updateStep)
	}
	m.width, m.height = 48, 22
	assertFrame(t, m, 48, 22)
}

func TestUpdateTimerWarning(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	m.installInfo = install.Info{Installed: true}
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	m.openUpdateModal()
	press(m, tea.KeyEnter, "")
	if m.updateStep != updateStepWarn {
		t.Fatalf("step = %v, want warning", m.updateStep)
	}
	plain := assertFrame(t, m, 80, 24)
	for _, want := range []string{"Countdown active", "will be lost", "continue", "back"} {
		if !strings.Contains(plain, want) {
			t.Errorf("warning missing %q:\n%s", want, plain)
		}
	}
	press(m, tea.KeyEscape, "")
	if m.updateStep != updateStepChoose {
		t.Fatalf("escape should return to the chooser, got %v", m.updateStep)
	}
}

func TestUpdateProgressAndPortableResult(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "v0.2.0"
	defer func() { buildinfo.Version = old }()

	m, _ := testModel(80, 24)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release", Setup: true, Portable: true})
	m.openUpdateModal()
	m.updateStep = updateStepProgress
	m.updateKind = "setup"
	m.handleUpdateProgress(protocol.NewUpdateProgress(protocol.UpdateProgressMessage{
		Kind: "setup", Phase: "downloading", Received: 42, Total: 100,
	}))
	plain := assertFrame(t, m, 80, 24)
	for _, want := range []string{
		copy.T(copy.UpdateFromTo, "v0.2.0", "v9.9.9"),
		"Downloading", "42%", "Download · Verify · Install · Reopen",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("progress missing %q:\n%s", want, plain)
		}
	}

	m.handleUpdateProgress(protocol.NewUpdateProgress(protocol.UpdateProgressMessage{
		Kind: "setup", Phase: "failed", Error: "checksum",
	}))
	if m.updateStep != updateStepFailed {
		t.Fatalf("checksum failure step = %v", m.updateStep)
	}
	failure := assertFrame(t, m, 80, 24)
	if !strings.Contains(failure, copy.T(copy.UpdateChecksum)) {
		t.Fatal("checksum failure text missing")
	}
	if !strings.Contains(failure, "[g] github") {
		t.Fatalf("failure hint should use the GitHub shortcut:\n%s", failure)
	}

	m.updateStep = updateStepProgress
	m.updateKind = "portable"
	path := `C:\Users\A\Downloads\tuick-tack-v9.9.9.exe`
	m.handleUpdateProgress(protocol.NewUpdateProgress(protocol.UpdateProgressMessage{
		Kind: "portable", Phase: "done", Received: 100, Total: 100, Path: path,
	}))
	if m.updateStep != updateStepPortableDone {
		t.Fatalf("portable step = %v", m.updateStep)
	}
	plain = assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, "Portable update saved") || !strings.Contains(plain, "tuick-tack-v9.9.9.exe") {
		t.Fatalf("portable result missing:\n%s", plain)
	}

	opened := ""
	m.openPath = func(p string) error { opened = p; return nil }
	press(m, 'o', "o")
	if opened != path {
		t.Fatalf("opened folder %q, want %q", opened, path)
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalNone {
		t.Fatal("enter should close the portable result")
	}
}

func TestUpdateClosingReason(t *testing.T) {
	m, _ := testModel(80, 24)
	cmd := m.handleServerEvent(serverEventMsg{msg: protocol.NewDaemonClosing(protocol.CloseReasonUpdate)})
	if cmd == nil {
		t.Fatal("update closing should quit the TUI")
	}
	if !m.Updating() || !m.DaemonClosing() {
		t.Fatalf("updating = %v, closing = %v", m.Updating(), m.DaemonClosing())
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("update closing should return tea.Quit")
	}
}

func TestUpdateNoticeShortensAtMinimum(t *testing.T) {
	m, _ := testModel(48, 24)
	m.setUpdate(&protocol.UpdatePayload{
		Latest: "v9.9.9",
		URL:    "https://github.com/Juankyyy/tuick-tack/releases/tag/v9.9.9",
	})
	m.state = protocol.StateMessage{Type: protocol.TypeState, Status: string(engine.Finished)}
	m.hasState = true

	plain := assertFrame(t, m, 48, 24)
	header := strings.Split(plain, "\n")[m.layout(48, 24).headerY]
	short := "[" + copy.T(copy.UpdateShort) + " " + copy.T(copy.UpdateArrow) + "]"
	long := "[" + copy.T(copy.UpdateAvailable) + " " + copy.T(copy.UpdateArrow) + "]"
	if !strings.Contains(header, short) {
		t.Fatalf("narrow header is missing the short notice: %q", header)
	}
	if strings.Contains(header, long) {
		t.Fatalf("narrow header should not use the long notice: %q", header)
	}
}

func TestUpdateColors(t *testing.T) {
	m, _ := testModel(80, 24)
	colors := m.updateColors(18)
	if len(colors) != 18 {
		t.Fatalf("colors = %d, want 18", len(colors))
	}
	for _, c := range colors {
		if c.A != 0xFF {
			t.Fatalf("alpha = %d", c.A)
		}
		spread := int(maxUint8(c.R, c.G, c.B)) - int(minUint8(c.R, c.G, c.B))
		if spread > 140 {
			t.Fatalf("color %+v is too saturated (spread %d)", c, spread)
		}
	}
	if colors[0] == colors[len(colors)-1] {
		t.Fatal("the gradient should change across the label")
	}

	m.pal = theme.Get(config.ThemeVantablack)
	for _, c := range m.updateColors(18) {
		if absInt(int(c.R)-int(c.G)) > 12 || absInt(int(c.G)-int(c.B)) > 12 {
			t.Fatalf("vantablack notice is not gray enough: %+v", c)
		}
	}

	m.pal = theme.Get(config.ThemeCatppuccin)
	m.animTime = 0
	first := m.updateColors(18)
	m.animTime = 1
	moved := m.updateColors(18)
	if first[0] == moved[0] {
		t.Fatal("the accent sweep should move with animTime")
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestUpdateNoticeInCompact(t *testing.T) {
	m, _ := testModel(40, 12)
	m.setUpdate(&protocol.UpdatePayload{Latest: "v9.9.9", URL: "https://example.test/release"})
	plain := assertFrame(t, m, 40, 12)
	if !strings.Contains(plain, copy.T(copy.UpdateAvailable)) {
		t.Fatalf("compact view is missing the notice:\n%s", plain)
	}
	if len(m.hits) != 0 {
		t.Fatalf("compact view registered %d mouse hits", len(m.hits))
	}
}

func maxUint8(v ...uint8) uint8 {
	m := v[0]
	for _, x := range v[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func minUint8(v ...uint8) uint8 {
	m := v[0]
	for _, x := range v[1:] {
		if x < m {
			m = x
		}
	}
	return m
}

func TestManualUpdateCheck(t *testing.T) {
	m, _ := testModel(80, 24)

	// Without a daemon the key reports the offline state instead of leaving a
	// spinner behind.
	press(m, 'u', "u")
	if m.checkingUpdate {
		t.Fatal("offline check should not start")
	}
	if m.toast != copy.T(copy.ErrorOffline) {
		t.Fatalf("toast = %q, want offline", m.toast)
	}

	m.connected = true
	m.checkingUpdate = true
	m.toast = ""
	plain := assertFrame(t, m, 80, 24)
	l := m.layout(80, 24)
	if line := strings.Split(plain, "\n")[l.statusY]; !strings.Contains(line, copy.T(copy.UpdateChecking)) {
		t.Fatalf("checking line = %q", line)
	}

	url := "https://github.com/Juankyyy/tuick-tack/releases/tag/v9.9.9"
	_, cmd := m.Update(serverEventMsg{msg: protocol.NewUpdateResult(protocol.UpdateResultMessage{
		Current: buildinfo.Version,
		Latest:  "v9.9.9",
		URL:     url,
	})})
	if cmd != nil {
		t.Fatalf("unexpected command after result: %v", cmd)
	}
	if m.checkingUpdate {
		t.Fatal("result did not clear the checking state")
	}
	if m.update == nil || m.update.URL != url || m.update.Latest != "v9.9.9" {
		t.Fatalf("update = %+v", m.update)
	}
	if m.toast != copy.T(copy.ToastUpdateFound, "v9.9.9") {
		t.Fatalf("toast = %q", m.toast)
	}
}

func TestManualUpdateResultUpToDate(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "v2.0.0"
	defer func() { buildinfo.Version = old }()

	m, _ := testModel(80, 24)
	m.checkingUpdate = true
	m.update = &protocol.UpdatePayload{Latest: "v1.9.0", URL: "https://example.test/old"}
	_, _ = m.Update(serverEventMsg{msg: protocol.NewUpdateResult(protocol.UpdateResultMessage{
		Current: "v2.0.0",
		Latest:  "v1.9.0",
		URL:     "https://example.test/v1.9.0",
	})})
	if m.checkingUpdate {
		t.Fatal("result did not clear the checking state")
	}
	if m.update != nil {
		t.Fatalf("up-to-date result left a notice: %+v", m.update)
	}
	if m.toast != copy.T(copy.ToastUpToDate, "v1.9.0") {
		t.Fatalf("toast = %q", m.toast)
	}

	m.checkingUpdate = true
	_, _ = m.Update(serverEventMsg{msg: protocol.NewUpdateResult(protocol.UpdateResultMessage{Error: "failed"})})
	if m.checkingUpdate || m.toast != copy.T(copy.ErrorUpdate) {
		t.Fatalf("failed result: checking=%v toast=%q", m.checkingUpdate, m.toast)
	}
}

func TestManualUpdateCheckInCompact(t *testing.T) {
	m, _ := testModel(40, 12)
	m.connected = true
	m.checkingUpdate = true
	plain := assertFrame(t, m, 40, 12)
	if !strings.Contains(plain, copy.T(copy.UpdateChecking)) {
		t.Fatalf("compact view is missing the checking line:\n%s", plain)
	}
}

func TestKeyHintsSitBelowPresets(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		gap  int
	}{
		{80, 30, 1},
		{80, 32, 2},
		{120, 40, 2},
	} {
		m, _ := testModel(tc.w, tc.h)
		l := m.layout(tc.w, tc.h)
		if got, want := l.hintY-l.chipsY, 1+tc.gap; got != want {
			t.Fatalf("%dx%d hint is %d rows under the presets, want %d", tc.w, tc.h, got, want)
		}
		if l.statusY != l.hintY-1 {
			t.Fatalf("%dx%d status row = %d, want %d", tc.w, tc.h, l.statusY, l.hintY-1)
		}
		if l.hintY >= tc.h {
			t.Fatalf("%dx%d hint row = %d, outside the frame", tc.w, tc.h, l.hintY)
		}
		lines := render(m)
		hintLine := -1
		for i, line := range lines {
			if strings.Contains(line, copy.T(copy.ControlsIdle)) {
				hintLine = i
			}
		}
		if hintLine != l.hintY {
			t.Fatalf("%dx%d hints render at row %d, want %d", tc.w, tc.h, hintLine, l.hintY)
		}
		if strings.Contains(strings.Join(lines, "\n"), copy.T(copy.HelpUpdate)) {
			t.Fatalf("%dx%d main screen should only advertise available updates", tc.w, tc.h)
		}
	}
}

func TestMinimumStageFits(t *testing.T) {
	m, _ := testModel(48, 22)
	l := m.layout(48, 22)
	if l.chipsY >= l.statusY || l.statusY >= l.hintY || l.hintY >= 21 {
		t.Fatalf("tight rows need room below the hints: chips=%d status=%d hint=%d",
			l.chipsY, l.statusY, l.hintY)
	}
	lines := render(m)
	assertFrame(t, m, 48, 22)
	if !strings.Contains(lines[l.chipsY], "5 min") {
		t.Fatalf("preset chips missing at row %d: %q", l.chipsY, lines[l.chipsY])
	}
	if !strings.Contains(lines[l.hintY], "[p] presets") {
		t.Fatalf("hints missing at row %d: %q", l.hintY, lines[l.hintY])
	}
	if !strings.Contains(lines[l.inputY], copy.T(copy.DurationField)) ||
		!strings.Contains(lines[l.inputY], copy.T(copy.StartSelectedPreset)) {
		t.Fatalf("duration and its Enter action must fit at minimum size: %q", lines[l.inputY])
	}
}

func TestCompactBelowMinimum(t *testing.T) {
	for _, tc := range []struct{ w, h int }{
		{48, 21}, {47, 22}, {40, 12}, {20, 5}, {10, 2}, {1, 1},
	} {
		m, _ := testModel(tc.w, tc.h)
		applyRunning(m)
		plain := assertFrame(t, m, tc.w, tc.h)
		if tc.w >= 5 && !strings.Contains(plain, "04:32") {
			t.Fatalf("%dx%d compact view missing the clock:\n%s", tc.w, tc.h, plain)
		}
		if tc.w >= 5 && tc.h >= 2 && !strings.Contains(plain, "5 min") {
			t.Fatalf("%dx%d compact view missing the goal:\n%s", tc.w, tc.h, plain)
		}
		if len(m.hits) != 0 {
			t.Fatalf("%dx%d compact view registered %d mouse hits", tc.w, tc.h, len(m.hits))
		}
	}
}

func TestCompactKeepsTypingAndBlocksOverlays(t *testing.T) {
	m, _ := testModel(40, 12)
	press(m, '2', "2")
	press(m, '5', "5")
	plain := assertFrame(t, m, 40, 12)
	if !strings.Contains(plain, "› 25_") {
		t.Fatalf("compact view missing the typed input:\n%s", plain)
	}
	for _, key := range []struct {
		code rune
		text string
	}{{'p', "p"}, {'v', "v"}, {'h', "h"}} {
		press(m, key.code, key.text)
		if m.modal != modalNone {
			t.Fatalf("compact mode opened modal %v with %q", m.modal, key.text)
		}
	}
	if m.input != "25h" {
		t.Fatalf("compact mode typed %q, want 25h", m.input)
	}
}

func TestCompactStopConfirmation(t *testing.T) {
	m, _ := testModel(40, 12)
	applyRunning(m)
	press(m, tea.KeyBackspace, "")
	if m.modal != modalConfirmStop {
		t.Fatalf("modal = %v, want the stop confirmation", m.modal)
	}
	plain := assertFrame(t, m, 40, 12)
	for _, want := range []string{"04:32", copy.T(copy.StopTitle), copy.T(copy.CompactStopHint)} {
		if !strings.Contains(plain, want) {
			t.Fatalf("compact confirmation missing %q:\n%s", want, plain)
		}
	}
	press(m, tea.KeyBackspace, "")
	if m.modal != modalNone {
		t.Fatal("Backspace should dismiss the compact confirmation")
	}
}

func TestCompactHidesAndRestoresModal(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'h', "h")
	if m.modal != modalHelp {
		t.Fatalf("modal = %v, want help", m.modal)
	}
	m.width, m.height = 40, 12
	plain := assertFrame(t, m, 40, 12)
	if strings.Contains(plain, copy.T(copy.HelpTitle)) {
		t.Fatal("the help overlay should be hidden in compact mode")
	}
	press(m, 'p', "p")
	if m.modal != modalHelp {
		t.Fatalf("compact keys changed the hidden modal to %v", m.modal)
	}
	m.width, m.height = 80, 24
	plain = assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, copy.T(copy.HelpTitle)) {
		t.Fatal("the help overlay should return when the terminal grows")
	}
}

func TestViewHasNoWindowFrame(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		for _, status := range []string{"idle", "running"} {
			if status == "running" {
				applyRunning(m)
			}
			plain := assertFrame(t, m, size[0], size[1])
			if strings.ContainsAny(plain, "╭╮╰╯┌┐└┘") {
				t.Fatalf("%dx%d %s view draws a window frame", size[0], size[1], status)
			}
		}
	}
}

func TestViewRunningPaused(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		applyRunning(m)
		plain := assertFrame(t, m, size[0], size[1])
		for _, want := range []string{"RUNNING", "5 min", "ends at", "pause", copy.T(copy.Stop), copy.T(copy.ControlsRunning)} {
			if !strings.Contains(plain, want) {
				t.Errorf("running view missing %q", want)
			}
		}
		if l := m.layout(size[0], size[1]); l.low {
			header := strings.Split(plain, "\n")[l.headerY]
			if !strings.Contains(header, "RUNNING · ends at") {
				t.Errorf("low header should put the end time alongside the state: %q", header)
			}
		}
		// The hero already shows the remaining time; the meta line must not
		// repeat it.
		if strings.Contains(plain, "remaining") {
			t.Errorf("running view should not repeat the remaining time")
		}
		m.state.Status = "paused"
		m.state.RemainingMS = 120000
		plain = assertFrame(t, m, size[0], size[1])
		for _, want := range []string{"PAUSED", "resume", "[Space] resume", copy.T(copy.ControlsPaused)} {
			if !strings.Contains(plain, want) {
				t.Errorf("paused view missing %q", want)
			}
		}
		if strings.Contains(plain, "remaining") {
			t.Errorf("paused view should not repeat the remaining time")
		}
	}
}

func TestRunningPausedKeepControlPositions(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {109, 30}, {120, 40}} {
		w, h := size[0], size[1]
		m, _ := testModel(w, h)
		applyRunning(m)
		lines := strings.Split(assertFrame(t, m, w, h), "\n")
		running := m.layout(w, h)
		if running.barY >= running.labelY || running.labelY >= running.controlsY || running.hintY >= h-1 {
			t.Fatalf("%dx%d running rows overlap or are out of bounds: %+v", w, h, running)
		}
		heroW := m.drawHero(canvas.New(w, h), running)
		bar := []rune(lines[running.barY])
		left := (w - heroW) / 2
		if bar[left] != '█' || bar[left+heroW-1] != '░' ||
			strings.ContainsAny(string(bar[:left])+string(bar[left+heroW:]), "░█┆") {
			t.Fatalf("%dx%d progress bar does not match the centered clock: %q", w, h, bar)
		}
		hits := append([]hitbox(nil), m.hits...)
		m.state.Status = string(engine.Paused)
		assertFrame(t, m, w, h)
		if paused := m.layout(w, h); paused != running {
			t.Fatalf("%dx%d pause moved the timer layout: %+v -> %+v", w, h, running, paused)
		}
		for i, hit := range hits {
			if hit.y == running.controlsY && m.hits[i] != hit {
				t.Fatalf("%dx%d pause moved a button: %+v -> %+v", w, h, hit, m.hits[i])
			}
		}
	}
}

func TestViewFinishedAndCelebrationOnce(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, RemainingMS: 0, Label: "Deep work", FinishSeq: 1,
	})
	if !m.celebrating {
		t.Fatal("finish should start the celebration")
	}
	if m.confetti == nil || m.confetti.Count() != 110 {
		t.Fatalf("confetti count = %d, want 110", m.confetti.Count())
	}
	plain := assertFrame(t, m, 80, 24)
	// The header keeps the status copy; the hero word is drawn in blocks, so
	// its literal text never appears in the frame.
	for _, want := range []string{"TIME'S UP!", "Deep work completed · 5 min", copy.T(copy.RepeatHint), "close", copy.T(copy.ControlsFinished)} {
		if !strings.Contains(plain, want) {
			t.Errorf("finished view missing %q", want)
		}
	}
	if !validFinishWord(m.finishWord) {
		t.Errorf("finish word %q is not one of the celebration words", m.finishWord)
	}

	// The same finish_seq must not celebrate twice, even after the animation.
	m.celebrating = false
	m.confetti = nil
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, Label: "5 min", FinishSeq: 1,
	})
	if m.celebrating {
		t.Fatal("duplicate finish_seq started a second celebration")
	}

	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 600000, Label: "10 min", FinishSeq: 2,
	})
	if !m.celebrating {
		t.Fatal("a new finish_seq should celebrate")
	}
}

func validFinishWord(word string) bool {
	for _, key := range copy.HeroFinishedChoices {
		if copy.T(key) == word {
			return true
		}
	}
	return false
}

func TestFinishWordStaysForTheFinish(t *testing.T) {
	m, _ := testModel(120, 40)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
	})
	word := m.finishWord
	if word == "" {
		t.Fatal("finish did not pick a celebration word")
	}
	m.celebrating = false
	m.confetti = nil
	first := assertFrame(t, m, 120, 40)
	second := assertFrame(t, m, 120, 40)
	if first != second {
		t.Fatal("the finished frame changed between renders")
	}
	if m.finishWord != word {
		t.Fatalf("word changed from %q to %q while the finish stood", word, m.finishWord)
	}
}

func TestFinishWordsVaryAndNeverRepeat(t *testing.T) {
	m, _ := testModel(120, 40)
	applyRunning(m)
	seen := map[string]bool{}
	prev := ""
	for seq := int64(1); seq <= 12; seq++ {
		m.applyState(protocol.StateMessage{
			Type: protocol.TypeState, Status: "finished",
			DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: seq,
		})
		word := m.finishWord
		if !validFinishWord(word) {
			t.Fatalf("finish %d picked %q, not a celebration word", seq, word)
		}
		if word == prev {
			t.Fatalf("finish %d repeated %q", seq, word)
		}
		seen[word] = true
		prev = word
	}
	if len(seen) < 4 {
		t.Fatalf("only %d distinct words in 12 finishes: %v", len(seen), seen)
	}
}

func TestCountdownScaleFitsAvailableWidth(t *testing.T) {
	for _, tc := range []struct {
		name      string
		width     int
		height    int
		input     string
		text      string
		wantScale int
	}{
		{"wide and short", 109, 24, "", "00:00", 2},
		{"minimum size", 48, 22, "", "00:00", 1},
		{"minimum size with two-digit hours", 48, 22, "24h", "24:00:00", 1},
		{"last low height", 80, 26, "", "00:00", 2},
		{"first tall height", 80, 27, "", "00:00", 2},
		{"tall and narrow with two-digit hours", 48, 27, "24h", "24:00:00", 1},
		{"one column too narrow", 65, 40, "", "00:00", 1},
		{"hour preview fits", 90, 28, "2h", "2:00:00", 2},
		{"hour preview needs smaller scale", 80, 28, "2h", "2:00:00", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := testModel(tc.width, tc.height)
			m.input = tc.input
			lines := strings.Split(assertFrame(t, m, tc.width, tc.height), "\n")
			l := m.layout(tc.width, tc.height)
			minX, maxX := tc.width, -1
			wantH := bigfont.GlyphH
			want := bigfont.Width(tc.text, tc.wantScale)
			if tc.height <= 26 && bigfont.Width(tc.text, 1) > tc.width-8 {
				wantH = bigfont.ShortH
				want = bigfont.WidthShort(tc.text, false)
			}
			if tc.height <= 26 {
				gap := 1
				if wantH == bigfont.GlyphH {
					gap++ // the extra shadow row sits before the blank row
				}
				if l.inputY-l.heroY != wantH+gap+2 || l.hintY >= tc.height-1 {
					t.Fatalf("low layout lost its spacing: %+v", l)
				}
				if l.chipsY != l.inputY+1 || l.hintY != l.chipsY+2 || l.statusY != l.chipsY+1 {
					t.Fatalf("shortcuts should sit one separator row below the presets: %+v", l)
				}
			}
			if l.barY >= 0 || strings.ContainsAny(strings.Join(lines, "\n"), "░┆") {
				t.Fatal("idle preview should not have a progress bar")
			}
			if l.heroH != wantH {
				t.Fatalf("clock uses %d rows, want %d", l.heroH, wantH)
			}
			for _, line := range lines[l.heroY : l.heroY+l.heroH] {
				for x, r := range []rune(line) {
					if r == '█' || r == '▀' || r == '▄' {
						minX = min(minX, x)
						maxX = max(maxX, x)
					}
				}
			}
			if got := maxX - minX + 1; got != want {
				t.Fatalf("%q spans %d columns at %dx%d, want %d", tc.text, got, tc.width, tc.height, want)
			}
		})
	}
}

func TestLowLayoutIdleGradientAndStatus(t *testing.T) {
	for _, size := range [][2]int{{109, 24}, {48, 22}} {
		w, h := size[0], size[1]
		m, _ := testModel(w, h)
		l := m.layout(w, h)
		c := canvas.New(w, h)
		heroW := m.drawHero(c, l)
		// The first and last rows of the first zero both begin with one
		// blank glyph column and then ink.
		scale := heroW / bigfont.Width("00:00", 1)
		x := (w-heroW)/2 + scale
		top := c.At(x, l.heroY)
		bottom := c.At(x, l.heroY+l.heroH-1)
		if top.Ch != '█' || bottom.Ch != '█' ||
			theme.Luminance(top.FG)-theme.Luminance(bottom.FG) < 0.2 ||
			theme.Contrast(bottom.FG, m.pal.BG) < stageDimContrast {
			t.Fatalf("%dx%d: idle digits should have a visible, legible gradient, got %+v to %+v", w, h, top, bottom)
		}

		if line := render(m)[l.statusY]; strings.Contains(line, copy.T(copy.UpdateChecking)) {
			t.Fatalf("%dx%d: unexpected update notice: %q", w, h, line)
		}
		m.checkingUpdate = true
		lines := render(m)
		if !strings.Contains(lines[l.statusY], copy.T(copy.UpdateChecking)) ||
			!strings.Contains(lines[l.hintY], copy.T(copy.HelpSettings)) {
			t.Fatalf("%dx%d: status and shortcuts should fit on adjacent rows", w, h)
		}
	}
}

func TestLowLayoutIdleGradientOnLightTerminal(t *testing.T) {
	m := lightStageModel(t)
	m.cfg.ReadableText = false
	for _, grey := range []uint8{0x77, 0xff} {
		m.termBG = color.RGBA{R: grey, G: grey, B: grey, A: 0xff}
		for _, size := range [][2]int{{109, 24}, {48, 22}} {
			w, h := size[0], size[1]
			l := m.layout(w, h)
			c := canvas.New(w, h)
			heroW := m.drawHero(c, l)
			scale := heroW / bigfont.Width("00:00", 1)
			x := (w-heroW)/2 + scale
			top := c.At(x, l.heroY).FG
			bottom := c.At(x, l.heroY+l.heroH-1).FG
			shadow := theme.Scale(m.termBG, 0.94)
			if theme.Luminance(top) <= theme.Luminance(bottom) ||
				theme.Contrast(top, bottom) < 1.3 ||
				theme.Contrast(top, shadow) < stageDimContrast ||
				theme.Contrast(bottom, shadow) < stageDimContrast {
				t.Fatalf("%dx%d over #%02x%02x%02x: gradient from %+v to %+v must be visible and legible",
					w, h, grey, grey, grey, top, bottom)
			}
		}
	}
}

func TestFinishedWordUsesWideScale(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {106, 30}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		applyRunning(m)
		m.applyState(protocol.StateMessage{
			Type: protocol.TypeState, Status: "finished",
			DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
		})
		m.celebrating = false
		m.confetti = nil
		plain := assertFrame(t, m, size[0], size[1])
		lines := strings.Split(plain, "\n")
		l := m.layout(size[0], size[1])
		minX, maxX := size[0], -1
		for _, line := range lines[l.heroY : l.heroY+bigfont.GlyphH] {
			for x, r := range []rune(line) {
				if r == '█' {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		want := bigfont.WidthProportional(m.finishWord, 2)
		if got := maxX - minX + 1; got != want {
			t.Fatalf("%q spans %d columns at %dx%d, want %d", m.finishWord, got, size[0], size[1], want)
		}
	}
}

func TestEveryHeroWordFitsAtHundredColumns(t *testing.T) {
	m, _ := testModel(100, 30)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
	})
	m.celebrating = false
	m.confetti = nil
	for _, key := range copy.HeroFinishedChoices {
		word := copy.T(key)
		m.finishWord = word
		plain := assertFrame(t, m, 100, 30)
		lines := strings.Split(plain, "\n")
		l := m.layout(100, 30)
		minX, maxX := 100, -1
		for _, line := range lines[l.heroY : l.heroY+bigfont.GlyphH] {
			for x, r := range []rune(line) {
				if r == '█' {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		want := bigfont.WidthProportional(word, 2)
		if want > 92 {
			t.Fatalf("%q is %d columns at 2x, want at most 92", word, want)
		}
		if got := maxX - minX + 1; got != want {
			t.Fatalf("%q spans %d columns at 100x30, want %d", word, got, want)
		}
	}
}

func TestFinishAutoClosesAfterTenSeconds(t *testing.T) {
	m, clock := testModel(120, 40)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
	})
	if !m.finishAutoArmed {
		t.Fatal("a new finish should arm the automatic close")
	}
	clock.Advance(9 * time.Second)
	m.handleTick()
	if !m.finishAutoArmed {
		t.Fatal("the celebration closed before ten seconds")
	}
	clock.Advance(time.Second)
	m.handleTick()
	if m.finishAutoArmed {
		t.Fatal("the automatic close did not fire at ten seconds")
	}
	if m.celebrating || m.confetti != nil {
		t.Fatal("the automatic close left the celebration running")
	}
	// The test model has no IPC client, so send() reports the disconnect; that
	// proves the dismiss was attempted.
	if m.toast != copy.T(copy.ErrorOffline) {
		t.Fatalf("automatic dismiss was not sent: toast = %q", m.toast)
	}
	m.toast = ""
	m.handleTick()
	if m.toast != "" {
		t.Fatalf("automatic close repeated: toast = %q", m.toast)
	}
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 600000, RemainingMS: 0, Label: "10 min", FinishSeq: 2,
	})
	if !m.finishAutoArmed {
		t.Fatal("the next finish should re-arm the automatic close")
	}
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "running",
		DurationMS: 600000, RemainingMS: 590000, Label: "10 min", FinishSeq: 2,
	})
	if m.finishAutoArmed {
		t.Fatal("leaving the finished screen should disarm the automatic close")
	}
}

func TestFinishAutoCloseWaitsForModal(t *testing.T) {
	m, clock := testModel(120, 40)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
	})
	m.modal = modalStats
	clock.Advance(11 * time.Second)
	m.handleTick()
	if !m.finishAutoArmed {
		t.Fatal("the automatic close fired while a modal was open")
	}
	m.modal = modalNone
	m.handleTick()
	if m.finishAutoArmed {
		t.Fatal("the automatic close did not fire after closing the modal")
	}
}

func TestFinishAutoCloseCancelledByRepeat(t *testing.T) {
	m, clock := testModel(120, 40)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
	})
	clock.Advance(11 * time.Second)
	press(m, 'r', "r")
	if m.finishAutoArmed {
		t.Fatal("repeat did not disarm the automatic close")
	}
	m.toast = ""
	m.handleTick()
	if m.toast != "" {
		t.Fatalf("repeat still sent the automatic dismiss: toast = %q", m.toast)
	}
}

func TestViewCelebrationRendersConfetti(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		applyRunning(m)
		m.applyState(protocol.StateMessage{
			Type: protocol.TypeState, Status: "finished",
			DurationMS: 300000, RemainingMS: 0, Label: "5 min", FinishSeq: 1,
		})
		for i := 0; i < 20; i++ {
			m.confetti.Update(0.033)
		}
		plain := assertFrame(t, m, size[0], size[1])
		if !strings.ContainsAny(plain, "█▀▄▌▘") {
			t.Fatalf("%dx%d celebration did not draw any confetti", size[0], size[1])
		}
	}
}

func TestViewCelebrationResize(t *testing.T) {
	m, _ := testModel(80, 24)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 60000, Label: "1 min", FinishSeq: 1,
	})
	m.width, m.height = 120, 40
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	assertFrame(t, m, 120, 40)
	m.width, m.height = 80, 24
	_, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertFrame(t, m, 80, 24)
}

func press(m *Model, code rune, text string) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: code, Text: text})
	return cmd
}

func TestIdleInputKeys(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, '1', "1")
	press(m, '2', "2")
	press(m, '3', "3")
	if m.input != "123" {
		t.Fatalf("input = %q", m.input)
	}
	press(m, tea.KeyBackspace, "")
	if m.input != "12" {
		t.Fatalf("after backspace input = %q", m.input)
	}
	press(m, tea.KeyEscape, "")
	if m.input != "" {
		t.Fatalf("escape should clear input, got %q", m.input)
	}
	press(m, '9', "9")
	press(m, '0', "0")
	press(m, 's', "s")
	if m.input != "90s" {
		t.Fatalf("unit s should append, got %q", m.input)
	}
	press(m, tea.KeyEscape, "")
	press(m, 't', "t")
	if m.modal != modalTheme || m.cfg.Theme != config.DefaultTheme || m.pal.Name != config.DefaultTheme {
		t.Fatalf("t did not open the picker: modal=%v cfg=%q pal=%q",
			m.modal, m.cfg.Theme, m.pal.Name)
	}
}

func TestBackspaceCancelsPresetFormOnlyWhenFocusedFieldIsEmpty(t *testing.T) {
	for _, tt := range []struct {
		name  string
		focus int
	}{
		{"name", 0},
		{"duration", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := testModel(80, 24)
			press(m, 'p', "p")
			press(m, 'a', "a")
			m.form.focus = tt.focus
			m.form.label, m.form.duration = "A", "5"

			press(m, tea.KeyBackspace, "")
			wantName, wantDuration := "A", "5"
			if tt.focus == 0 {
				wantName = ""
			} else {
				wantDuration = ""
			}
			if m.modal != modalPresetForm || m.form.label != wantName || m.form.duration != wantDuration {
				t.Fatalf("Backspace should only erase the focused character: modal=%v name=%q duration=%q",
					m.modal, m.form.label, m.form.duration)
			}
			press(m, tea.KeyBackspace, "")
			if m.modal != modalPresets {
				t.Fatalf("Backspace on an empty field should return to presets, got %v", m.modal)
			}
		})
	}
}

func TestBackspaceReturnsFromUpdateWarning(t *testing.T) {
	m, _ := testModel(80, 24)
	m.modal, m.updateStep = modalUpdate, updateStepWarn
	press(m, tea.KeyBackspace, "")
	if m.modal != modalUpdate || m.updateStep != updateStepChoose {
		t.Fatalf("Backspace should return to update choices: modal=%v step=%v", m.modal, m.updateStep)
	}
	press(m, tea.KeyBackspace, "")
	if m.modal != modalNone {
		t.Fatalf("Backspace should close update choices, got %v", m.modal)
	}
}

func TestInvalidDurationShowsError(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, '1', "1")
	press(m, ':', ":")
	press(m, tea.KeyEnter, "")
	if m.inputErr == "" {
		t.Fatal("expected an inline error")
	}
	lines := strings.Split(assertFrame(t, m, 80, 24), "\n")
	l := m.layout(80, 24)
	if !strings.Contains(lines[l.statusY], "Use 25") || !strings.Contains(lines[l.chipsY], "5 min") {
		t.Fatal("the inline error should appear below the presets without hiding them")
	}
}

func TestIdleStartKeyboardAndMouse(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 1)}
	server := ipc.NewServer(pipe, "test", backend)
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer server.Close()
	client, _, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer client.Close()

	for _, tc := range []struct {
		name    string
		input   string
		click   hitAction
		seconds int
	}{
		{"preset with Enter", "", hitNone, 600},
		{"preset with start click", "", hitStartDuration, 600},
		{"duration with Enter", "25m", hitNone, 1500},
		{"duration with start click", "25m", hitStartDuration, 1500},
		{"preset chip after invalid duration", "1:", hitChip, 600},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := testModel(48, 22)
			m.client = client
			press(m, tea.KeyRight, "")
			for _, r := range tc.input {
				press(m, r, string(r))
			}
			if tc.click == hitChip {
				press(m, tea.KeyEnter, "")
				if m.inputErr == "" {
					t.Fatal("expected an error before selecting a preset chip")
				}
			}
			frame := assertFrame(t, m, 48, 22)
			if got := strings.Contains(frame, copy.T(copy.StartSelectedPreset)); got != (tc.input == "") {
				t.Fatalf("wrong Enter action:\n%s", frame)
			}
			var cmd tea.Cmd
			if tc.click == hitNone {
				cmd = press(m, tea.KeyEnter, "")
			} else {
				cmd = clickMainAction(t, m, tc.click, m.selected)
			}
			if cmd == nil {
				t.Fatal("no start command")
			}
			if sent, ok := cmd().(sentMsg); !ok || sent.err != nil {
				t.Fatalf("failed start: %+v", sent)
			}
			if m.input != "" || m.inputErr != "" {
				t.Fatalf("starting should clear the draft and its error: %q, %q", m.input, m.inputErr)
			}
			select {
			case got := <-backend.cmds:
				if got.Type != protocol.TypeStart || got.Seconds != tc.seconds {
					t.Fatalf("start sent %+v, want %d seconds", got, tc.seconds)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("did not receive the start command")
			}
		})
	}
}

func TestIdleStartWithoutPresets(t *testing.T) {
	m, _ := testModel(48, 22)
	m.cfg.Presets = nil
	assertFrame(t, m, 48, 22)
	if cmd := clickMainAction(t, m, hitStartDuration, 0); cmd != nil || m.inputErr != copy.T(copy.ErrorNoPreset) {
		t.Fatalf("click with neither duration nor preset should show a prompt, got %q", m.inputErr)
	}
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(config.Default())})
	if m.inputErr != "" {
		t.Fatalf("restoring presets should clear the prompt, got %q", m.inputErr)
	}
}

func clickMainAction(t *testing.T, m *Model, action hitAction, preset int) tea.Cmd {
	t.Helper()
	for _, hit := range m.hits {
		if hit.action == action && (action != hitChip || hit.index == preset) {
			_, cmd := m.Update(tea.MouseClickMsg{X: hit.x, Y: hit.y, Button: tea.MouseLeft})
			return cmd
		}
	}
	t.Fatalf("no hitbox for action %v", action)
	return nil
}

func TestModalsOpenAndClose(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'p', "p")
	if m.modal != modalPresets {
		t.Fatalf("modal = %v, want presets", m.modal)
	}
	assertFrame(t, m, 80, 24)
	press(m, 'a', "a")
	if m.modal != modalPresetForm {
		t.Fatalf("modal = %v, want form", m.modal)
	}
	assertFrame(t, m, 80, 24)
	press(m, tea.KeyEscape, "")
	if m.modal != modalPresets {
		t.Fatalf("escape should return to presets, got %v", m.modal)
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalNone {
		t.Fatalf("escape should close presets, got %v", m.modal)
	}
	press(m, 'h', "h")
	if m.modal != modalHelp {
		t.Fatalf("modal = %v, want help", m.modal)
	}
	plain := assertFrame(t, m, 80, 24)
	for _, key := range []copy.Key{
		copy.HelpStart, copy.HelpPause, copy.HelpCancel, copy.HelpRepeat,
		copy.HelpPickPreset, copy.HelpPresets, copy.HelpSound, copy.HelpMute,
		copy.HelpStats, copy.HelpUpdate, copy.HelpTheme, copy.HelpBackground,
		copy.HelpReadable, copy.HelpQuit, copy.HelpQuitAll,
	} {
		k, desc := splitHelpKey(copy.T(key))
		if !strings.Contains(plain, k) || !strings.Contains(plain, desc) {
			t.Errorf("help is missing %q", copy.T(key))
		}
	}
	if platformMiniTimer {
		k, desc := splitHelpKey(copy.T(copy.HelpMiniTimer))
		if !strings.Contains(plain, k) || !strings.Contains(plain, desc) {
			t.Errorf("help is missing %q", copy.T(copy.HelpMiniTimer))
		}
	}
	if !strings.Contains(plain, copy.T(copy.HelpFormats)) {
		t.Errorf("help is missing %q", copy.T(copy.HelpFormats))
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalNone {
		t.Fatalf("help did not close")
	}
}

func TestPresetKeyboardNavigation(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'p', "p")
	if m.presetFocus != presetFocusList {
		t.Fatalf("initial preset focus = %d, want list", m.presetFocus)
	}
	plain := assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, copy.T(copy.PresetsHint)) {
		t.Fatal("presets modal is missing the keyboard hint")
	}

	press(m, tea.KeyTab, "")
	if m.presetFocus != 0 {
		t.Fatalf("tab focus = %d, want add", m.presetFocus)
	}
	plain = assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, copy.T(copy.PresetsActionHint)) {
		t.Fatalf("action bar hint missing: %q", plain)
	}

	press(m, tea.KeyEnter, "")
	if m.modal != modalPresetForm {
		t.Fatalf("enter on add opened %v, want form", m.modal)
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalPresets {
		t.Fatalf("escape from form = %v, want presets", m.modal)
	}

	press(m, tea.KeyRight, "")
	press(m, tea.KeyRight, "")
	if m.presetFocus != 2 {
		t.Fatalf("right focus = %d, want delete", m.presetFocus)
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalConfirmDelete {
		t.Fatalf("enter on delete = %v, want confirmation", m.modal)
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalPresets || m.presetFocus != 2 {
		t.Fatalf("cancel should return to delete: modal=%v focus=%d", m.modal, m.presetFocus)
	}

	press(m, tea.KeyRight, "")
	if m.presetFocus != 3 {
		t.Fatalf("focus = %d, want defaults", m.presetFocus)
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalPresets {
		t.Fatalf("defaults should keep the modal open, got %v", m.modal)
	}
	press(m, tea.KeyRight, "")
	if m.presetFocus != 4 {
		t.Fatalf("focus = %d, want start", m.presetFocus)
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalNone {
		t.Fatalf("start should close the modal, got %v", m.modal)
	}

	press(m, 'p', "p")
	press(m, tea.KeyTab, "")
	press(m, tea.KeyDown, "")
	if m.presetFocus != presetFocusList {
		t.Fatalf("down focus = %d, want list", m.presetFocus)
	}
	if m.presetCursor != 1 {
		t.Fatalf("down cursor = %d, want 1", m.presetCursor)
	}

	press(m, tea.KeyTab, "")
	press(m, tea.KeyLeft, "")
	if m.presetFocus != 5 {
		t.Fatalf("left focus = %d, want close", m.presetFocus)
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalNone {
		t.Fatalf("close action left modal %v open", m.modal)
	}

	m.width, m.height = 120, 40
	press(m, 'p', "p")
	press(m, tea.KeyTab, "")
	assertFrame(t, m, 120, 40)
}

func TestPresetLetterShortcuts(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'p', "p")
	press(m, 'e', "e")
	if m.modal != modalPresetForm {
		t.Fatalf("e opened %v, want the edit form", m.modal)
	}
	press(m, tea.KeyEscape, "")
	press(m, 'd', "d")
	if m.modal != modalConfirmDelete {
		t.Fatalf("d opened %v, want the delete confirmation", m.modal)
	}
	press(m, tea.KeyEscape, "")
	press(m, 'a', "a")
	if m.modal != modalPresetForm {
		t.Fatalf("a opened %v, want the add form", m.modal)
	}
	press(m, tea.KeyEscape, "")
	press(m, 'r', "r")
	if m.modal != modalPresets {
		t.Fatalf("r left modal %v open", m.modal)
	}
	press(m, tea.KeyTab, "")
	press(m, tea.KeyEscape, "")
	if m.modal != modalNone {
		t.Fatalf("escape from the action bar left modal %v open", m.modal)
	}
}

func TestPresetKeyboardSkipsDisabledActions(t *testing.T) {
	m, _ := testModel(80, 24)
	m.cfg.Presets = nil
	press(m, 'p', "p")
	press(m, tea.KeyTab, "")
	if m.presetFocus != 0 {
		t.Fatalf("tab focus = %d, want add", m.presetFocus)
	}
	press(m, tea.KeyRight, "")
	if m.presetFocus != 3 {
		t.Fatalf("focus = %d, want defaults (edit/delete skipped)", m.presetFocus)
	}
	press(m, tea.KeyRight, "")
	if m.presetFocus != 5 {
		t.Fatalf("focus = %d, want close (start skipped)", m.presetFocus)
	}
	press(m, tea.KeyRight, "")
	if m.presetFocus != 0 {
		t.Fatalf("focus = %d, want add after wrapping", m.presetFocus)
	}
	plain := assertFrame(t, m, 80, 24)
	if !strings.Contains(plain, copy.T(copy.PresetsEmpty)) {
		t.Fatal("empty state not rendered")
	}
}

func TestPresetFocusClampsWhenPresetsDisappear(t *testing.T) {
	m, _ := testModel(80, 24)
	m.presetFocus = 1 // edit
	m.cfg.Presets = nil
	m.clampPresetFocus()
	if m.presetFocus != 3 {
		t.Fatalf("focus = %d, want defaults", m.presetFocus)
	}
}

func TestRunningKeys(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	press(m, tea.KeyEscape, "")
	if m.modal != modalConfirmStop {
		t.Fatalf("escape should ask for confirmation, got %v", m.modal)
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalNone {
		t.Fatal("second escape should cancel")
	}
	press(m, '+', "+")
	if m.status() != engine.Running {
		t.Fatal("adjust should not change local status without a daemon")
	}
}

func TestFinishedKeys(t *testing.T) {
	// The finished buttons are pressable targets, not direct key hints:
	// the keys are announced by the shortcuts below the buttons instead.
	for _, key := range []copy.Key{copy.RepeatHint, copy.CloseHint} {
		label := strings.ToLower(copy.T(key))
		if strings.Contains(label, "enter") || strings.HasPrefix(label, "r ") {
			t.Errorf("finished button label %q must not present itself as a direct key hint", copy.T(key))
		}
	}
	// Arrows and Tab do nothing on the finished screen: a sentinel focus
	// from the timer row must survive untouched, there is no focusable
	// row, and no finished button is painted focused.
	m := finishedModel(80, 24)
	m.controlsFocus = hitCancel
	if got := len(m.controlsActions()); got != 0 {
		t.Fatalf("finished should have no focusable controls, got %d", got)
	}
	press(m, tea.KeyRight, "")
	press(m, tea.KeyLeft, "")
	press(m, tea.KeyUp, "")
	press(m, tea.KeyDown, "")
	press(m, tea.KeyTab, "")
	if !m.celebrating {
		t.Fatal("arrows should not dismiss the celebration")
	}
	if m.controlsFocus != hitCancel {
		t.Fatalf("finished keys must not move the timer focus, got %v", m.controlsFocus)
	}
	m.hits = m.hits[:0]
	c := canvas.New(80, 24)
	m.drawContent(c, m.layout(80, 24))
	for _, hit := range m.hits {
		if hit.action != hitRepeat && hit.action != hitDismiss {
			continue
		}
		if cell := c.At(hit.x, hit.y); cell.HasBG && cell.BG == m.pal.Accent {
			t.Errorf("finished button %v should not be painted focused", hit.action)
		}
	}
	// Enter closes, like Esc.
	press(m, tea.KeyEnter, "")
	if m.celebrating {
		t.Fatal("Enter should close the celebration locally")
	}
	m = finishedModel(80, 24)
	press(m, tea.KeyEscape, "")
	if m.celebrating {
		t.Fatal("escape should close the celebration locally")
	}
	// r repeats.
	m = finishedModel(80, 24)
	press(m, 'r', "r")
	if m.celebrating {
		t.Fatal("repeat should end the celebration locally")
	}
}

func finishedModel(w, h int) *Model {
	m, _ := testModel(w, h)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 60000, Label: "1 min", FinishSeq: 1,
	})
	return m
}

func TestTimerButtonArrowKeys(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	if got := m.clampedControlsFocus(); got != hitPause {
		t.Fatalf("initial focus = %v, want the pause button", got)
	}
	for _, want := range []hitAction{hitAdjustPlus, hitAdjustMinus, hitCancel, hitPause} {
		press(m, tea.KeyRight, "")
		if got := m.clampedControlsFocus(); got != want {
			t.Fatalf("right arrow focus = %v, want %v", got, want)
		}
	}
	press(m, tea.KeyLeft, "")
	if got := m.clampedControlsFocus(); got != hitCancel {
		t.Fatalf("left arrow from pause should wrap to cancel, got %v", got)
	}
	// Enter on cancel takes the same path as a click: ask first.
	press(m, tea.KeyEnter, "")
	if m.modal != modalConfirmStop {
		t.Fatalf("Enter on cancel should open the confirmation, got %v", m.modal)
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalNone {
		t.Fatalf("escape should cancel the confirmation, got %v", m.modal)
	}
	// Space still toggles pause even with cancel focused.
	press(m, tea.KeySpace, "")
	if m.modal != modalNone {
		t.Fatal("space with cancel focused should not open the confirmation")
	}
	if m.toast != copy.T(copy.ErrorOffline) {
		t.Fatalf("space with cancel focused should toggle pause, toast = %q", m.toast)
	}
	// Enter on pause goes through togglePause, like Space.
	m.controlsFocus = hitPause
	m.toast = ""
	press(m, tea.KeyEnter, "")
	if m.toast != copy.T(copy.ErrorOffline) {
		t.Fatalf("Enter on pause should toggle pause, toast = %q", m.toast)
	}
	// A click syncs the focus for the next arrow press.
	m.performHit(hitbox{action: hitAdjustMinus})
	if m.controlsFocus != hitAdjustMinus {
		t.Fatalf("click should sync focus to %v, got %v", hitAdjustMinus, m.controlsFocus)
	}
	if got := m.clampedControlsFocus(); got != hitAdjustMinus {
		t.Fatalf("clamped focus after click = %v, want %v", got, hitAdjustMinus)
	}
	// A stale focus clamps to pause while running.
	m.controlsFocus = hitDismiss
	if got := m.clampedControlsFocus(); got != hitPause {
		t.Fatalf("foreign focus in running should clamp to pause, got %v", got)
	}
	// Entering paused resets even a focus that is valid in the same row:
	// the clamp alone would keep cancel, the reset must clear it.
	m.controlsFocus = hitCancel
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "paused",
		DurationMS: 300000, RemainingMS: 120000, Label: "5 min",
	})
	if m.controlsFocus != hitNone {
		t.Fatalf("entering paused should reset the stored focus, got %v", m.controlsFocus)
	}
	if got := m.clampedControlsFocus(); got != hitPause {
		t.Fatalf("entering paused should focus resume, got %v", got)
	}
	// Entering running from paused resets a same-row focus too.
	m.controlsFocus = hitCancel
	applyRunning(m)
	if m.controlsFocus != hitNone {
		t.Fatalf("entering running should reset the stored focus, got %v", m.controlsFocus)
	}
	if got := m.clampedControlsFocus(); got != hitPause {
		t.Fatalf("entering running should focus pause, got %v", got)
	}
	// A running-to-running snapshot keeps the focus where the user left it.
	m.controlsFocus = hitAdjustMinus
	applyRunning(m)
	if m.controlsFocus != hitAdjustMinus {
		t.Fatalf("running snapshots should keep the focus, got %v", m.controlsFocus)
	}
}

func TestControlsArrowKeysCompactNoop(t *testing.T) {
	m, _ := testModel(40, 12)
	applyRunning(m)
	m.controlsFocus = hitCancel
	press(m, tea.KeyRight, "")
	press(m, tea.KeyEnter, "")
	if m.controlsFocus != hitCancel || m.modal == modalConfirmStop {
		t.Fatalf("compact arrows must not move focus or activate (focus=%v, modal=%v)", m.controlsFocus, m.modal)
	}

	// Enter on the finished screen closes at any size, compact included.
	m = finishedModel(40, 12)
	press(m, tea.KeyEnter, "")
	if m.celebrating {
		t.Fatal("compact Enter should still close the celebration")
	}
}

func TestTimerButtonFocusStyle(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	press(m, tea.KeyRight, "") // focus +1 min
	m.hits = m.hits[:0]
	c := canvas.New(80, 24)
	m.drawContent(c, m.layout(80, 24))
	focused, other := false, false
	for _, hit := range m.hits {
		if hit.action != hitAdjustPlus && hit.action != hitPause {
			continue
		}
		cell := c.At(hit.x, hit.y)
		if hit.action == hitAdjustPlus {
			focused = cell.HasBG && cell.BG == m.pal.Accent
		} else {
			other = cell.HasBG && cell.BG == m.pal.Accent
		}
	}
	if !focused {
		t.Error("the focused +1 min button should be painted with the accent background")
	}
	if other {
		t.Error("the unfocused pause button should not use the accent background")
	}
}

func TestApplyConfig(t *testing.T) {
	m, _ := testModel(80, 24)
	cfg := config.Default()
	cfg.Theme = config.ThemeDracula
	cfg.Background = config.BackgroundRain
	cfg.Sound = false
	cfg.SoundName = config.SoundMarimba
	cfg.Volume = 35
	cfg.Presets = cfg.Presets[:1]
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	if m.pal.Name != config.ThemeDracula || m.cfg.Sound || len(m.cfg.Presets) != 1 ||
		m.cfg.Background != config.BackgroundRain || m.backdrop.Name() != config.BackgroundRain ||
		m.cfg.SoundName != config.SoundMarimba || m.cfg.Volume != 35 {
		t.Fatalf("config not applied: %+v", m.cfg)
	}
}

func TestApplyConfigKeepsLocalBackgroundForOldDaemon(t *testing.T) {
	m, _ := testModel(80, 24)
	cfg := config.Default()
	cfg.Background = config.BackgroundStars
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	if !m.backgroundSupported || m.backdrop.Name() != config.BackgroundStars {
		t.Fatalf("background not applied: supported=%v name=%q",
			m.backgroundSupported, m.backdrop.Name())
	}

	// An older daemon omits the field: keep the local choice for this session.
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeCatppuccin, Sound: true,
	}})
	if m.backgroundSupported {
		t.Fatal("a missing background should mark the daemon as unsupported")
	}
	if m.cfg.Background != config.BackgroundStars ||
		m.backdrop.Name() != config.BackgroundStars {
		t.Fatalf("missing background reset the local choice: %+v", m.cfg)
	}

	// A malformed non-empty value falls back to Aurora Veil but still marks the
	// daemon as capable: the field is present, so set_background can be sent.
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeCatppuccin, Background: "neon", Sound: true,
	}})
	if !m.backgroundSupported {
		t.Fatal("a non-empty background should mark the daemon as supported")
	}
	if m.cfg.Background != config.DefaultBackground ||
		m.backdrop.Name() != config.DefaultBackground {
		t.Fatalf("invalid background did not fall back: %+v", m.cfg)
	}
}

func TestCycleBackground(t *testing.T) {
	m, _ := testModel(80, 24)
	if m.cfg.Background != config.BackgroundAuroraVeil {
		t.Fatalf("default background = %q", m.cfg.Background)
	}
	press(m, 'b', "b")
	if m.cfg.Background != config.BackgroundStars || m.backdrop.Name() != config.BackgroundStars {
		t.Fatalf("b did not cycle to Stars: cfg=%q backdrop=%q",
			m.cfg.Background, m.backdrop.Name())
	}
	if !m.toastActive() {
		t.Fatal("cycling the background should show a toast")
	}

	// While typing a duration, b must not steal the shortcut.
	press(m, '5', "5")
	press(m, 'b', "b")
	if m.input != "5" || m.cfg.Background != config.BackgroundStars {
		t.Fatalf("input/background changed while typing: input=%q background=%q",
			m.input, m.cfg.Background)
	}
	m.input = ""

	// Running timers can change it too.
	applyRunning(m)
	press(m, 'b', "b")
	if m.cfg.Background != config.BackgroundRain {
		t.Fatalf("running b did not advance: %q", m.cfg.Background)
	}
}

func TestViewAcrylicIsTransparent(t *testing.T) {
	m, _ := testModel(80, 24)
	m.terminalAcrylic = true
	cfg := config.Default()
	cfg.Background = config.BackgroundAcrylic
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	v := m.View()
	if v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("none should leave the terminal colors alone: bg=%v fg=%v",
			v.BackgroundColor, v.ForegroundColor)
	}
	themeBG := fmt.Sprintf("48;2;%d;%d;%d", m.pal.BG.R, m.pal.BG.G, m.pal.BG.B)
	if strings.Contains(v.Content, themeBG) {
		t.Fatalf("none painted the theme background %q in the view", themeBG)
	}

	c := canvas.New(80, 24)
	m.drawBackdrop(c, 80, 24)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			cell := c.At(x, y)
			if cell.HasFG || cell.HasBG {
				t.Fatalf("none painted cell %d,%d: %+v", x, y, cell)
			}
		}
	}

	// The celebration flash must not fill the transparent background. Set a
	// real start so the flash window is active: otherwise the test would pass
	// even without the "none" guard in drawFlash.
	m.celebrating = true
	m.celebrationStart = m.now()
	c = canvas.New(80, 24)
	m.drawBackdrop(c, 80, 24)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			cell := c.At(x, y)
			if cell.HasFG || cell.HasBG {
				t.Fatalf("none painted cell %d,%d during the flash: %+v", x, y, cell)
			}
		}
	}

	// The hero keeps its original shadow even with none: it is a deliberate
	// readability element, not an ambient background.
	hero := canvas.New(80, 27)
	m.drawHero(hero, m.layout(80, 27))
	shadow := theme.Scale(m.pal.BG, 0.5)
	shadowCells := 0
	for y := 0; y < hero.H; y++ {
		for x := 0; x < hero.W; x++ {
			cell := hero.At(x, y)
			if !cell.HasBG {
				continue
			}
			if cell.BG != shadow {
				t.Fatalf("unexpected hero background at %d,%d: %+v", x, y, cell)
			}
			shadowCells++
		}
	}
	if shadowCells == 0 {
		t.Fatal("none should keep the hero shadow")
	}
}

func TestAcrylicFallbackAndReadableHint(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		w, h := size[0], size[1]
		m, _ := testModel(w, h)
		cfg := config.Default()
		cfg.Background = config.BackgroundAcrylic
		m.applyConfig(protocol.NewConfig(cfg))

		c := canvas.New(w, h)
		m.drawBackdrop(c, w, h)
		if cell := c.At(0, 0); !cell.HasBG || cell.BG != m.pal.BG {
			t.Fatalf("%dx%d unsupported acrylic must use the theme background: %+v", w, h, cell)
		}
		hint := copy.T(copy.HintEnableReadable)
		if lines := render(m); !strings.Contains(lines[m.layout(w, h).statusY], hint) {
			t.Fatalf("%dx%d missing the readable bands hint", w, h)
		}
		m.inputErr = "input error"
		if plain := assertFrame(t, m, w, h); strings.Contains(plain, hint) || !strings.Contains(plain, m.inputErr) {
			t.Fatalf("%dx%d hint should yield to input errors", w, h)
		}
		m.inputErr = ""
		cfg.ReadableText = true
		m.applyConfig(protocol.NewConfig(cfg))
		if plain := assertFrame(t, m, w, h); strings.Contains(plain, hint) {
			t.Fatalf("%dx%d hint should disappear once bands are enabled", w, h)
		}
		cfg.ReadableText = false
		cfg.Background = config.BackgroundAuroraVeil
		m.applyConfig(protocol.NewConfig(cfg))
		if plain := assertFrame(t, m, w, h); strings.Contains(plain, hint) {
			t.Fatalf("%dx%d hint should only appear with Acrylic", w, h)
		}
	}
}

func TestCompactAcrylicIsTransparent(t *testing.T) {
	m, _ := testModel(40, 12)
	m.terminalAcrylic = true
	cfg := config.Default()
	cfg.Background = config.BackgroundAcrylic
	cfg.ReadableText = false
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	c := canvas.New(40, 12)
	m.drawCompact(c, 40, 12)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if c.At(x, y).HasBG {
				t.Fatalf("compact none without bands painted a background at %d,%d", x, y)
			}
		}
	}
	v := m.View()
	if v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("compact none should leave terminal colors alone: bg=%v fg=%v",
			v.BackgroundColor, v.ForegroundColor)
	}

	// Without bands, the light stage still darkens the compact copy.
	m.termBGKnown = true
	m.termLight = true
	m.termBG = color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	c = canvas.New(40, 12)
	m.drawCompact(c, 40, 12)
	found := false
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			cell := c.At(x, y)
			if !cell.HasFG || cell.Ch == ' ' {
				continue
			}
			found = true
			if got := theme.Contrast(cell.FG, m.termBG); got < stageTextContrast {
				t.Fatalf("compact ink at %d,%d has contrast %.2f, want %.1f", x, y, got, stageTextContrast)
			}
		}
	}
	if !found {
		t.Fatal("compact light stage painted no text")
	}

	// With bands, every compact glyph sits on solid black and remains light.
	m.cfg.ReadableText = true
	c = canvas.New(40, 12)
	m.drawCompact(c, 40, 12)
	found = false
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			cell := c.At(x, y)
			if !cell.HasFG || cell.Ch == ' ' {
				continue
			}
			found = true
			if !cell.HasBG || cell.BG != readableBandBG {
				t.Fatalf("compact glyph at %d,%d has no black band: %+v", x, y, cell)
			}
			if got := theme.Contrast(cell.FG, readableBandBG); got < stageTextContrast {
				t.Fatalf("compact band ink at %d,%d has contrast %.2f", x, y, got)
			}
		}
	}
	if !found {
		t.Fatal("compact bands painted no text")
	}
}

func TestBackgroundColorMsg(t *testing.T) {
	m, _ := testModel(80, 24)
	white := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	_, _ = m.Update(tea.BackgroundColorMsg{Color: white})
	if !m.termBGKnown || !m.termLight || m.termBG != white {
		t.Fatalf("light background not stored: known=%v light=%v bg=%+v",
			m.termBGKnown, m.termLight, m.termBG)
	}
	dark := color.RGBA{R: 0x07, G: 0x0B, B: 0x14, A: 0xFF}
	_, _ = m.Update(tea.BackgroundColorMsg{Color: dark})
	if m.termLight || m.termBG != dark {
		t.Fatalf("dark background not stored: light=%v bg=%+v", m.termLight, m.termBG)
	}
	// Saturated backgrounds are classified by WCAG contrast, not HSL
	// lightness: pure blue is dark enough that white text reads better.
	for _, saturated := range []color.RGBA{
		{R: 0x00, G: 0x00, B: 0xFF, A: 0xFF},
	} {
		_, _ = m.Update(tea.BackgroundColorMsg{Color: saturated})
		if m.termLight {
			t.Fatalf("saturated background %+v was classified as light", saturated)
		}
	}
}

func TestBackgroundColorMsgNil(t *testing.T) {
	m, _ := testModel(80, 24)
	_, _ = m.Update(tea.BackgroundColorMsg{})
	if m.termBGKnown {
		t.Fatal("a nil color should not mark the terminal background as known")
	}
}

func TestViewNeverSetsTerminalColors(t *testing.T) {
	m, _ := testModel(80, 24)
	// The app paints its own background cell by cell. It must never change the
	// terminal's default colors: that would alter the user's profile and can
	// drop its acrylic or background image.
	if v := m.View(); v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("a themed background changed terminal colors: bg=%v fg=%v",
			v.BackgroundColor, v.ForegroundColor)
	}
	cfg := config.Default()
	cfg.Background = config.BackgroundAcrylic
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	if v := m.View(); v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("none changed terminal colors: bg=%v fg=%v",
			v.BackgroundColor, v.ForegroundColor)
	}
	cfg.Background = config.BackgroundAuroraVeil
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	if v := m.View(); v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("returning to a themed background changed terminal colors: bg=%v fg=%v",
			v.BackgroundColor, v.ForegroundColor)
	}
}

func lightStageModel(t *testing.T) *Model {
	t.Helper()
	m, _ := testModel(80, 24)
	m.terminalAcrylic = true
	cfg := config.Default()
	cfg.Background = config.BackgroundAcrylic
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	m.termBGKnown = true
	m.termLight = true
	m.termBG = color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	return m
}

func TestLightStagePalette(t *testing.T) {
	m := lightStageModel(t)
	white := m.termBG
	if !m.lightStage() {
		t.Fatal("none over a light terminal should use the light stage")
	}
	if got := m.stageInk(m.pal.Text, stageTextContrast); got == m.pal.Text {
		t.Fatal("body text was not darkened for the light terminal")
	}
	for _, tc := range []struct {
		name string
		col  color.RGBA
		min  float64
	}{
		{"text", m.pal.Text, stageTextContrast},
		{"accent", m.pal.Accent, stageAccentContrast},
		{"accent2", m.pal.Accent2, stageAccentContrast},
		{"warn", m.pal.Warn, stageAccentContrast},
		{"danger", m.pal.Danger, stageAccentContrast},
	} {
		ink := m.stageInk(tc.col, tc.min)
		if got := theme.Contrast(ink, white); got < tc.min {
			t.Errorf("%s ink %+v has contrast %.2f, want %.1f", tc.name, ink, got, tc.min)
		}
	}
	// The update notice is tested on the adaptive path; bands have their own
	// tests and use the raw theme colors.
	m.cfg.ReadableText = false
	for i, c := range m.updateColors(12) {
		if got := theme.Contrast(c, white); got < stageMutedContrast {
			t.Errorf("update color %d has contrast %.2f, want %.1f", i, got, stageMutedContrast)
		}
	}
	// A dark terminal and a themed backdrop keep the active palette verbatim.
	m.termLight = false
	if got := m.stageInk(m.pal.Text, stageTextContrast); got != m.pal.Text {
		t.Fatalf("dark terminal changed the palette: %+v", got)
	}
	m.termLight = true
	m.termBGKnown = false
	if got := m.stageInk(m.pal.Text, stageTextContrast); got != m.pal.Text {
		t.Fatalf("unknown terminal background changed the palette: %+v", got)
	}
	m.termBGKnown = true
	cfg := config.Default()
	cfg.Background = config.BackgroundAuroraVeil
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	if got := m.stageInk(m.pal.Text, stageTextContrast); got != m.pal.Text {
		t.Fatalf("a themed backdrop changed the stage palette: %+v", got)
	}
}

// rowMinContrast returns the lowest contrast of the foreground cells with ink
// on a row. It fails when the row has no text at all.
func rowMinContrast(t *testing.T, c *canvas.Canvas, y int, bg color.RGBA) float64 {
	t.Helper()
	low := 21.0
	found := false
	for x := 0; x < c.W; x++ {
		cell := c.At(x, y)
		if !cell.HasFG || cell.Ch == ' ' {
			continue
		}
		found = true
		if ratio := theme.Contrast(cell.FG, bg); ratio < low {
			low = ratio
		}
	}
	if !found {
		t.Fatalf("row %d has no foreground text", y)
	}
	return low
}

func TestLightStageFrame(t *testing.T) {
	m := lightStageModel(t)
	// This test covers the adaptive ink used when the bands are off.
	m.cfg.ReadableText = false
	l := m.layout(80, 27)
	c := canvas.New(80, 27)
	m.drawContent(c, l)
	white := m.termBG

	if low := rowMinContrast(t, c, l.headerY, white); low < stageDimContrast {
		t.Errorf("header contrast = %.2f, want at least %.1f", low, stageDimContrast)
	}
	if got := theme.Contrast(c.At(l.x+2, l.headerY).FG, white); got < stageTextContrast {
		t.Errorf("brand contrast = %.2f, want at least %.1f", got, stageTextContrast)
	}
	if low := rowMinContrast(t, c, l.inputY, white); low < stageMutedContrast {
		t.Errorf("input contrast = %.2f, want at least %.1f", low, stageMutedContrast)
	}
	if low := rowMinContrast(t, c, l.hintY, white); low < stageDimContrast {
		t.Errorf("hint contrast = %.2f, want at least %.1f", low, stageDimContrast)
	}

	// The countdown gradient is dark ink too, and its block shadow must stay
	// light so a dark glyph never sits on a dark shadow cell.
	hero := canvas.New(80, 27)
	m.drawHero(hero, l)
	darkShadow := theme.Scale(m.pal.BG, 0.5)
	shadowCells := 0
	for y := l.heroY; y < l.heroY+l.heroH; y++ {
		for x := 0; x < hero.W; x++ {
			cell := hero.At(x, y)
			if cell.HasBG {
				if cell.BG == darkShadow {
					t.Fatalf("light stage kept the dark hero shadow at %d,%d", x, y)
				}
				shadowCells++
			}
			if !cell.HasFG || cell.Ch == ' ' {
				continue
			}
			bg := white
			if cell.HasBG {
				bg = cell.BG
			}
			if got := theme.Contrast(cell.FG, bg); got < stageDimContrast {
				t.Fatalf("hero ink at %d,%d has contrast %.2f against its cell (fg %+v bg %+v)",
					x, y, got, cell.FG, bg)
			}
		}
	}
	if shadowCells == 0 {
		t.Fatal("light stage lost the hero block shadow")
	}

	// The transient status line adapts as well.
	m.toast = "hello"
	m.toastUntil = m.now().Add(time.Minute)
	c = canvas.New(80, 27)
	m.drawContent(c, l)
	if low := rowMinContrast(t, c, l.statusY, white); low < stageAccentContrast {
		t.Errorf("status contrast = %.2f, want at least %.1f", low, stageAccentContrast)
	}
}

func rowHasBand(c *canvas.Canvas, y int) bool {
	for x := 0; x < c.W; x++ {
		cell := c.At(x, y)
		if cell.HasBG && cell.BG == readableBandBG {
			return true
		}
	}
	return false
}

func assertBandRow(t *testing.T, c *canvas.Canvas, y int) {
	t.Helper()
	found := false
	for x := 0; x < c.W; x++ {
		cell := c.At(x, y)
		if !cell.HasFG || cell.Ch == ' ' {
			continue
		}
		found = true
		if !cell.HasBG || cell.BG != readableBandBG {
			t.Fatalf("row %d glyph at %d has no black band: %+v", y, x, cell)
		}
		if got := theme.Contrast(cell.FG, readableBandBG); got < stageDimContrast {
			t.Fatalf("row %d glyph at %d has contrast %.2f on its band", y, x, got)
		}
	}
	if !found {
		t.Fatalf("row %d has no glyphs to check", y)
	}
}

func TestReadableBandsOnlyWithAcrylic(t *testing.T) {
	m := lightStageModel(t)
	m.cfg.ReadableText = true
	m.input = "24h"
	l := m.layout(48, 24)
	c := canvas.New(48, 24)
	m.drawContent(c, l)
	for _, y := range []int{l.headerY, l.inputY, l.hintY} {
		if !rowHasBand(c, y) {
			t.Fatalf("none should paint a black band on row %d", y)
		}
		assertBandRow(t, c, y)
	}
	// The band adds exactly one cell of margin on each side of the run.
	b := canvas.New(20, 1)
	m.band(b, 5, 0, 3)
	for x := 4; x <= 8; x++ {
		if cell := b.At(x, 0); !cell.HasBG || cell.BG != readableBandBG {
			t.Fatalf("band margin at %d is missing: %+v", x, cell)
		}
	}
	for _, x := range []int{3, 9} {
		if cell := b.At(x, 0); cell.HasBG {
			t.Fatalf("band leaked beyond its margin at %d: %+v", x, cell)
		}
	}

	// The short hero leaves the terminal background visible.
	for y := l.heroY; y < l.heroY+l.heroH; y++ {
		for x := 0; x < c.W; x++ {
			if cell := c.At(x, y); cell.HasBG {
				t.Fatalf("short hero row %d painted a background at %d", y, x)
			}
		}
	}

	// Disabling the bands returns to the transparent adaptive path.
	m.cfg.ReadableText = false
	c = canvas.New(48, 24)
	m.drawContent(c, l)
	for y := 0; y < c.H; y++ {
		if rowHasBand(c, y) {
			t.Fatalf("disabled bands still painted row %d", y)
		}
	}

	// A themed backdrop never gets readable bands, even when enabled.
	cfg := config.Default()
	cfg.ReadableText = true
	cfg.Background = config.BackgroundAuroraVeil
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	c = canvas.New(80, 24)
	m.drawContent(c, m.layout(80, 24))
	for y := 0; y < c.H; y++ {
		if rowHasBand(c, y) {
			t.Fatalf("aurora veil should not paint a black band on row %d", y)
		}
	}
}

func TestReadableBandsFrame(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		cfg := config.Default()
		cfg.Background = config.BackgroundAcrylic
		cfg.ReadableText = true
		m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
		assertFrame(t, m, size[0], size[1])
		l := m.layout(size[0], size[1])
		c := canvas.New(size[0], size[1])
		m.drawContent(c, l)
		if !rowHasBand(c, l.hintY) {
			t.Fatalf("%dx%d hint row has no black band", size[0], size[1])
		}
		for x := 0; x < c.W; x++ {
			cell := c.At(x, l.hintY)
			if !cell.HasFG || cell.Ch == ' ' {
				continue
			}
			if !cell.HasBG || cell.BG != readableBandBG {
				t.Fatalf("%dx%d hint glyph at %d has no black band: %+v", size[0], size[1], x, cell)
			}
			if got := theme.Contrast(cell.FG, readableBandBG); got < stageMutedContrast {
				t.Fatalf("%dx%d hint ink at %d has contrast %.2f", size[0], size[1], x, got)
			}
		}
	}
}

func TestHelpShortcut(t *testing.T) {
	for _, status := range []engine.Status{engine.Idle, engine.Running, engine.Paused, engine.Finished} {
		t.Run(string(status), func(t *testing.T) {
			m, _ := testModel(80, 24)
			m.state.Status = string(status)
			plain := assertFrame(t, m, 80, 24)
			if !strings.Contains(plain, "[h] help") || strings.Contains(plain, "[?] help") {
				t.Fatalf("main screen does not show the current help shortcut:\n%s", plain)
			}

			press(m, '?', "?")
			if m.modal != modalNone {
				t.Fatal("? should no longer open Help")
			}
			for _, closeKey := range []struct {
				code rune
				text string
			}{{'h', "h"}, {tea.KeyEscape, ""}, {tea.KeyBackspace, ""}, {tea.KeyEnter, ""}} {
				press(m, 'h', "h")
				if m.modal != modalHelp {
					t.Fatal("h did not open Help")
				}
				press(m, closeKey.code, closeKey.text)
				if m.modal != modalNone {
					t.Fatalf("key %+v did not close Help", closeKey)
				}
			}
		})
	}
}

func TestHelpShortcutPreservesDurationUnits(t *testing.T) {
	for _, tc := range []struct {
		input    string
		want     string
		openHelp bool
	}{
		{input: "1", want: "1h"},
		{input: "0", want: "0h"},
		{input: "1h30m", want: "1h30m", openHelp: true},
		{input: "30m1", want: "30m1h"},
		{input: "12:30", want: "12:30", openHelp: true},
		{input: "1h30", want: "1h30", openHelp: true},
		{input: strings.Repeat("1", maxDurationInput), want: strings.Repeat("1", maxDurationInput), openHelp: true},
	} {
		t.Run(tc.input, func(t *testing.T) {
			m, _ := testModel(80, 24)
			for _, ch := range tc.input {
				press(m, ch, string(ch))
			}
			press(m, 'h', "h")
			if m.input != tc.want || (m.modal == modalHelp) != tc.openHelp {
				t.Fatalf("h gave input %q and modal %v, want input %q and Help open=%t",
					m.input, m.modal, tc.want, tc.openHelp)
			}
		})
	}
}

func TestHelpShowsReadableBands(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'h', "h")
	plain := assertFrame(t, m, 80, 24)
	key, desc := splitHelpKey(copy.T(copy.HelpReadable))
	if !strings.Contains(plain, key) || !strings.Contains(plain, desc) {
		t.Fatalf("help is missing the readable-bands hint:\n%s", plain)
	}
}

func TestHelpWideLayoutAlignsDescriptions(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		press(m, 'h', "h")
		lines := render(m)
		columnX := func(needle string) int {
			t.Helper()
			for _, line := range lines {
				if i := strings.Index(line, needle); i >= 0 {
					return canvas.Width(line[:i])
				}
			}
			t.Fatalf("%dx%d help is missing %q", size[0], size[1], needle)
			return 0
		}
		left := []string{
			"start the duration", "pause or resume", "stop (asks first)",
			"adjust one minute", "restart after finish", "pick a preset",
		}
		wantLeft := columnX(left[0])
		for _, desc := range left[1:] {
			if got := columnX(desc); got != wantLeft {
				t.Errorf("%dx%d %q starts at x=%d, want %d", size[0], size[1], desc, got, wantLeft)
			}
		}
		right := []string{"presets", "sound", "mute or unmute", "Statistics", "check for updates", "cycle backgrounds"}
		if platformMiniTimer {
			right = append(right, "toggle mini timer")
		}
		wantRight := columnX(right[0])
		for _, desc := range right[1:] {
			if got := columnX(desc); got != wantRight {
				t.Errorf("%dx%d %q starts at x=%d, want %d", size[0], size[1], desc, got, wantRight)
			}
		}
		if wantRight <= wantLeft {
			t.Errorf("%dx%d right column x=%d should follow the left column x=%d", size[0], size[1], wantRight, wantLeft)
		}
		assertFrame(t, m, size[0], size[1])
	}
}

func TestHelpNarrowFallbackAtMinimumWindow(t *testing.T) {
	m, _ := testModel(48, 22)
	press(m, 'h', "h")
	plain := assertFrame(t, m, 48, 22)
	for _, want := range []string{
		copy.T(copy.HelpNarrowStartPause),
		copy.T(copy.HelpNarrowCancelAdjust),
		copy.T(copy.HelpNarrowRepeat),
		copy.T(copy.HelpNarrowPanelsMore),
		copy.T(copy.HelpNarrowQuit),
		copy.T(copy.HelpNarrowQuitAll),
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("narrow help is missing %q", want)
		}
	}
	if strings.Contains(plain, copy.T(copy.HelpFormats)) {
		t.Error("narrow help should not render the wide duration examples")
	}
	if platformMiniTimer && !strings.Contains(plain, copy.T(copy.HelpNarrowMiniTimer)) {
		t.Error("narrow Help is missing the mini timer shortcuts")
	}
	for _, want := range []string{
		copy.T(copy.HelpNarrowDisplay),
		copy.T(copy.HelpNarrowReadable),
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("narrow help is missing %q", want)
		}
	}
}

func TestHelpCopyComplete(t *testing.T) {
	check := func(line helpLine) {
		if line.kind == helpLineBlank || line.text == "" {
			return
		}
		if got := copy.T(line.text); got == "" || got == string(line.text) {
			t.Errorf("help copy key %q has no text", line.text)
		}
	}
	for _, col := range helpColumns {
		for _, line := range col {
			check(line)
		}
	}
	for _, line := range helpNarrow {
		check(line)
	}
}

func TestToggleReadableText(t *testing.T) {
	m, _ := testModel(80, 24)
	if m.cfg.ReadableText || !m.readableSupported {
		t.Fatalf("readable bands should start off and supported: %+v", m.cfg)
	}
	press(m, 'n', "n")
	if !m.cfg.ReadableText {
		t.Fatal("n did not turn the bands on")
	}
	if m.toast != copy.T(copy.ToastReadableOn) {
		t.Fatalf("toast = %q, want %q", m.toast, copy.T(copy.ToastReadableOn))
	}
	press(m, 'n', "n")
	if m.cfg.ReadableText || m.toast != copy.T(copy.ToastReadableOff) {
		t.Fatalf("n did not turn the bands back off: %+v toast=%q", m.cfg, m.toast)
	}
}

func TestApplyConfigReadableText(t *testing.T) {
	m, _ := testModel(80, 24)
	cfg := config.Default()
	cfg.ReadableText = true
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
	if !m.cfg.ReadableText || !m.readableSupported {
		t.Fatalf("new daemon readable_text not applied: %+v supported=%v", m.cfg, m.readableSupported)
	}

	// An older daemon omits the pointer: keep the local choice and mark the
	// command unsupported.
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeCatppuccin, Background: "none",
		Sound: true, SoundName: config.DefaultSound, Volume: config.DefaultVolume,
	}})
	if !m.cfg.ReadableText || m.readableSupported || m.cfg.Background != config.BackgroundAcrylic {
		t.Fatalf("old daemon reset the local choice: %+v supported=%v", m.cfg, m.readableSupported)
	}
}

func TestNoTextShadow(t *testing.T) {
	m := lightStageModel(t)
	c := canvas.New(80, 24)
	style := canvas.Fg(m.pal.Text)
	m.drawCenteredIn(c, 0, 5, 80, "abc", style)
	for x := 0; x < c.W; x++ {
		cell := c.At(x, 6)
		if cell.HasFG || cell.HasBG {
			t.Fatalf("drawCentered painted a shadow cell at %d,6: %+v", x, cell)
		}
	}
}

func TestViewBackdrops(t *testing.T) {
	for _, name := range config.Backgrounds {
		t.Run(name, func(t *testing.T) {
			m, _ := testModel(80, 24)
			cfg := config.Default()
			cfg.Background = name
			m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
			m.width, m.height = 48, 22
			assertFrame(t, m, 48, 22)
			m.width, m.height = 80, 24
			assertFrame(t, m, 80, 24)
			m.width, m.height = 120, 40
			assertFrame(t, m, 120, 40)
		})
	}
}

func TestShowDustByBackground(t *testing.T) {
	m, _ := testModel(80, 24)
	for _, name := range []string{config.BackgroundAuroraVeil} {
		m.setBackdrop(name)
		if !m.showDust() {
			t.Errorf("%s should keep the ambient dust", name)
		}
	}
	for _, name := range []string{
		config.BackgroundAcrylic, config.BackgroundStars, config.BackgroundRain,
	} {
		m.setBackdrop(name)
		if m.showDust() {
			t.Errorf("%s should not add the dust field", name)
		}
	}
}

func TestAuroraVeilReduceMotion(t *testing.T) {
	const w, h = 48, 22
	m, _ := testModel(w, h)
	m.setBackdrop(config.BackgroundAuroraVeil)
	start, later, still := canvas.New(w, h), canvas.New(w, h), canvas.New(w, h)
	m.drawBackdrop(start, w, h)
	for range 20 {
		m.veil.advance(0.1, engine.Idle, false)
	}
	m.drawBackdrop(later, w, h)
	m.cfg.ReduceMotion = true
	m.applyState(protocol.StateMessage{Status: string(engine.Finished), FinishSeq: 1})
	for range 13 {
		m.veil.advance(0.1, engine.Finished, true)
	}
	m.drawBackdrop(still, w, h)
	changed := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if still.At(x, y) != start.At(x, y) {
				t.Fatalf("Reduce motion did not restore the still frame at %d,%d", x, y)
			}
			if start.At(x, y).BG != later.At(x, y).BG {
				changed++
			}
		}
	}
	if changed < w {
		t.Fatalf("only %d cells changed over two seconds at compact size", changed)
	}
}

func TestAuroraVeilOrganicGesturesVaryBySeed(t *testing.T) {
	first, same, other := newVeilAnimation(31), newVeilAnimation(31), newVeilAnimation(72)
	var seen [veilGestureCount]bool
	different := false
	for range 1000 {
		first.advance(0.1, engine.Idle, false)
		same.advance(0.1, engine.Idle, false)
		other.advance(0.1, engine.Idle, false)
		if first.frame != same.frame || first.phase != same.phase {
			t.Fatal("equal seeds should produce the same animation")
		}
		different = different || first.frame.Gesture != other.frame.Gesture
		if first.gesture.duration > 0 {
			seen[first.gesture.kind] = true
		}
	}
	if !different || seen != [veilGestureCount]bool{true, true, true, true} {
		t.Fatalf("expected varied sequences containing every gesture; saw %v, varied: %t", seen, different)
	}
}

func TestAuroraVeilOrganicGesturesRespectTransitions(t *testing.T) {
	a := newVeilAnimation(31)
	a.delay = 0
	a.frame.Ripple = 1
	a.advance(0.1, engine.Running, false)
	if a.gesture.duration != 0 {
		t.Fatal("a gesture should not start during the launch ripple")
	}
	a.frame.Ripple = 0
	a.advance(0.1, engine.Running, true)
	if a.gesture.duration != 0 {
		t.Fatal("a gesture should not start with Reduce motion")
	}
	a.ambient = 1
	a.gesture = veilGesture{kind: veilGustAndDrag, center: 0.28, direction: 1, strength: 1, duration: 2}
	a.advance(0.1, engine.Running, false)
	if g := a.frame.Gesture; g.Lead <= 0 || g.Follow != 0 {
		t.Fatal("the lead should bend before the neighboring span moves")
	}
	a.advance(0.6, engine.Running, false)
	if g := a.frame.Gesture; g.Lead <= 0 || g.Follow >= 0 {
		t.Fatal("the neighbor should respond in the opposite direction")
	}
	a.gesture = veilGesture{kind: veilQuiet, center: 0.72, strength: 1, age: 0.6, duration: 2}
	before := a.phase
	a.advance(0.1, engine.Running, false)
	if a.phase-before >= 0.04 || a.frame.Gesture.Flutter == 0 {
		t.Fatal("a quiet spell should slow the ribbon while leaving a localized flutter")
	}
}

func TestAuroraVeilClearsActiveGestureBeforeTimerCue(t *testing.T) {
	for _, status := range []engine.Status{engine.Running, engine.Finished} {
		t.Run(string(status), func(t *testing.T) {
			a := newVeilAnimation(31)
			a.gesture = veilGesture{kind: veilGustAndDrag, center: 0.28, direction: 1, strength: 1, age: 0.5, duration: 2}
			a.advance(0.1, engine.Idle, false)
			if status == engine.Running {
				a.frame.Ripple = 1
			}
			ripple := a.frame.Ripple
			a.advance(0.1, status, false)
			if a.frame.Ripple != ripple || a.frame.Finish != 0 || a.frame.Gesture.Lead == 0 {
				t.Fatal("the active gesture should fade before the timer cue starts")
			}
			a.advance(0.1, status, false)
			if g := a.frame.Gesture; g.Lead != 0 || g.Follow != 0 || g.Flutter != 0 {
				t.Fatal("the gesture should be invisible once the timer cue starts")
			}
			if (status == engine.Running && a.frame.Ripple >= ripple) ||
				(status == engine.Finished && a.frame.Finish == 0) {
				t.Fatal("the timer cue should start once the gesture has faded")
			}
		})
	}
}

func TestAuroraVeilFollowsTimerTransitions(t *testing.T) {
	m, clock := testModel(80, 24)
	m.setBackdrop(config.BackgroundAuroraVeil)
	state := func(status engine.Status) {
		m.applyState(protocol.StateMessage{Status: string(status), DurationMS: 30000, RemainingMS: 25000})
	}
	tick := func(count int) {
		for range count {
			clock.Advance(100 * time.Millisecond)
			m.handleTick()
		}
	}

	state(engine.Running)
	if m.veil.frame.Ripple != 0 {
		t.Fatal("joining a running session should not launch a ripple")
	}
	state(engine.Idle)
	state(engine.Running)
	if m.veil.frame.Ripple != 1 {
		t.Fatal("starting a new timer should launch one ripple")
	}
	tick(4)
	ripple := m.veil.frame.Ripple
	state(engine.Running)
	if ripple <= 0 || ripple >= 1 || m.veil.frame.Ripple != ripple {
		t.Fatal("a running snapshot should leave the active ripple alone")
	}

	state(engine.Paused)
	phase := m.veil.phase
	tick(5)
	if m.veil.pace != 0 || m.veil.phase <= phase {
		t.Fatal("the curtain should decelerate before coming to a stop")
	}
	stopped := m.veil
	tick(4)
	if m.veil != stopped {
		t.Fatal("the curtain should stay suspended while paused")
	}
	state(engine.Running)
	if m.veil != stopped {
		t.Fatal("resuming should start from the suspended frame without replaying the ripple")
	}
	tick(20)
	if m.veil.phase <= stopped.phase || m.veil.frame.Ripple != 0 {
		t.Fatal("the curtain should continue moving and finish the one-shot ripple")
	}

	state(engine.Finished)
	tick(5)
	finish := m.veil.frame.Finish
	state(engine.Finished)
	if finish <= 0 || finish >= 1 || m.veil.frame.Finish != finish {
		t.Fatal("another finished snapshot should not restart the last fold")
	}
	tick(8)
	if m.veil.frame.Finish != 1 {
		t.Fatal("the curtain should settle fully open")
	}
	open := m.veil
	tick(5)
	if m.veil != open {
		t.Fatal("the curtain should remain suspended after the last fold")
	}
	state(engine.Idle)
	tick(13)
	if m.veil.frame.Finish != 0 || m.veil.frame.Standby != 1 {
		t.Fatal("the curtain should return to its standby appearance")
	}
}

func TestBackdropClockSlowsWhenPaused(t *testing.T) {
	m, clock := testModel(80, 24)
	applyRunning(m)

	start := m.backdropTime
	clock.Advance(100 * time.Millisecond)
	m.handleTick()
	if got := m.backdropTime - start; got < 0.099 || got > 0.101 {
		t.Fatalf("running backdrop clock advanced %.3f, want ~0.1", got)
	}

	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "paused",
		DurationMS: 300000, RemainingMS: 200000,
	})
	start = m.backdropTime
	clock.Advance(100 * time.Millisecond)
	m.handleTick()
	if got := m.backdropTime - start; got < 0.024 || got > 0.026 {
		t.Fatalf("paused backdrop clock advanced %.3f, want ~0.025", got)
	}
}

func TestApplyConfigFallsBackMissingSound(t *testing.T) {
	m, _ := testModel(80, 24)
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeVantablack,
		Sound: true,
	}})
	if m.cfg.SoundName != config.DefaultSound || m.cfg.Volume != config.DefaultVolume {
		t.Fatalf("missing sound fields did not fall back: %+v", m.cfg)
	}
}

func TestSoundModal(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'v', "v")
	if m.modal != modalSound {
		t.Fatalf("modal = %v, want sound", m.modal)
	}
	if m.soundCursor != 2 {
		t.Fatalf("sound cursor = %d, want digital", m.soundCursor)
	}
	plain := assertFrame(t, m, 80, 24)
	for _, want := range []string{"Sound", "Chime", "Marimba", "Digital", "Deep", "Pulse", "Coin", "Wave", "Blip", "Volume", "80%", "preview", "mute", copy.T(copy.SoundHint), copy.T(copy.SoundActionHint)} {
		if !strings.Contains(plain, want) {
			t.Errorf("sound modal missing %q", want)
		}
	}

	press(m, tea.KeyDown, "")
	if m.cfg.SoundName != config.SoundDeep || m.soundCursor != 3 {
		t.Fatalf("down did not select deep: %+v", m.cfg)
	}
	press(m, tea.KeyUp, "")
	if m.cfg.SoundName != config.SoundDigital {
		t.Fatalf("up did not return to digital: %+v", m.cfg)
	}
	press(m, tea.KeyLeft, "")
	if m.cfg.Volume != 75 {
		t.Fatalf("left volume = %d, want 75", m.cfg.Volume)
	}
	press(m, tea.KeyRight, "")
	if m.cfg.Volume != 80 {
		t.Fatalf("right volume = %d, want 80", m.cfg.Volume)
	}
	press(m, 'm', "m")
	if m.cfg.Sound {
		t.Fatal("m should mute the sound")
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalNone {
		t.Fatal("escape should close the sound modal")
	}

	m.width, m.height = 120, 40
	press(m, 'v', "v")
	assertFrame(t, m, 120, 40)
	press(m, tea.KeyEscape, "")

	// The eight-entry sheet must also fit the minimum size, with the
	// volume percentage fully inside the clipped sheet.
	m.width, m.height = 48, 22
	press(m, 'v', "v")
	plain = assertFrame(t, m, 48, 22)
	if !strings.Contains(plain, "80%") {
		t.Errorf("sound modal at 48x22 lost the volume percentage:\n%s", plain)
	}
}

func TestSoundModalDuringRunning(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	press(m, 'v', "v")
	if m.modal != modalSound {
		t.Fatalf("modal = %v, want sound during running", m.modal)
	}
	assertFrame(t, m, 80, 24)
}

func TestVolumeClampsAtBounds(t *testing.T) {
	m, _ := testModel(80, 24)
	m.cfg.Volume = 0
	press(m, 'v', "v")
	press(m, tea.KeyLeft, "")
	if m.cfg.Volume != 0 {
		t.Fatalf("volume below zero = %d", m.cfg.Volume)
	}
	m.cfg.Volume = 100
	press(m, tea.KeyRight, "")
	if m.cfg.Volume != 100 {
		t.Fatalf("volume above 100 = %d", m.cfg.Volume)
	}
}

func TestManyPresetsKeepAddChip(t *testing.T) {
	m, _ := testModel(80, 24)
	for i := 0; i < 16; i++ {
		m.cfg.Presets = append(m.cfg.Presets, config.Preset{
			ID: "x" + string(rune('a'+i)), Label: "Preset " + string(rune('A'+i)), Seconds: 60 + i,
		})
	}
	for _, selected := range []int{0, 7, 18} {
		m.selected = selected
		plain := assertFrame(t, m, 80, 24)
		if !strings.Contains(plain, copy.T(copy.AddPresetChip)) {
			t.Fatalf("add chip missing with selected=%d", selected)
		}
	}
}

func TestFormAndThemesRender(t *testing.T) {
	for _, name := range config.Themes {
		m, _ := testModel(80, 24)
		m.cfg.Theme = name
		m.pal = theme.Get(name)
		press(m, 'p', "p")
		press(m, 'a', "a")
		plain := assertFrame(t, m, 80, 24)
		for _, want := range []string{"New preset", "Name", "Duration", "save", "cancel", copy.T(copy.PresetFormHint)} {
			if !strings.Contains(plain, want) {
				t.Errorf("%s form missing %q", name, want)
			}
		}
	}
}

func TestRemainingInterpolates(t *testing.T) {
	m, clock := testModel(80, 24)
	applyRunning(m)
	if got := m.remaining(); got != 271500*time.Millisecond {
		t.Fatalf("remaining = %v", got)
	}
	clock.Advance(1500 * time.Millisecond)
	if got := m.remaining(); got != 270*time.Second {
		t.Fatalf("interpolated remaining = %v, want 4m30s", got)
	}
	m.connected = false
	if got := m.remaining(); got != 271500*time.Millisecond {
		t.Fatalf("disconnected remaining should freeze, got %v", got)
	}
}
