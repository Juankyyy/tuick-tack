// Package copy holds every user-facing string in the TUI. Widgets must not
// hardcode labels, hints, dialogs or toasts.
package copy

import (
	"fmt"
	"time"

	"tuick-tack/internal/config"
)

// Key identifies a message.
type Key string

// UI strings. Keep them one-cell and English for v1.
const (
	Brand = Key("brand")

	StatusReady      = Key("status.ready")
	StatusRunning    = Key("status.running")
	StatusPaused     = Key("status.paused")
	StatusFinished   = Key("status.finished")
	StatusOffline    = Key("status.offline")
	StatusConnecting = Key("status.connecting")

	InputPlaceholder    = Key("input.placeholder")
	DurationField       = Key("input.field")
	StartDuration       = Key("input.start")
	StartSelectedPreset = Key("input.start.preset")
	AddPresetChip       = Key("presets.add.chip")
	FinishedTitle       = Key("finished.title")
	FinishedSummary     = Key("finished.summary")
	FinishedMeta        = Key("finished.meta")
	EndsAt              = Key("ends.at")
	TimeAt              = Key("time.at")
	HeaderOnHold        = Key("header.onhold")
	Completed           = Key("completed")
	UpdateAvailable     = Key("update.available")
	UpdateShort         = Key("update.short")
	UpdateArrow         = Key("update.arrow")
	UpdateChecking      = Key("update.checking")

	UpdateFromTo             = Key("update.fromto")
	UpdateTypeSetup          = Key("update.type.setup")
	UpdateTypePortable       = Key("update.type.portable")
	UpdateStatusInstalled    = Key("update.status.installed")
	UpdateStatusNotInstalled = Key("update.status.notinstalled")
	UpdateStatusInUse        = Key("update.status.inuse")
	UpdateStatusNotInUse     = Key("update.status.notinuse")
	UpdateStatusNotInRelease = Key("update.status.notinrelease")
	UpdateOtherShort         = Key("update.other.short")
	UpdateCurrentSetup       = Key("update.current.setup")
	UpdateCurrentPortable    = Key("update.current.portable")
	UpdateInstallShort       = Key("update.install.short")
	UpdateInstalledBadge     = Key("update.installed")
	UpdatePortableBadge      = Key("update.portable")
	UpdateInstall            = Key("update.install")
	UpdateDownloadPortable   = Key("update.download.portable")
	UpdateInstallSetup       = Key("update.install.setup")
	UpdateReleasePage        = Key("update.release")
	UpdateDownloadShort      = Key("update.download.short")
	UpdateReleaseShort       = Key("update.release.short")
	UpdateLater              = Key("update.later")
	UpdateSetupNote          = Key("update.setup.note")
	UpdatePortableNote       = Key("update.portable.note")
	UpdateChooseInstalled    = Key("update.choose.installed")
	UpdateChoosePortable     = Key("update.choose.portable")
	UpdateTimerTitle         = Key("update.timer.title")
	UpdateTimerBody          = Key("update.timer.body")
	UpdateTimerWarn          = Key("update.timer.warn")
	UpdateTimerPortable      = Key("update.timer.portable")
	UpdateContinue           = Key("update.continue")
	UpdateBack               = Key("update.back")
	UpdateDownloading        = Key("update.downloading")
	UpdateVerifying          = Key("update.verifying")
	UpdateInstalling         = Key("update.installing")
	UpdateRestarting         = Key("update.restarting")
	UpdateInProgress         = Key("update.inprogress")
	UpdatePortableTitle      = Key("update.portable.title")
	UpdatePortableSaved      = Key("update.portable.saved")
	UpdatePortablePath       = Key("update.portable.path")
	UpdatePortableDone       = Key("update.portable.done")
	UpdateOpenFolder         = Key("update.open.folder")
	UpdateFailed             = Key("update.failed")
	UpdateRetry              = Key("update.retry")
	UpdateUnavailable        = Key("update.unavailable")
	UpdateNoAssets           = Key("update.no.assets")
	UpdateTimerActive        = Key("update.timer.active")
	UpdateNetwork            = Key("update.network")
	UpdateChecksum           = Key("update.checksum")
	UpdateWrite              = Key("update.write")
	UpdateBusy               = Key("update.busy")
	UpdateSetupFailed        = Key("update.setup.failed")
	UpdateSize               = Key("update.size")
	UpdatePreparing          = Key("update.preparing")
	UpdateWait               = Key("update.wait")
	UpdateStepsSetup         = Key("update.steps.setup")
	UpdateStepsPortable      = Key("update.steps.portable")
	UpdateNotesTitle         = Key("update.notes.title")
	UpdateHintSelect         = Key("update.hint.select")
	UpdateHintTab            = Key("update.hint.tab")
	UpdateHintNotes          = Key("update.hint.notes")
	UpdateHintGithub         = Key("update.hint.github")
	UpdateHintLater          = Key("update.hint.later")
	UpdateHintWarn           = Key("update.hint.warn")
	UpdateHintPortable       = Key("update.hint.portable")
	UpdateHintFailed         = Key("update.hint.failed")

	// macOS publishes one universal .app zip, so the TUI swaps the Windows
	// portable wording for these keys when singleUpdate is set.
	UpdateMacPortableBadge = Key("update.mac.portable")
	UpdateMacCurrent       = Key("update.mac.current")
	UpdateMacTitle         = Key("update.mac.title")
	UpdateMacSaved         = Key("update.mac.saved")
	UpdateMacDone          = Key("update.mac.done")
	UpdateMacUnavailable   = Key("update.mac.unavailable")
	UpdateMacDownloadShort = Key("update.mac.download.short")
	ToastMacPortable       = Key("toast.update.mac.portable")

	NotifyFoundTitle    = Key("notify.found.title")
	NotifyFoundBody     = Key("notify.found.body")
	NotifyUpToDateTitle = Key("notify.uptodate.title")
	NotifyUpToDateBody  = Key("notify.uptodate.body")
	NotifyFailedTitle   = Key("notify.failed.title")
	NotifyFailedBody    = Key("notify.failed.body")

	ControlsIdle     = Key("controls.idle")
	ControlsRunning  = Key("controls.running")
	ControlsPaused   = Key("controls.paused")
	ControlsFinished = Key("controls.finished")
	CompactIdle      = Key("compact.idle")
	CompactRunning   = Key("compact.running")
	CompactPaused    = Key("compact.paused")
	CompactFinished  = Key("compact.finished")
	CompactStopHint  = Key("compact.stop.hint")
	HeroFinished     = Key("hero.finished")
	HeroDone         = Key("hero.finished.done")
	HeroFinishedWord = Key("hero.finished.finished")
	HeroTimeOut      = Key("hero.finished.timeout")
	HeroTheEnd       = Key("hero.finished.theend")
	HeroBingo        = Key("hero.finished.bingo")
	LabelFocus       = Key("label.focus")
	RepeatHint       = Key("hint.repeat")
	Stop             = Key("controls.stop")
	CloseHint        = Key("hint.close")

	ControlsIdleShort     = Key("controls.idle.short")
	ControlsRunningShort  = Key("controls.running.short")
	ControlsPausedShort   = Key("controls.paused.short")
	ControlsFinishedShort = Key("controls.finished.short")

	StatsTitle            = Key("stats.title")
	StatsOverview         = Key("stats.overview")
	StatsActivity         = Key("stats.activity")
	StatsPresets          = Key("stats.presets")
	StatsRecent           = Key("stats.recent")
	StatsRange7           = Key("stats.range.7")
	StatsRange30          = Key("stats.range.30")
	StatsRange90          = Key("stats.range.90")
	StatsRangeAll         = Key("stats.range.all")
	StatsLoading          = Key("stats.loading")
	StatsUnavailable      = Key("stats.unavailable")
	StatsFocused          = Key("stats.focused")
	StatsSessions         = Key("stats.sessions")
	StatsSession          = Key("stats.session")
	StatsCompleted        = Key("stats.completed")
	StatsOfFinished       = Key("stats.of.finished")
	StatsVsPrev           = Key("stats.vs.prev")
	StatsStreak           = Key("stats.streak")
	StatsBestStreak       = Key("stats.best.streak")
	StatsLongest          = Key("stats.longest")
	StatsBusiest          = Key("stats.busiest")
	StatsFocusPerDay      = Key("stats.focus.day")
	StatsLastDays         = Key("stats.last.days")
	StatsRecordsHead      = Key("stats.records")
	StatsMax              = Key("stats.max")
	StatsHeatLess         = Key("stats.heat.less")
	StatsHeatMore         = Key("stats.heat.more")
	StatsWhenFocus        = Key("stats.when.focus")
	StatsByHour           = Key("stats.by.hour")
	StatsByWeekday        = Key("stats.by.weekday")
	StatsNoSessions       = Key("stats.no.sessions")
	StatsInsight          = Key("stats.insight")
	StatsWeeks            = Key("stats.weeks")
	StatsPresetsHead      = Key("stats.presets.header")
	StatsRuns             = Key("stats.runs")
	StatsMostUsed         = Key("stats.most.used")
	StatsAvgSession       = Key("stats.avg")
	StatsWhen             = Key("stats.when")
	StatsPlanned          = Key("stats.planned")
	StatsLabel            = Key("stats.label")
	StatsOutcome          = Key("stats.outcome")
	StatsDone             = Key("stats.done")
	StatsStopped          = Key("stats.stopped")
	StatsReplaced         = Key("stats.replaced")
	StatsToday            = Key("stats.today")
	StatsYesterday        = Key("stats.yesterday")
	StatsYesterdayShort   = Key("stats.yesterday.short")
	StatsShowing          = Key("stats.showing")
	StatsQuickCountdown   = Key("stats.quick_countdown")
	StatsAnyOutcome       = Key("stats.any_outcome")
	StatsOutcomeCompleted = Key("stats.outcome_completed")
	StatsOutcomeStopped   = Key("stats.outcome_stopped")
	StatsOutcomeReplaced  = Key("stats.outcome_replaced")
	StatsSessionCount     = Key("stats.session_count")
	StatsNoMatches        = Key("stats.no_matches")
	StatsNoPeriod         = Key("stats.no_period")
	StatsActiveDays       = Key("stats.active_days")
	StatsCompletionDetail = Key("stats.completion_detail")
	StatsFocusTime        = Key("stats.focus_time")
	StatsCompletion       = Key("stats.completion")
	StatsRefresh          = Key("stats.refresh")
	StatsBack             = Key("stats.back")
	StatsPeriodShort      = Key("stats.period_short")
	StatsViewSessions     = Key("stats.view_sessions")
	StatsCalendarKeys     = Key("stats.calendar_keys")
	StatsElapsed          = Key("stats.elapsed")
	StatsStart            = Key("stats.start")
	StatsSessionColumn    = Key("stats.session_column")
	StatsSessionShort     = Key("stats.session_short")
	StatsPlanShort        = Key("stats.plan_short")
	StatsSessionHeading   = Key("stats.session_heading")
	StatsTrendBin         = Key("stats.trend_bin")
	StatsCalendar         = Key("stats.calendar")
	StatsPresetCompletion = Key("stats.preset_completion")
	StatsPresetKeys       = Key("stats.preset_keys")
	StatsScrollKeys       = Key("stats.scroll_keys")
	StatsAllShort         = Key("stats.all_short")
	StatsClose            = Key("stats.close")
	StatsSummary          = Key("stats.summary")
	StatsLog              = Key("stats.log")
	StatsOlderDaemon      = Key("stats.older_daemon")
	StatsRestartDaemon    = Key("stats.restart_daemon")
	StatsViewLog          = Key("stats.view_log")
	StatsEmptyTitle       = Key("stats.empty.title")
	StatsEmptyBody        = Key("stats.empty.body")
	StatsHint             = Key("stats.hint")
	StatsHintSection      = Key("stats.hint.section")
	StatsHintActivity     = Key("stats.hint.activity")
	StatsHintNarrow       = Key("stats.hint.narrow")
	StatsHintShort        = Key("stats.hint.short")

	WeekdayMon = Key("weekday.mon")
	WeekdayTue = Key("weekday.tue")
	WeekdayWed = Key("weekday.wed")
	WeekdayThu = Key("weekday.thu")
	WeekdayFri = Key("weekday.fri")
	WeekdaySat = Key("weekday.sat")
	WeekdaySun = Key("weekday.sun")

	MonthJan = Key("month.jan")
	MonthFeb = Key("month.feb")
	MonthMar = Key("month.mar")
	MonthApr = Key("month.apr")
	MonthMay = Key("month.may")
	MonthJun = Key("month.jun")
	MonthJul = Key("month.jul")
	MonthAug = Key("month.aug")
	MonthSep = Key("month.sep")
	MonthOct = Key("month.oct")
	MonthNov = Key("month.nov")
	MonthDec = Key("month.dec")

	SoundTitle      = Key("sound.title")
	SoundOn         = Key("sound.on")
	SoundOff        = Key("sound.off")
	SoundVolume     = Key("sound.volume")
	SoundPreview    = Key("sound.preview")
	SoundMute       = Key("sound.mute")
	SoundUnmute     = Key("sound.unmute")
	SoundHint       = Key("sound.hint")
	SoundActionHint = Key("sound.action.hint")
	SoundChime      = Key("sound.chime")
	SoundMarimba    = Key("sound.marimba")
	SoundDigital    = Key("sound.digital")
	SoundDeep       = Key("sound.deep")
	SoundPulse      = Key("sound.pulse")
	SoundCoin       = Key("sound.coin")
	SoundWave       = Key("sound.wave")
	SoundBlip       = Key("sound.blip")

	SoundSettingsHint = Key("sound.settings.hint")

	ThemeTitle = Key("theme.title")
	ThemeHint  = Key("theme.hint")
	Apply      = Key("action.apply")

	ThemeCatppuccin        = Key("theme.catppuccin")
	ThemeTokyoNight        = Key("theme.tokyo.night")
	ThemeDracula           = Key("theme.dracula")
	ThemeMaterialPalenight = Key("theme.material.palenight")
	ThemeGruvbox           = Key("theme.gruvbox")
	ThemeNord              = Key("theme.nord")
	ThemeEverforest        = Key("theme.everforest")
	ThemeKanagawa          = Key("theme.kanagawa")
	ThemeRosePine          = Key("theme.rose.pine")
	ThemeOsakaJade         = Key("theme.osaka.jade")
	ThemeRistretto         = Key("theme.ristretto")
	ThemeMatteBlack        = Key("theme.matte.black")
	ThemeVantablack        = Key("theme.vantablack")

	Pause    = Key("action.pause")
	Resume   = Key("action.resume")
	PlusMin  = Key("action.plus")
	MinusMin = Key("action.minus")
	Cancel   = Key("action.cancel")
	Add      = Key("action.add")
	Edit     = Key("action.edit")
	Delete   = Key("action.delete")
	Restore  = Key("action.restore")
	Close    = Key("action.close")
	Start    = Key("action.start")
	Repeat   = Key("action.repeat")
	Quit     = Key("action.quit")
	Yes      = Key("action.yes")
	No       = Key("action.no")
	Save     = Key("action.save")
	Back     = Key("action.back")

	HelpTitle = Key("help.title")

	HelpSectionTimer    = Key("help.section.timer")
	HelpSectionDuration = Key("help.section.duration")
	HelpSectionPanels   = Key("help.section.panels")
	HelpSectionDisplay  = Key("help.section.display")
	HelpSectionApp      = Key("help.section.app")

	HelpStart             = Key("help.start")
	HelpPause             = Key("help.pause")
	HelpCancel            = Key("help.cancel")
	HelpAdjust            = Key("help.adjust")
	HelpRepeat            = Key("help.repeat")
	HelpFormats           = Key("help.formats")
	HelpPickPreset        = Key("help.pick.preset")
	HelpPresets           = Key("help.presets")
	HelpSound             = Key("help.sound")
	HelpMute              = Key("help.mute")
	HelpStats             = Key("help.stats")
	HelpUpdate            = Key("help.update")
	HelpTheme             = Key("help.theme")
	HelpBackground        = Key("help.background")
	HelpReadable          = Key("help.readable")
	HelpReadableNote      = Key("help.readable.note")
	HintEnableReadable    = Key("hint.enable.readable")
	HelpMiniTimer         = Key("help.minitimer")
	HelpMiniTimerSettings = Key("help.minitimer.settings")
	HelpQuit              = Key("help.quit")
	HelpQuitAll           = Key("help.quitall")
	HelpTrayNote          = Key("help.tray.note")
	HelpClose             = Key("help.close")

	// The compact help used below the wide two-column layout.
	HelpNarrowStartPause   = Key("help.narrow.startpause")
	HelpNarrowCancelAdjust = Key("help.narrow.canceladjust")
	HelpNarrowRepeat       = Key("help.narrow.repeat")
	HelpNarrowPanels       = Key("help.narrow.panels")
	HelpNarrowPanelsMore   = Key("help.narrow.panels.more")
	HelpNarrowDisplay      = Key("help.narrow.display")
	HelpNarrowReadable     = Key("help.narrow.readable")
	HelpNarrowMiniTimer    = Key("help.narrow.minitimer")
	HelpNarrowQuit         = Key("help.narrow.quit")
	HelpNarrowQuitAll      = Key("help.narrow.quitall")

	PresetsTitle      = Key("presets.title")
	PresetsEmpty      = Key("presets.empty")
	PresetsHint       = Key("presets.hint")
	PresetsActionHint = Key("presets.action.hint")
	PresetNewTitle    = Key("preset.new")
	PresetEditTitle   = Key("preset.edit")
	PresetName        = Key("preset.name")
	PresetDuration    = Key("preset.duration")
	PresetFormHint    = Key("preset.formhint")
	PresetDeleteTitle = Key("preset.delete")

	StopTitle = Key("confirm.stop")

	Disconnected = Key("conn.disconnected")
	Connecting   = Key("conn.connecting")
	DaemonOnline = Key("conn.online")
	DaemonLost   = Key("conn.lost")

	ErrorDuration   = Key("error.duration")
	ErrorLabel      = Key("error.label")
	ErrorPresets    = Key("error.presets")
	ErrorNoPreset   = Key("error.nopreset")
	ErrorOffline    = Key("error.offline")
	ErrorOpenURL    = Key("error.openurl")
	ErrorOpenFolder = Key("error.openfolder")
	ErrorUpdate     = Key("error.update.check")

	ToastAdded       = Key("toast.added")
	ToastUpdated     = Key("toast.updated")
	ToastDeleted     = Key("toast.deleted")
	ToastRestored    = Key("toast.restored")
	ToastTheme       = Key("toast.theme")
	ToastBackground  = Key("toast.background")
	ToastReadableOn  = Key("toast.readable.on")
	ToastReadableOff = Key("toast.readable.off")
	ToastSoundOn     = Key("toast.sound.on")
	ToastSoundOff    = Key("toast.sound.off")
	ToastReplaced    = Key("toast.replaced")
	ToastUpdateFound = Key("toast.update.found")
	ToastUpToDate    = Key("toast.update.uptodate")
	ToastQuitting    = Key("toast.quitting")

	BackgroundAuroraVeil = Key("background.aurora_veil")
	BackgroundStars      = Key("background.stars")
	BackgroundRain       = Key("background.rain")
	BackgroundAcrylic    = Key("background.acrylic")
	BackgroundSolid      = Key("background.solid")

	VeilStyleTitle        = Key("veil.style.title")
	VeilStyleSettingsNote = Key("veil.style.settings.note")
	VeilStyleHint         = Key("veil.style.hint")
	VeilFreeEnds          = Key("veil.style.free_ends")
	VeilLowerEcho         = Key("veil.style.lower_echo")
	VeilSideEmbrace       = Key("veil.style.side_embrace")
	VeilDiagonalDrift     = Key("veil.style.diagonal_drift")
	VeilClassic           = Key("veil.style.classic")

	Minutes = Key("unit.minutes")

	ExitActive              = Key("exit.active")
	ExitDaemonClosing       = Key("exit.daemon.closing")
	ExitUpdating            = Key("exit.updating")
	ExitQuitAll             = Key("exit.quitall")
	ToastPortable           = Key("toast.update.portable")
	NotifyUpdateFailedTitle = Key("notify.update.failed.title")
	NotifyUpdateFailedBody  = Key("notify.update.failed.body")
	AlreadyOpen             = Key("instance.already")
	StartupInstalled        = Key("startup.installed")
	StartupRemoved          = Key("startup.removed")

	TrayReady                   = Key("tray.ready")
	TrayHoverReady              = Key("tray.hover.ready")
	TrayHoverDone               = Key("tray.hover.done")
	TrayHoverLeft               = Key("tray.hover.left")
	TrayHoverPaused             = Key("tray.hover.paused")
	TrayHoverRunning            = Key("tray.hover.running")
	TrayHoverFinished           = Key("tray.hover.finished")
	TrayHoverStatusLine         = Key("tray.hover.statusline")
	TrayHoverTotal              = Key("tray.hover.total")
	TrayHoverEnds               = Key("tray.hover.ends")
	TrayHoverCompleted          = Key("tray.hover.completed")
	TrayRunning                 = Key("tray.running")
	TrayPaused                  = Key("tray.paused")
	TrayFinished                = Key("tray.finished")
	TrayDismiss                 = Key("tray.dismiss")
	TrayRemainingStatus         = Key("tray.remaining.status")
	TrayPausedStatus            = Key("tray.paused.status")
	TrayNamedStatus             = Key("tray.named.status")
	TrayRunningTooltip          = Key("tray.running.tooltip")
	TrayPausedTooltip           = Key("tray.paused.tooltip")
	TrayOpen                    = Key("tray.open")
	TrayOpenTooltip             = Key("tray.open.tooltip")
	TrayStart                   = Key("tray.start")
	TrayStartTooltip            = Key("tray.start.tooltip")
	TrayStartPreset             = Key("tray.start.preset")
	TrayCustom                  = Key("tray.custom")
	TrayCustomTooltip           = Key("tray.custom.tooltip")
	TrayPause                   = Key("tray.pause")
	TrayResume                  = Key("tray.resume")
	TrayPauseTooltip            = Key("tray.pause.tooltip")
	TrayStop                    = Key("tray.stop")
	TrayStopTooltip             = Key("tray.stop.tooltip")
	TraySound                   = Key("tray.sound")
	TraySoundTooltip            = Key("tray.sound.tooltip")
	TraySoundSettings           = Key("tray.sound.settings")
	TraySoundSettingsTooltip    = Key("tray.sound.settings.tooltip")
	TraySoundPresetTooltip      = Key("tray.sound.preset.tooltip")
	TraySoundPreview            = Key("tray.sound.preview")
	TraySoundPreviewTooltip     = Key("tray.sound.preview.tooltip")
	TrayVolume                  = Key("tray.volume")
	TrayVolumeTooltip           = Key("tray.volume.tooltip")
	TrayVolumeValue             = Key("tray.volume.value")
	TrayVolumeLevel             = Key("tray.volume.level")
	TrayVolumeDown              = Key("tray.volume.down")
	TrayVolumeDownTooltip       = Key("tray.volume.down.tooltip")
	TrayVolumeUp                = Key("tray.volume.up")
	TrayVolumeUpTooltip         = Key("tray.volume.up.tooltip")
	TrayStartup                 = Key("tray.startup")
	TrayStartupTooltip          = Key("tray.startup.tooltip")
	MiniTimerHide               = Key("minitimer.hide")
	MiniTimerTitle              = Key("minitimer.title")
	MiniTimerEnabled            = Key("minitimer.enabled")
	MiniTimerDisplay            = Key("minitimer.display")
	MiniTimerFullscreen         = Key("minitimer.fullscreen")
	MiniTimerTheme              = Key("minitimer.theme")
	MiniTimerBackground         = Key("minitimer.background")
	MiniTimerSolid              = Key("minitimer.background.solid")
	MiniTimerAcrylic            = Key("minitimer.background.acrylic")
	MiniTimerBackgroundNA       = Key("minitimer.background.unavailable")
	MiniTimerOn                 = Key("minitimer.on")
	MiniTimerOff                = Key("minitimer.off")
	MiniTimerAutomatic          = Key("minitimer.automatic")
	MiniTimerPrimaryOnly        = Key("minitimer.primaryonly")
	MiniTimerFollowTUI          = Key("minitimer.followtui")
	MiniTimerHint               = Key("minitimer.hint")
	MiniTimerPreviewTitle       = Key("minitimer.preview.title")
	MiniTimerEnabledNote        = Key("minitimer.enabled.note")
	MiniTimerDisplayNote        = Key("minitimer.display.note")
	MiniTimerPrimaryNote        = Key("minitimer.display.primary.note")
	MiniTimerFullscreenNote     = Key("minitimer.fullscreen.note")
	MiniTimerBackgroundNote     = Key("minitimer.background.note")
	MiniTimerThemeNote          = Key("minitimer.theme.note")
	MiniTimerSaving             = Key("minitimer.saving")
	MiniTimerSaveTimeout        = Key("minitimer.save.timeout")
	MiniTimerChangedElsewhere   = Key("minitimer.changed.elsewhere")
	MiniTimerUnsupported        = Key("minitimer.unsupported")
	SettingsTitle               = Key("settings.title")
	SettingsSectionTitle        = Key("settings.section.title")
	SettingsGeneral             = Key("settings.general")
	SettingsAppearance          = Key("settings.appearance")
	SettingsAlerts              = Key("settings.alerts")
	SettingsTaskbar             = Key("settings.taskbar")
	SettingsTrayTooltip         = Key("settings.traytooltip")
	SettingsTrayTooltipNone     = Key("settings.traytooltip.none")
	SettingsTrayTooltipCompact  = Key("settings.traytooltip.compact")
	SettingsTrayTooltipDetailed = Key("settings.traytooltip.detailed")
	SettingsTrayTooltipNote     = Key("settings.traytooltip.note")
	SettingsTheme               = Key("settings.theme")
	SettingsThemeNote           = Key("settings.theme.note")
	SettingsBackdrop            = Key("settings.backdrop")
	SettingsBackdropNote        = Key("settings.backdrop.note")
	SettingsReadable            = Key("settings.readable")
	SettingsReadableNote        = Key("settings.readable.note")
	SettingsQuickCountdown      = Key("settings.quickcountdown")
	SettingsOpenTUI             = Key("settings.open.tui")
	SettingsBackground          = Key("settings.background")
	SettingsOpenTUINote         = Key("settings.open.tui.note")
	SettingsBackgroundNote      = Key("settings.background.note")
	SettingsMoveHint            = Key("settings.move.hint")
	SettingsChangeHint          = Key("settings.change.hint")
	SettingsOpenHint            = Key("settings.open.hint")
	SettingsToggleHint          = Key("settings.toggle.hint")
	SettingsStyleHint           = Key("settings.style.hint")
	SettingsCloseHint           = Key("settings.close.hint")
	SettingsUnavailable         = Key("settings.unavailable")
	SettingsUnsupported         = Key("settings.unsupported")

	SettingsStartupNote             = Key("settings.startup.note")
	SettingsStartupFailed           = Key("settings.startup.failed")
	SettingsReduceMotion            = Key("settings.reduce.motion")
	SettingsMotionNote              = Key("settings.motion.note")
	SettingsCompletionNotifications = Key("settings.completion.notifications")
	SettingsCompletionNote          = Key("settings.completion.note")
	SettingsAdvanced                = Key("settings.advanced")
	SettingsAdvancedNote            = Key("settings.advanced.note")
	SettingsSoundNote               = Key("settings.sound.note")
	SettingsMiniTimerNote           = Key("settings.minitimer.note")
	SettingsBackHint                = Key("settings.back.hint")
	NotifyCompletionTitle           = Key("notify.completion.title")
	NotifyCompletionBody            = Key("notify.completion.body")

	HelpSettings           = Key("help.settings")
	QuickUsage             = Key("quick.usage")
	QuickInvalidDuration   = Key("quick.invalid.duration")
	QuickTimerActive       = Key("quick.timer.active")
	QuickBusy              = Key("quick.busy")
	QuickUnsupported       = Key("quick.unsupported")
	QuickFailed            = Key("quick.failed")
	QuickStarted           = Key("quick.started")
	TrayUpdateAvailable    = Key("tray.update.available")
	TrayUpdateTooltip      = Key("tray.update.tooltip")
	TrayUpdateCheck        = Key("tray.update.check")
	TrayUpdateCheckTooltip = Key("tray.update.check.tooltip")
	TrayUpdateChecking     = Key("tray.update.checking")
	TrayUpdateUpToDate     = Key("tray.update.uptodate")
	TrayUpdateFailed       = Key("tray.update.failed")
	TrayQuit               = Key("tray.quit")
	TrayQuitTooltip        = Key("tray.quit.tooltip")
	TrayCurrentTooltip     = Key("tray.current.tooltip")
)

