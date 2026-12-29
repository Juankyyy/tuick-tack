package wt

import (
	"crypto/sha1"
	"encoding/binary"
	"os"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	getConsoleWindow     = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")
	getPackageFamilyName = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetPackageFamilyName")
	getAncestor          = windows.NewLazySystemDLL("user32.dll").NewProc("GetAncestor")
)

type profileAppearance struct {
	UseAcrylic     *bool    `json:"useAcrylic"`
	Opacity        *float64 `json:"opacity"`
	AcrylicOpacity *float64 `json:"acrylicOpacity"`
}

func (p profileAppearance) opacity() (float64, bool) {
	if p.Opacity != nil {
		return *p.Opacity, true
	}
	if p.AcrylicOpacity != nil {
		return *p.AcrylicOpacity * 100, true
	}
	return 100, false
}

func (p profileAppearance) acrylic(defaults profileAppearance) bool {
	enabled := p.UseAcrylic
	if enabled == nil {
		enabled = defaults.UseAcrylic
	}
	opacity, set := p.opacity()
	if !set {
		opacity, _ = defaults.opacity()
	}
	return enabled != nil && *enabled && opacity >= 0 && opacity < 100
}

type profileSettings struct {
	Profiles struct {
		Defaults profileAppearance `json:"defaults"`
		List     []struct {
			profileAppearance
			GUID   string `json:"guid"`
			Name   string `json:"name"`
			Source string `json:"source"`
		} `json:"list"`
	} `json:"profiles"`
}

// CurrentProfileAcrylic reports whether the active Windows Terminal profile
// requests translucent acrylic. The terminal owns composition and can still
// suppress blur itself, for example if Windows disables transparency effects.
func CurrentProfileAcrylic() bool {
	if os.Getenv("WT_SESSION") == "" {
		return false
	}
	id, err := windows.GUIDFromString(os.Getenv("WT_PROFILE_ID"))
	if err != nil {
		return false
	}
	if host := consoleOwnerTerminal(); host != HostUnknown {
		paths := settingsPaths(host)
		if len(paths) == 0 {
			return false
		}
		return acrylicFromPaths(paths[:1], id)
	}
	// Older or unpackaged hosts may lack an identifiable package on the console
	// owner. Require the available configurations to agree rather than choosing
	// whichever edition is registered as the system default.
	paths := append(settingsPaths(HostWindowsTerminal), settingsPaths(HostWindowsTerminalPreview)...)
	return acrylicFromPaths(paths, id)
}

func consoleOwnerTerminal() Host {
	console, _, _ := getConsoleWindow.Call()
	if console == 0 {
		return HostUnknown
	}
	const gaRootOwner = 3
	owner, _, _ := getAncestor.Call(console, gaRootOwner)
	if owner == 0 || owner == console {
		return HostUnknown
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(owner), &pid); err != nil {
		return HostUnknown
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return HostUnknown
	}
	defer windows.CloseHandle(process)

	var family [128]uint16
	n := uint32(len(family))
	result, _, _ := getPackageFamilyName.Call(uintptr(process), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&family[0])))
	if result != 0 {
		return HostUnknown
	}
	switch windows.UTF16ToString(family[:]) {
	case "Microsoft.WindowsTerminal_8wekyb3d8bbwe":
		return HostWindowsTerminal
	case "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe":
		return HostWindowsTerminalPreview
	default:
		return HostUnknown
	}
}

func acrylicFromPaths(paths []string, id windows.GUID) bool {
	found := false
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !profileAcrylic(data, id) {
			return false
		}
		found = true
	}
	return found
}

func profileAcrylic(data []byte, id windows.GUID) bool {
	var settings profileSettings
	if unmarshalSettings(data, &settings) != nil {
		return false
	}
	profiles := settings.Profiles
	for _, profile := range profiles.List {
		guid, err := windows.GUIDFromString(profile.GUID)
		if profile.GUID == "" && profile.Name != "" {
			guid, err = generatedProfileGUID(profile.Name, profile.Source), nil
		}
		if err == nil && guid == id {
			return profile.acrylic(profiles.Defaults)
		}
	}
	// Built-in and dynamically generated profiles need not be in the user's
	// list. Those without a local override inherit the profile defaults.
	return profiles.Defaults.acrylic(profileAppearance{})
}

// Windows Terminal derives profile IDs from UTF-16LE names and sources using
// UUIDv5. Match that ID to read overrides from entries without an explicit GUID.
func generatedProfileGUID(name, source string) windows.GUID {
	namespace := [16]byte{0xf6, 0x5d, 0xdb, 0x7e, 0x70, 0x6b, 0x44, 0x99, 0x8a, 0x50, 0x40, 0x31, 0x3c, 0xaf, 0x51, 0x0a}
	if source != "" {
		namespace = profileUUID(namespace, source)
	}
	id := profileUUID(namespace, name)
	return windows.GUID{
		Data1: binary.BigEndian.Uint32(id[:4]),
		Data2: binary.BigEndian.Uint16(id[4:6]),
		Data3: binary.BigEndian.Uint16(id[6:8]),
		Data4: [8]byte(id[8:]),
	}
}

func profileUUID(namespace [16]byte, name string) [16]byte {
	data := namespace[:]
	for _, codeUnit := range utf16.Encode([]rune(name)) {
		data = binary.LittleEndian.AppendUint16(data, codeUnit)
	}
	sum := sha1.Sum(data)
	id := [16]byte(sum[:16])
	id[6] = id[6]&0x0f | 0x50
	id[8] = id[8]&0x3f | 0x80
	return id
}
