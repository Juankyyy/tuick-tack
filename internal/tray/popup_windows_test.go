package tray

import (
	"runtime"
	"slices"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

type popupTestActions struct {
	Actions
	started config.Preset
}

func (a *popupTestActions) StartPreset(p config.Preset) { a.started = p }

func TestWindowsMenuShowsHeadingOnlyForActiveCountdown(t *testing.T) {
	preset := config.Preset{ID: "focus", Label: "R&D", Seconds: 300}
	for _, tt := range []struct {
		status engine.Status
		want   []string
	}{
		{engine.Idle, []string{"Start", "Open Tuick-Tack", "", "Quit"}},
		{engine.Running, []string{"Focus · 04:32 remaining", "", "Pause", "Stop", "Open Tuick-Tack", "", "Quit"}},
		{engine.Paused, []string{"Focus · 04:32 paused", "", "Resume", "Stop", "Open Tuick-Tack", "", "Quit"}},
		{engine.Finished, []string{"Start", "Dismiss", "Open Tuick-Tack", "", "Quit"}},
	} {
		actions := &popupTestActions{}
		st := engine.State{Status: tt.status, Label: "Focus", Remaining: 4*time.Minute + 32*time.Second}
		items := windowsMenu(actions, st, []config.Preset{preset})
		var labels []string
		for _, item := range items {
			labels = append(labels, item.label)
		}
		if !slices.Equal(labels, tt.want) {
			t.Fatalf("%s: labels = %v, want %v", tt.status, labels, tt.want)
		}
		if items[0].heading && (items[0].selectable() || nextMenuRow(items, -1, 1) != 2) {
			t.Fatalf("%s: keyboard navigation must skip the heading and separator", tt.status)
		}
		if labels[0] == "Start" {
			if children := items[0].children; len(children) != 1 || children[0].label != "R&D · 5 min" {
				t.Fatalf("%s: unexpected preset submenu: %+v", tt.status, children)
			}
			items[0].children[0].action()
			if actions.started != preset {
				t.Fatalf("started %+v, want %+v", actions.started, preset)
			}
		}
	}
	if got := windowsCountdownStatus(engine.State{Status: engine.Running, Remaining: time.Minute}); got != "01:00 remaining" {
		t.Fatalf("unnamed timer status = %q", got)
	}
}

func TestWindowsPopupBuildsRoundedPaneAndNativeSubmenu(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	module := registerPopupClass()
	if module == 0 {
		t.Fatal("could not register the popup owner class")
	}
	owner := createPopupOwner(popupClassName, module, menuPoint{})
	if owner == 0 {
		t.Fatal("could not create the popup owner")
	}
	defer menuDestroyWindow.Call(owner)
	_ = systemHighContrast()

	paint := newPopupPaint(owner)
	if paint == nil {
		t.Fatal("could not allocate popup drawing resources")
	}
	defer paint.close()
	items := []popupItem{
		{label: "Start", children: []popupItem{{label: "R&D", action: func() {}}}},
		{},
		{label: "Quit", action: func() {}},
	}
	actions := []func(){nil}
	menu := buildWindowsPopup(items, &actions)
	if menu == 0 {
		t.Fatal("could not build the native fallback")
	}
	defer menuDestroyPopup.Call(menu)
	if submenu, _, _ := menuUser32.NewProc("GetSubMenu").Call(menu, 0); submenu == 0 || len(actions) != 3 {
		t.Fatalf("submenu = %d, command count = %d", submenu, len(actions)-1)
	}

	popup := &roundedPopup{paint: paint}
	pane := popup.makePane(owner, items, -1, menuRect{right: 800, bottom: 600}, menuPoint{790, 590})
	if pane == nil {
		t.Fatal("could not create a rounded pane")
	}
	defer popupPanes.Delete(owner)
	defer pane.deleteRegions()
	popup.root, pane.visible = pane, true
	if popup.paneAt(pane.bounds.left, pane.bounds.top) != nil ||
		popup.paneAt(pane.bounds.left+20, pane.bounds.top+20) != pane {
		t.Fatal("mouse capture hit testing does not follow the rounded region")
	}
	hit := menuGDI32.NewProc("PtInRegion")
	if corner, _, _ := hit.Call(pane.inner, 0, 0); corner != 0 {
		t.Fatal("the inner region covers the outer corner")
	}
	if center, _, _ := hit.Call(pane.inner, 20, 20); center == 0 {
		t.Fatal("the inner region does not cover the panel")
	}
}

func TestNativeMenuFiltersBackspace(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hook, _, err := menuSetHook.Call(menuWHMsgFilter, nativeMenuHook, 0, uintptr(windows.GetCurrentThreadId()))
	if hook == 0 {
		t.Fatalf("could not install native menu filter: %v", err)
	}
	defer menuUnhook.Call(hook)

	for _, tt := range []struct {
		name      string
		code      uintptr
		message   uint32
		key, want uintptr
	}{
		{"menu key down", menuMSGFMenu, 0x0100, menuKeyBackspace, menuKeyEscape},
		{"menu key up", menuMSGFMenu, 0x0101, menuKeyBackspace, menuKeyEscape},
		{"other key", menuMSGFMenu, 0x0100, 0x25, 0x25},
		{"dialog key", 0, 0x0100, menuKeyBackspace, menuKeyBackspace},
	} {
		msg := menuMessage{message: tt.message, wParam: tt.key}
		nativeMenuMessageFilter(int32(tt.code), 0, &msg)
		if msg.wParam != tt.want {
			t.Errorf("%s: key = %#x, want %#x", tt.name, msg.wParam, tt.want)
		}
	}
}

func TestRoundedMenuBackspaceClosesOneLevel(t *testing.T) {
	popup := &roundedPopup{
		root:  &roundedPane{visible: true},
		child: &roundedPane{visible: true},
		paint: &popupPaint{},
	}
	popup.key(menuKeyBackspace)
	if popup.child.visible || popup.closed {
		t.Fatal("Backspace should close only the submenu")
	}
	popup.key(menuKeyBackspace)
	if !popup.closed {
		t.Fatal("Backspace should close the main menu")
	}
}

func TestPlaceMenuPaneAtMonitorEdges(t *testing.T) {
	work := menuRect{left: -800, top: 20, right: 0, bottom: 600}
	root := placeMenuPane(work, menuPoint{-5, 21}, menuRect{}, false, 180, 100)
	if want := (menuRect{-180, 21, 0, 121}); root != want {
		t.Fatalf("root = %+v, want %+v", root, want)
	}
	child := placeMenuPane(work, menuPoint{}, root, true, 200, 160)
	if want := (menuRect{-380, 21, -180, 181}); child != want {
		t.Fatalf("child = %+v, want %+v", child, want)
	}
}

func TestRoundedPopupHitTestsBothPanes(t *testing.T) {
	root := &roundedPane{visible: true, bounds: menuRect{20, 20, 120, 120}, hitRegion: roundMenuRegion(100, 100, 8, 0)}
	child := &roundedPane{visible: true, bounds: menuRect{110, 30, 220, 160}, hitRegion: roundMenuRegion(110, 130, 8, 0)}
	defer root.deleteRegions()
	defer child.deleteRegions()
	popup := &roundedPopup{root: root, child: child}
	for _, tt := range []struct {
		point menuPoint
		pane  *roundedPane
	}{
		{menuPoint{50, 50}, root},
		{menuPoint{115, 50}, child},
		{menuPoint{160, 50}, child},
		{menuPoint{220, 50}, nil},
	} {
		if got := popup.paneAt(tt.point.x, tt.point.y); got != tt.pane {
			t.Fatalf("hit at %+v = %p, want %p", tt.point, got, tt.pane)
		}
	}
	child.visible = false
	if popup.paneAt(115, 50) != root || popup.paneAt(160, 50) != nil {
		t.Fatal("the hidden submenu intercepted the pointer")
	}
}