var texts = map[Key]string{
	Brand: "tuick·tack",

	StatusReady:      "ready",
	StatusRunning:    "running",
	StatusPaused:     "PAUSED",
	StatusFinished:   "time's up!",
	StatusOffline:    "offline",
	StatusConnecting: "connecting",

	InputPlaceholder:    "25 · 12:30 · 90s · 1h30m",
	DurationField:       "Duration (25m)",
	StartDuration:       "[Enter] Start",
	StartSelectedPreset: "[Enter] Start preset",
	AddPresetChip:       "+ Add",
	FinishedTitle:       "%s completed",
	FinishedSummary:     "%s completed · %s",
	FinishedMeta:        "[r] restart · [Enter] close",
	EndsAt:              "ends at %s",
	TimeAt:              "at %s",
	HeaderOnHold:        "on hold",
	Completed:           "%s completed",
	UpdateAvailable:     "Update available",
	UpdateShort:         "Update",
	UpdateArrow:         "→",
	UpdateChecking:      "Checking for updates…",

	UpdateFromTo:             "%s → %s",
	UpdateTypeSetup:          "Setup",
	UpdateTypePortable:       "Portable",
	UpdateStatusInstalled:    "Installed",
	UpdateStatusNotInstalled: "Not installed",
	UpdateStatusInUse:        "In use",
	UpdateStatusNotInUse:     "Not in use",
	UpdateStatusNotInRelease: "Not available",
	UpdateOtherShort:         "This is not the copy you use; settings carry over.",
	UpdateCurrentSetup:       "Updates this copy.",
	UpdateCurrentPortable:    "Saves the new .exe to Downloads.",
	UpdateInstallShort:       "install",
	UpdateInstalledBadge:     "Installed · %s",
	UpdatePortableBadge:      "Portable · tuick-tack.exe",
	UpdateInstall:            "install update",
	UpdateDownloadPortable:   "download portable",
	UpdateInstallSetup:       "install with setup",
	UpdateReleasePage:        "release page",
	UpdateDownloadShort:      "download",
	UpdateReleaseShort:       "github",
	UpdateLater:              "later",
	UpdateSetupNote:          "Install runs the setup and reopens Tuick-Tack.",
	UpdatePortableNote:       "Download saves the portable .exe to Downloads.",
	UpdateChooseInstalled:    "Install updates this copy. Download saves the portable .exe.",
	UpdateChoosePortable:     "Download saves the .exe. Install adds a Documents copy.",
	UpdateTimerTitle:         "Countdown active",
	UpdateTimerBody:          "Installing the update restarts Tuick-Tack.",
	UpdateTimerWarn:          "The countdown (%s) will be lost.",
	UpdateTimerPortable:      "The portable download does not restart the app.",
	UpdateContinue:           "continue",
	UpdateBack:               "back",
	UpdateDownloading:        "Downloading…",
	UpdateVerifying:          "Verifying…",
	UpdateInstalling:         "Installing… Tuick-Tack will restart.",
	UpdateRestarting:         "Installing update…",
	UpdateInProgress:         "Update in progress",
	UpdatePortableTitle:      "Portable update",
	UpdatePortableSaved:      "Portable update saved",
	UpdatePortablePath:       "Saved to %s",
	UpdatePortableDone:       "The current version keeps running. Replace it when convenient.",
	UpdateOpenFolder:         "open folder",
	UpdateFailed:             "Update failed",
	UpdateRetry:              "try again",
	UpdateUnavailable:        "Update install is not available",
	UpdateNoAssets:           "This release has no downloadable files",
	UpdateTimerActive:        "Confirm the restart to continue",
	UpdateNetwork:            "Could not download the update",
	UpdateChecksum:           "The download failed verification",
	UpdateWrite:              "Could not save the update",
	UpdateBusy:               "Another update is already running",
	UpdateSetupFailed:        "The installer did not finish",
	UpdateSize:               "%s of %s",
	UpdatePreparing:          "Preparing…",
	UpdateWait:               "This may take a moment.",
	UpdateStepsSetup:         "Download · Verify · Install · Reopen",
	UpdateStepsPortable:      "Download · Verify · Done",
	UpdateNotesTitle:         "What's new in %s",
	UpdateHintSelect:         "[Enter] select",
	UpdateHintTab:            "[Tab] type",
	UpdateHintNotes:          "[↑/↓] notes",
	UpdateHintGithub:         "[g] github",
	UpdateHintLater:          "[Esc] later",
	UpdateHintWarn:           "[Enter] continue · [Esc] back",
	UpdateHintPortable:       "[o] open folder · [Enter] close",
	UpdateHintFailed:         "[Enter] try again · [g] github · [Esc] close",
	UpdateMacPortableBadge:   "Portable · Tuick-Tack.app",
	UpdateMacCurrent:         "Downloads the .zip; replace Tuick-Tack.app.",
	UpdateMacTitle:           "macOS update",
	UpdateMacSaved:           "macOS update downloaded",
	UpdateMacDone:            "Unzip it and replace the current Tuick-Tack.app.",
	UpdateMacUnavailable:     "Update download is not available",
	UpdateMacDownloadShort:   "download for macOS",
	ToastMacPortable:         "macOS update %s saved to Downloads",
	NotifyFoundTitle:         "Update available",
	NotifyFoundBody:          "Version %s is available. Click to open the release page.",
	NotifyUpToDateTitle:      "You're up to date",
	NotifyUpToDateBody:       "You have the latest version (%s).",
	NotifyFailedTitle:        "Update check failed",
	NotifyFailedBody:         "Could not reach GitHub. Try again later.",

	ControlsIdle:     "[p] presets · [s] stats · [h] help · [q] quit",
	ControlsRunning:  "[←/→] [Enter] · [Space] pause · [Esc] stop · [h] help",
	ControlsPaused:   "[←/→] [Enter] · [Space] resume · [Esc] stop · [h] help",
	ControlsFinished: "[s] stats · [h] help",
	CompactIdle:      "[Enter] start · [←→] preset · [q] quit",
	CompactRunning:   "[Space] pause · [Esc] stop · [q] quit",
	CompactPaused:    "[Space] resume · [Esc] stop · [q] quit",
	CompactFinished:  "[r] restart · [Enter] close · [q] quit",
	CompactStopHint:  "[Enter] yes · [Esc] no",
	HeroFinished:     "TIME'S UP!",
	HeroDone:         "DONE!",
	HeroFinishedWord: "FINISHED!",
	HeroTimeOut:      "TIME OUT!",
	HeroTheEnd:       "THE END!",
	HeroBingo:        "BINGO!",
	LabelFocus:       "Focus",
	RepeatHint:       "Restart",
	Stop:             "Stop",
	CloseHint:        "Close",

	ControlsIdleShort:     "[p] presets · [h] help",
	ControlsRunningShort:  "[Space] pause · [h] help",
	ControlsPausedShort:   "[Space] resume · [h] help",
	ControlsFinishedShort: "[r] restart · [h] help",

	StatsTitle:            "Statistics",
	StatsOverview:         "Overview",
	StatsActivity:         "Activity",
	StatsPresets:          "Presets",
	StatsRecent:           "Sessions",
	StatsRange7:           "7 days",
	StatsRange30:          "30 days",
	StatsRange90:          "90 days",
	StatsRangeAll:         "all time",
	StatsLoading:          "Loading…",
	StatsUnavailable:      "Statistics are not available",
	StatsFocused:          "focused",
	StatsSessions:         "sessions",
	StatsSession:          "session",
	StatsCompleted:        "completed",
	StatsOfFinished:       "of finished",
	StatsVsPrev:           "vs prev %s",
	StatsStreak:           "%d-day streak",
	StatsBestStreak:       "best %d",
	StatsLongest:          "longest %s",
	StatsBusiest:          "busiest weekday %s · %02d:00",
	StatsFocusPerDay:      "Focus trend",
	StatsLastDays:         "last %d days",
	StatsRecordsHead:      "All-time records",
	StatsMax:              "max %s",
	StatsHeatLess:         "less",
	StatsHeatMore:         "more",
	StatsWhenFocus:        "when you focus",
	StatsByHour:           "start hour",
	StatsByWeekday:        "weekday",
	StatsNoSessions:       "no sessions",
	StatsInsight:          "your busiest weekday is %s · %02d:00",
	StatsWeeks:            "%d weeks",
	StatsPresetsHead:      "Focus by preset",
	StatsRuns:             "sessions",
	StatsMostUsed:         "top: %s",
	StatsAvgSession:       "avg session %s",
	StatsWhen:             "started",
	StatsPlanned:          "Planned",
	StatsLabel:            "label",
	StatsOutcome:          "Outcome",
	StatsDone:             "✓ completed",
	StatsStopped:          "· stopped at %s",
	StatsReplaced:         "· replaced at %s",
	StatsToday:            "today %s",
	StatsYesterday:        "yesterday %s",
	StatsYesterdayShort:   "yest %s",
	StatsShowing:          "showing %d of %d sessions",
	StatsQuickCountdown:   "Quick countdown",
	StatsAnyOutcome:       "All outcomes",
	StatsOutcomeCompleted: "Completed",
	StatsOutcomeStopped:   "Stopped",
	StatsOutcomeReplaced:  "Replaced",
	StatsSessionCount:     "%d sessions",
	StatsNoMatches:        "No sessions match these filters.",
	StatsNoPeriod:         "No sessions in this period.",
	StatsActiveDays:       "%d active days",
	StatsCompletionDetail: "%d of %d",
	StatsFocusTime:        "Focus time",
	StatsCompletion:       "Completion",
	StatsRefresh:          "Refreshing…",
	StatsBack:             "[Esc] Back",
	StatsPeriodShort:      "%dd",
	StatsViewSessions:     "[Enter] Sessions",
	StatsCalendarKeys:     "[ / ] day",
	StatsElapsed:          "Elapsed",
	StatsStart:            "Start",
	StatsSessionColumn:    "Session",
	StatsSessionShort:     "Name",
	StatsPlanShort:        "Plan",
	StatsSessionHeading:   "Sessions",
	StatsTrendBin:         "%d days / bar",
	StatsCalendar:         "Focus calendar",
	StatsPresetCompletion: "%d/%d complete",
	StatsPresetKeys:       "[↑/↓] preset",
	StatsScrollKeys:       "[↑/↓] Scroll",
	StatsAllShort:         "All",
	StatsClose:            "[Esc] Close",
	StatsSummary:          "Summary",
	StatsLog:              "Log",
	StatsOlderDaemon:      "Statistics need a newer daemon.",
	StatsRestartDaemon:    "Use Shift+Q, then reopen Tuick-Tack.",
	StatsViewLog:          "[Enter] Log",
	StatsEmptyTitle:       "No sessions yet",
	StatsEmptyBody:        "Finish or stop a countdown and it lands here.",
	StatsHint:             "[←/→] section · [t] range · [↑/↓] scroll · [Esc] close",
	StatsHintSection:      "[←/→] section · [↑/↓] scroll · [Esc] close",
	StatsHintActivity:     "[←/→] section · [↑/↓] scroll · [mouse] day · [Esc] close",
	StatsHintNarrow:       "[←/→] · [↑/↓] scroll · [Esc] close",
	StatsHintShort:        "[←/→] section · [Esc] close",

	WeekdayMon: "Mon",
	WeekdayTue: "Tue",
	WeekdayWed: "Wed",
	WeekdayThu: "Thu",
	WeekdayFri: "Fri",
	WeekdaySat: "Sat",
	WeekdaySun: "Sun",

	MonthJan: "Jan",
	MonthFeb: "Feb",
	MonthMar: "Mar",
	MonthApr: "Apr",
	MonthMay: "May",
	MonthJun: "Jun",
	MonthJul: "Jul",
	MonthAug: "Aug",
	MonthSep: "Sep",
	MonthOct: "Oct",
	MonthNov: "Nov",
	MonthDec: "Dec",

	SoundTitle:      "Sound",
	SoundOn:         "Sound on",
	SoundOff:        "Sound off",
	SoundVolume:     "Volume",
	SoundPreview:    "preview",
	SoundMute:       "mute",
	SoundUnmute:     "unmute",
	SoundHint:       "[↑↓] sound · [←→] volume",
	SoundActionHint: "[Space] preview · [m] mute · [Esc] close",
	SoundChime:      "Chime",
	SoundMarimba:    "Marimba",
	SoundDigital:    "Digital",
	SoundDeep:       "Deep",
	SoundPulse:      "Pulse",
	SoundCoin:       "Coin",
	SoundWave:       "Wave",
	SoundBlip:       "Blip",

	SoundSettingsHint: "[Space] preview · [m] mute · [Esc] back",

	ThemeTitle: "Themes",
	ThemeHint:  "↑↓ preview · Enter apply · Esc cancel",

	ThemeCatppuccin:        "Catppuccin Mocha",
	ThemeTokyoNight:        "Tokyo Night",
	ThemeDracula:           "Dracula",
	ThemeMaterialPalenight: "Material Palenight",
	ThemeGruvbox:           "Gruvbox Dark",
	ThemeNord:              "Nord",
	ThemeEverforest:        "Everforest Dark",
	ThemeKanagawa:          "Kanagawa Wave",
	ThemeRosePine:          "Rose Pine",
	ThemeOsakaJade:         "Osaka Jade",
	ThemeRistretto:         "Ristretto",
	ThemeMatteBlack:        "Matte Black",
	ThemeVantablack:        "Vantablack",

	Apply:    "apply",
	Pause:    "pause",
	Resume:   "resume",
	PlusMin:  "+1 min",
	MinusMin: "-1 min",
	Cancel:   "cancel",
	Add:      "add",
	Edit:     "edit",
	Delete:   "delete",
	Restore:  "defaults",
	Close:    "close",
	Start:    "start",
	Repeat:   "repeat",
	Quit:     "quit",
	Yes:      "yes",
	No:       "no",
	Save:     "save",
	Back:     "back",

	HelpTitle: "Help",

	HelpSectionTimer:    "TIMER",
	HelpSectionDuration: "DURATION",
	HelpSectionPanels:   "PANELS",
	HelpSectionDisplay:  "DISPLAY",
	HelpSectionApp:      "APP",

	HelpStart:             "[Enter] start the duration",
	HelpPause:             "[Space] pause or resume",
	HelpCancel:            "[Esc] stop (asks first)",
	HelpAdjust:            "[+/-] adjust one minute",
	HelpRepeat:            "[r] restart after finish",
	HelpFormats:           "25 · 12:30 · 90s · 1h30m",
	HelpPickPreset:        "[←/→] pick a preset",
	HelpPresets:           "[p] presets",
	HelpSound:             "[v] sound",
	HelpMute:              "[m] mute or unmute",
	HelpStats:             "[s] Statistics",
	HelpUpdate:            "[u] check for updates",
	HelpTheme:             "[t] themes (idle only)",
	HelpBackground:        "[b] cycle backgrounds",
	HelpReadable:          "[n] readable bands",
	HelpReadableNote:      "only with %s",
	HintEnableReadable:    "[n] Enable readable bands",
	HelpMiniTimer:         "[M] toggle mini timer",
	HelpMiniTimerSettings: "[w] mini timer settings",
	HelpSettings:          "[c] Settings",
	HelpQuit:              "[q] close the TUI",
	HelpQuitAll:           "[Shift+Q] close the TUI and daemon",
	HelpTrayNote:          "the tray keeps running",
	HelpClose:             "[h/Esc/Backspace] close help",

	HelpNarrowStartPause:   "[Enter] start · [Space] pause",
	HelpNarrowCancelAdjust: "[Esc] stop · [+/-] 1 min",
	HelpNarrowRepeat:       "[r] restart after finish",
	HelpNarrowPanels:       "[p] presets · [v] sound",
	HelpNarrowPanelsMore:   "[s] stats · [u] update · [m] mute",
	HelpNarrowDisplay:      "[t] theme (idle) · [b] cycle backgrounds",
	HelpNarrowReadable:     "[n] readable bands",
	HelpNarrowMiniTimer:    "[M] toggle mini timer · [w] settings",
	HelpNarrowQuit:         "[q] quit · [h/Esc/Backspace] close help",
	HelpNarrowQuitAll:      "[Shift+Q] quit everything",

	PresetsTitle:      "Presets",
	PresetsEmpty:      "No presets yet. Press [a] to add one.",
	PresetsHint:       "[↑↓] move · [Tab] buttons · [Enter] start · [Esc] close",
	PresetsActionHint: "[←→] choose · [Enter] run · [Tab] back · [Esc] close",
	PresetNewTitle:    "New preset",
	PresetEditTitle:   "Edit preset",
	PresetName:        "Name",
	PresetDuration:    "Duration",
	PresetFormHint:    "[Tab] field · [Enter] save · [Esc] cancel",
	PresetDeleteTitle: "Delete “%s”?",

	StopTitle: "Stop the countdown?",

	Disconnected: "Daemon disconnected — retrying…",
	Connecting:   "Connecting to the daemon…",
	DaemonOnline: "Connected",
	DaemonLost:   "Connection lost — retrying…",

	ErrorDuration:   "Use 25, 12:30, 90s or 1h30m",
	ErrorLabel:      "Name must be 1-32 characters",
	ErrorPresets:    "You can keep up to 16 presets",
	ErrorNoPreset:   "Enter a duration or add a preset",
	ErrorOffline:    "The daemon is offline",
	ErrorOpenURL:    "Could not open GitHub",
	ErrorOpenFolder: "Could not open the Downloads folder",
	ErrorUpdate:     "Update check failed",

	ToastAdded:       "“%s” added",
	ToastUpdated:     "“%s” updated",
	ToastDeleted:     "Preset deleted",
	ToastRestored:    "Default presets restored",
	ToastTheme:       "%s theme",
	ToastBackground:  "%s background",
	ToastReadableOn:  "Readable bands on",
	ToastReadableOff: "Readable bands off",
	ToastSoundOn:     "Sound on",
	ToastSoundOff:    "Sound off",
	ToastReplaced:    "Countdown replaced",
	ToastUpdateFound: "%s available",
	ToastUpToDate:    "Up to date (latest %s)",
	ToastQuitting:    "Closing Tuick-Tack…",

	BackgroundAuroraVeil: "Aurora Veil",
	BackgroundStars:      "Stars",
	BackgroundRain:       "Rain",
	BackgroundAcrylic:    "Acrylic",
	BackgroundSolid:      "Solid",

	VeilStyleTitle:        "Aurora Veil · Style",
	VeilStyleSettingsNote: "Change the look of Aurora Veil",
	VeilStyleHint:         "←/→ preview",
	VeilFreeEnds:          "Free Ends",
	VeilLowerEcho:         "Lower Echo",
	VeilSideEmbrace:       "Side Embrace",
	VeilDiagonalDrift:     "Diagonal Drift",
	VeilClassic:           "Classic",

	Minutes: "min",

	ExitActive:              "The countdown is still running in the tray.",
	ExitDaemonClosing:       "The daemon quit; closing.",
	ExitUpdating:            "Updating Tuick-Tack; it will reopen.",
	ExitQuitAll:             "Tuick-Tack closed.",
	ToastPortable:           "Portable %s saved to Downloads",
	NotifyUpdateFailedTitle: "Update failed",
	NotifyUpdateFailedBody:  "The previous version is still installed. Open Tuick-Tack and try again.",

	AlreadyOpen: "Tuick-Tack is already open.",

	StartupInstalled: "Tuick-Tack will start with Windows.",
	StartupRemoved:   "Tuick-Tack will no longer start with Windows.",

	TrayReady:                   "Tuick-Tack · ready",
	TrayHoverReady:              "Ready",
	TrayHoverDone:               "Done!",
	TrayHoverLeft:               "%s left",
	TrayHoverPaused:             "Paused",
	TrayHoverRunning:            "Running",
	TrayHoverFinished:           "Finished",
	TrayHoverStatusLine:         "%s · %s",
	TrayHoverTotal:              "%s total",
	TrayHoverEnds:               "Ends at %s",
	TrayHoverCompleted:          "%s completed",
	TrayRunning:                 "Tuick-Tack · %s remaining",
	TrayPaused:                  "Tuick-Tack · %s paused",
	TrayFinished:                "Tuick-Tack · time's up!",
	TrayDismiss:                 "Dismiss",
	TrayRemainingStatus:         "%s remaining",
	TrayPausedStatus:            "%s paused",
	TrayNamedStatus:             "%s · %s",
	TrayRunningTooltip:          "Tuick-Tack · %s remaining (%s)",
	TrayPausedTooltip:           "Tuick-Tack · %s paused (%s)",
	TrayOpen:                    "Open Tuick-Tack",
	TrayOpenTooltip:             "Open the terminal UI",
	TrayStart:                   "Start",
	TrayStartTooltip:            "Start a preset",
	TrayStartPreset:             "Start %s",
	TrayCustom:                  "Custom…",
	TrayCustomTooltip:           "Type a duration in the TUI",
	TrayPause:                   "Pause",
	TrayResume:                  "Resume",
	TrayPauseTooltip:            "Pause the countdown",
	TrayStop:                    "Stop",
	TrayStopTooltip:             "Stop the countdown",
	TraySound:                   "Sound",
	TraySoundTooltip:            "Play the selected sound at zero",
	TraySoundSettings:           "Sound settings",
	TraySoundSettingsTooltip:    "Choose the completion sound",
	TraySoundPresetTooltip:      "Use %s at zero",
	TraySoundPreview:            "Preview",
	TraySoundPreviewTooltip:     "Play the selected sound",
	TrayVolume:                  "Volume",
	TrayVolumeTooltip:           "Completion sound volume",
	TrayVolumeValue:             "Volume %d%%",
	TrayVolumeLevel:             "%d%%",
	TrayVolumeDown:              "-5%",
	TrayVolumeDownTooltip:       "Lower the volume by 5%",
	TrayVolumeUp:                "+5%",
	TrayVolumeUpTooltip:         "Raise the volume by 5%",
	TrayStartup:                 "Start with Windows",
	TrayStartupTooltip:          "Launch the daemon at sign-in",
	MiniTimerHide:               "Hide mini timer",
	MiniTimerTitle:              "Mini timer",
	MiniTimerEnabled:            "Enabled",
	MiniTimerDisplay:            "Display",
	MiniTimerFullscreen:         "Show over fullscreen",
	MiniTimerTheme:              "Theme",
	MiniTimerBackground:         "Background",
	MiniTimerSolid:              "Solid",
	MiniTimerAcrylic:            "Acrylic",
	MiniTimerBackgroundNA:       "Unavailable",
	MiniTimerOn:                 "On",
	MiniTimerOff:                "Off",
	MiniTimerAutomatic:          "Automatic",
	MiniTimerPrimaryOnly:        "Primary only",
	MiniTimerFollowTUI:          "Follow TUI",
	MiniTimerHint:               "[↑/↓] move  [←/→] change",
	MiniTimerPreviewTitle:       "Taskbar preview",
	MiniTimerEnabledNote:        "Show the widget during a countdown.",
	MiniTimerDisplayNote:        "Automatic prefers an available primary taskbar.",
	MiniTimerPrimaryNote:        "Use only the primary display's taskbar.",
	MiniTimerFullscreenNote:     "Allow the widget over fullscreen apps.",
	MiniTimerBackgroundNote:     "Acrylic requires Windows transparency support.",
	MiniTimerThemeNote:          "Follow TUI or choose a separate theme.",
	MiniTimerSaving:             "Saving mini timer theme...",
	MiniTimerSaveTimeout:        "Could not confirm mini timer theme; try again.",
	MiniTimerChangedElsewhere:   "Mini timer theme changed elsewhere.",
	MiniTimerUnsupported:        "Mini timer settings require a newer daemon",
	SettingsTitle:               "Settings",
	SettingsSectionTitle:        "Settings › %s",
	SettingsGeneral:             "GENERAL",
	SettingsAppearance:          "APPEARANCE",
	SettingsAlerts:              "ALERTS",
	SettingsTaskbar:             "TASKBAR",
	SettingsTrayTooltip:         "Tray tooltip",
	SettingsTrayTooltipNone:     "None",
	SettingsTrayTooltipCompact:  "Compact",
	SettingsTrayTooltipDetailed: "Detailed",
	SettingsTrayTooltipNote:     "Choose what the tray icon shows on hover",
	SettingsTheme:               "Theme",
	SettingsThemeNote:           "Preview a color palette for the TUI",
	SettingsBackdrop:            "Background",
	SettingsBackdropNote:        "Choose what appears behind the timer",
	SettingsReadable:            "Readable bands",
	SettingsReadableNote:        "Add contrast behind text",
	SettingsQuickCountdown:      "Quick countdown",
	SettingsOpenTUI:             "Open TUI",
	SettingsBackground:          "Run in background",
	SettingsOpenTUINote:         "tuicktack 5m starts a timer in the TUI",
	SettingsBackgroundNote:      "tuicktack 5m runs in the background",
	SettingsMoveHint:            "[↑/↓] Move",
	SettingsChangeHint:          "[←/→] Change",
	SettingsOpenHint:            "[Enter] Open",
	SettingsToggleHint:          "[Enter] Toggle",
	SettingsStyleHint:           "[←/→] Change  [Enter] Style",
	SettingsCloseHint:           "[Esc] Close",
	SettingsUnavailable:         "Unavailable",
	SettingsUnsupported:         "Requires a newer daemon",

	SettingsStartupNote:             "Starts in the tray when you sign in",
	SettingsStartupFailed:           "Could not change Start with Windows",
	SettingsReduceMotion:            "Reduce motion",
	SettingsMotionNote:              "Static backdrop; no flashes or confetti",
	SettingsCompletionNotifications: "Completion notifications",
	SettingsCompletionNote:          "Silent toast when the TUI is unfocused",
	SettingsAdvanced:                "Advanced",
	SettingsAdvancedNote:            "Adjust readability and motion",
	SettingsSoundNote:               "Choose the alarm sound and volume",
	SettingsMiniTimerNote:           "Configure the countdown on the taskbar",
	SettingsBackHint:                "[Esc] Back",
	NotifyCompletionTitle:           "Countdown complete",
	NotifyCompletionBody:            "%s has finished.",

	QuickUsage:             "usage: tuicktack DURATION  (for example tuicktack 5m)",
	QuickInvalidDuration:   "Invalid duration. Use 25, 12:30, 90s or 1h30m.",
	QuickTimerActive:       "A countdown is already running or paused; it was left unchanged.",
	QuickBusy:              "Tuick-Tack is busy updating; try again in a moment.",
	QuickUnsupported:       "The running Tuick-Tack daemon does not support quick countdowns. Quit it and try again.",
	QuickFailed:            "Could not start the countdown: %v",
	QuickStarted:           "Started %s countdown.",
	TrayUpdateAvailable:    "Update available: %s",
	TrayUpdateTooltip:      "Open the release page",
	TrayUpdateCheck:        "Check for updates",
	TrayUpdateCheckTooltip: "Contact GitHub for the latest release",
	TrayUpdateChecking:     "Checking for updates…",
	TrayUpdateUpToDate:     "Up to date (%s)",
	TrayUpdateFailed:       "Update check failed",
	TrayQuit:               "Quit",
	TrayQuitTooltip:        "Quit Tuick-Tack",
	TrayCurrentTooltip:     "Current countdown",
}

// HeroFinishedChoices are the big celebration words. The TUI picks one per
// finish; every one fits the hero at scale 2 with proportional spacing.
var HeroFinishedChoices = []Key{
	HeroFinished,
	HeroDone,
	HeroFinishedWord,
	HeroTimeOut,
	HeroTheEnd,
	HeroBingo,
}

// SoundLabel returns the user-facing label for a stable sound ID.
func SoundLabel(id string) string {
	switch id {
	case config.SoundChime:
		return T(SoundChime)
	case config.SoundMarimba:
		return T(SoundMarimba)
	case config.SoundDigital:
		return T(SoundDigital)
	case config.SoundDeep:
		return T(SoundDeep)
	case config.SoundPulse:
		return T(SoundPulse)
	case config.SoundCoin:
		return T(SoundCoin)
	case config.SoundWave:
		return T(SoundWave)
	case config.SoundBlip:
		return T(SoundBlip)
	default:
		return id
	}
}

// ThemeLabel returns the user-facing label for a stable theme ID.
func ThemeLabel(id string) string {
	switch id {
	case config.ThemeCatppuccin:
		return T(ThemeCatppuccin)
	case config.ThemeTokyoNight:
		return T(ThemeTokyoNight)
	case config.ThemeDracula:
		return T(ThemeDracula)
	case config.ThemeMaterialPalenight:
		return T(ThemeMaterialPalenight)
	case config.ThemeGruvbox:
		return T(ThemeGruvbox)
	case config.ThemeNord:
		return T(ThemeNord)
	case config.ThemeEverforest:
		return T(ThemeEverforest)
	case config.ThemeKanagawa:
		return T(ThemeKanagawa)
	case config.ThemeRosePine:
		return T(ThemeRosePine)
	case config.ThemeOsakaJade:
		return T(ThemeOsakaJade)
	case config.ThemeRistretto:
		return T(ThemeRistretto)
	case config.ThemeMatteBlack:
		return T(ThemeMatteBlack)
	case config.ThemeVantablack:
		return T(ThemeVantablack)
	default:
		return id
	}
}

// WeekdayShort returns the short weekday name for Monday=0..Sunday=6.
func WeekdayShort(index int) string {
	switch index {
	case 0:
		return T(WeekdayMon)
	case 1:
		return T(WeekdayTue)
	case 2:
		return T(WeekdayWed)
	case 3:
		return T(WeekdayThu)
	case 4:
		return T(WeekdayFri)
	case 5:
		return T(WeekdaySat)
	case 6:
		return T(WeekdaySun)
	default:
		return ""
	}
}

// WeekdayNarrow returns the two-letter weekday abbreviation for
// Monday=0..Sunday=6.
func WeekdayNarrow(index int) string {
	runes := []rune(WeekdayShort(index))
	if len(runes) > 2 {
		runes = runes[:2]
	}
	return string(runes)
}

// MonthShort returns the short month name.
func MonthShort(month time.Month) string {
	switch month {
	case time.January:
		return T(MonthJan)
	case time.February:
		return T(MonthFeb)
	case time.March:
		return T(MonthMar)
	case time.April:
		return T(MonthApr)
	case time.May:
		return T(MonthMay)
	case time.June:
		return T(MonthJun)
	case time.July:
		return T(MonthJul)
	case time.August:
		return T(MonthAug)
	case time.September:
		return T(MonthSep)
	case time.October:
		return T(MonthOct)
	case time.November:
		return T(MonthNov)
	case time.December:
		return T(MonthDec)
	default:
		return ""
	}
}

// T returns the localized message. Format arguments are applied with
// fmt.Sprintf; no arguments returns the raw string.
func T(key Key, args ...any) string {
	s, ok := texts[key]
	if !ok {
		return string(key)
	}
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// BackgroundName returns the display name of a background ID. Unknown IDs fall
// back to Aurora Veil so the toast always has a label.
func BackgroundName(name string) string {
	switch name {
	case config.BackgroundAuroraVeil:
		return T(BackgroundAuroraVeil)
	case config.BackgroundStars:
		return T(BackgroundStars)
	case config.BackgroundRain:
		return T(BackgroundRain)
	case config.BackgroundAcrylic:
		return T(BackgroundAcrylic)
	default:
		return T(BackgroundAuroraVeil)
	}
}
