package settings

import (
	"GlideFTP/internal/background"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type Settings struct {
	Theme                          string `json:"theme"`
	Language                       string `json:"language"`
	MaxConcurrentTransfers         int    `json:"maxConcurrentTransfers"`
	DefaultLocalDir                string `json:"defaultLocalDir"`
	DefaultPort                    int    `json:"defaultPort"`
	ConnectionTimeoutSec           int    `json:"connectionTimeoutSec"`
	ShowHiddenFiles                bool   `json:"showHiddenFiles"`
	ConfirmOnDelete                bool   `json:"confirmOnDelete"`
	DateFormat                     string `json:"dateFormat"`
	MaxTransferSpeedKBps           int    `json:"maxTransferSpeedKBps"`
	AccentColor                    string `json:"accentColor"`
	AccentGradient                 bool   `json:"accentGradient"`
	AccentColor2                   string `json:"accentColor2"`
	AccentGradientAngle            int    `json:"accentGradientAngle"` // degrees, 0-360
	MaxConnections                 int    `json:"maxConnections"`
	ConnectCardShadow              bool   `json:"connectCardShadow"`
	Animations                     bool   `json:"animations"` // v1.8.2 #168: interface animations (queue panel...)
	WindowWidth                    int    `json:"windowWidth"`
	WindowHeight                   int    `json:"windowHeight"`
	StartMaximized                 bool   `json:"startMaximized"`
	ShowWindowSizeBadge            bool   `json:"showWindowSizeBadge"` // "W × H" badge while resizing (WindowSizeOverlay)
	CloseSiteManagerOnClickOutside bool   `json:"closeSiteManagerOnClickOutside"`
	DoubleClickNavigateUp          bool   `json:"doubleClickNavigateUp"`
	NotificationSoundEnabled       bool   `json:"notificationSoundEnabled"`
	NotificationSound              string `json:"notificationSound"`
	// Notification sound volume in percent (0-100) of the system volume (v1.8.1)
	NotificationVolume int `json:"notificationVolume"`
	// Speaker button next to the volume slider: no sound, volume kept (v1.8.1)
	NotificationMuted bool `json:"notificationMuted"`
	// In-app bubble (bottom right) when the whole transfer queue is finished.
	QueueDoneBubble bool `json:"queueDoneBubble"`
	// Last command line chosen for "Run a command" after the queue (pre-filled
	// the next time). Only this one string is kept.
	QueueDoneCommand string `json:"queueDoneCommand"`
	// Original file name of the user-supplied sound (NotificationSound "custom"),
	// the file itself lives in the config dir (see app_sound.go). "" = none.
	CustomSoundName string `json:"customSoundName"`
	// Section of the custom sound played, chosen in the sound trimmer (v1.8.1),
	// in seconds. CustomSoundEnd 0 = none: its first 5 seconds are played.
	CustomSoundStart float64 `json:"customSoundStart"`
	CustomSoundEnd   float64 `json:"customSoundEnd"`
	// Remember listed remote folders to speed up searches (opt-in, see
	// internal/searchindex). SearchIndexAsked: the first-launch explanation
	// popup has been answered on this device.
	SearchIndexEnabled bool `json:"searchIndexEnabled"`
	SearchIndexAsked   bool `json:"searchIndexAsked"`
	// First steps window (v1.8.2 #182): language, theme + animations, search
	// index, shown once on the very first launch. A settings file written by
	// an older version has no such key: Load counts it as done (an update
	// never shows it).
	OnboardingDone bool `json:"onboardingDone"`
	// Look for a newer GitHub release at startup (app_update.go).
	// SkippedUpdateVersion: "Ignorer cette version" was clicked for it, no
	// banner until a newer one is published.
	CheckUpdates         bool   `json:"checkUpdates"`
	SkippedUpdateVersion string `json:"skippedUpdateVersion"`
	// Synchronized browsing (Ctrl+Y): create the folder missing on the
	// other side without asking (the dialog's "create and don't ask again").
	SyncCreateMissing bool `json:"syncCreateMissing"`
	// Panel comparison (Ctrl+O): criterion "size" or "date", and whether
	// identical files are hidden while it is on.
	CompareBy            string `json:"compareBy"`
	CompareHideIdentical bool   `json:"compareHideIdentical"`
	// Align the rows of both panels (gaps where a name is missing), like FileZilla.
	CompareAlign bool `json:"compareAlign"`
	// Sort file names character by character like FileZilla (dot names,
	// then UPPER CASE, then lower case) instead of the explorer order.
	CaseSensitiveSort bool `json:"caseSensitiveSort"`
	// Master password: lock after this much inactivity (v1.8.1). 0 = never.
	// AutoLockUnit "minutes" or "hours". Only used when the master password
	// is on (its own state lives in security.json, never in this file).
	AutoLockValue int    `json:"autoLockValue"`
	AutoLockUnit  string `json:"autoLockUnit"`
	// Hold Delete to delete (v1.8.1 #162): a red bar fills the selected rows
	// for HoldToDeleteSeconds (1-3, to the tenth), then they are deleted
	// without the dialog.
	HoldToDelete        bool    `json:"holdToDelete"`
	HoldToDeleteSeconds float64 `json:"holdToDeleteSeconds"`
	// Quick preview with Space (v1.8.1 #166): "hold" = shown while Space is
	// held (default), "mixed" = a short press keeps it open.
	PreviewSpaceMode string `json:"previewSpaceMode"`
	// Window background pictures (v1.8.2 #188), each with its own effects:
	// Background = home screen (the connection card lets it show through at
	// BackgroundCardOpacity 40-100 %). Once connected (only when
	// BackgroundConnectedOn) a saved site shows the home picture or its own,
	// with its own effects (see sites.Site); BackgroundConnected = the
	// effects (no picture) of a connection without a saved site. The panels
	// let it show through at BackgroundPanelOpacity 40-100 %.
	// BackgroundScope ("home" / "both") is the first form of the switch: only
	// read to migrate an older file.
	Background             background.Background `json:"background"`
	BackgroundCardOpacity  int                   `json:"backgroundCardOpacity"`
	BackgroundConnectedOn  bool                  `json:"backgroundConnectedOn"`
	BackgroundConnected    background.Background `json:"backgroundConnected"`
	BackgroundScope        string                `json:"backgroundScope,omitempty"`
	BackgroundPanelOpacity int                   `json:"backgroundPanelOpacity"`
}

func Default() *Settings {
	home, _ := os.UserHomeDir()
	return &Settings{
		Theme:                          "dark",
		Language:                       "en",
		MaxConcurrentTransfers:         3,
		DefaultLocalDir:                home,
		DefaultPort:                    21,
		ConnectionTimeoutSec:           60,
		ShowHiddenFiles:                false,
		ConfirmOnDelete:                true,
		DateFormat:                     "%yyyy-%MM-%dd %hh:%mm",
		MaxTransferSpeedKBps:           0,
		AccentColor:                    "#5B8AF5",
		AccentGradient:                 false,
		AccentColor2:                   "#C15BF5",
		AccentGradientAngle:            135,
		MaxConnections:                 3,
		ConnectCardShadow:              false,
		Animations:                     true,
		WindowWidth:                    1400,
		WindowHeight:                   900,
		StartMaximized:                 false,
		ShowWindowSizeBadge:            true,
		CloseSiteManagerOnClickOutside: true,
		DoubleClickNavigateUp:          false,
		NotificationSoundEnabled:       false,
		NotificationSound:              "ring",
		NotificationVolume:             100,
		SearchIndexEnabled:             false,
		SearchIndexAsked:               false,
		CheckUpdates:                   true,
		CompareBy:                      "size",
		AutoLockUnit:                   "minutes",
		HoldToDeleteSeconds:            2,
		PreviewSpaceMode:               "hold",
		Background:                     background.Default(),
		BackgroundCardOpacity:          100,
		BackgroundConnected:            background.Default(),
		BackgroundPanelOpacity:         85,
	}
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "GlideFTP", "settings.json"), nil
}

func Load() (*Settings, error) {
	path, err := configPath()
	if err != nil {
		return Default(), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		d := Default()
		// No settings yet but saved sites: GlideFTP was already used here.
		if _, e := os.Stat(filepath.Join(filepath.Dir(path), "sites.json")); e == nil {
			d.OnboardingDone = true
		}
		return d, nil
	}
	s := Default()
	// A file without the key comes from an older version: not a first launch.
	s.OnboardingDone = true
	if err := json.Unmarshal(data, s); err != nil {
		d := Default()
		d.OnboardingDone = true
		return d, nil
	}
	// Pre-v1.7.8 files hold an unused Go layout ("2006-01-02 15:04"); the
	// frontend now expects %-tokens (see frontend/src/utils/dateFormat.js).
	if s.DateFormat != "system" && !strings.Contains(s.DateFormat, "%") {
		s.DateFormat = Default().DateFormat
	}
	// 22 is SFTP's port, never an FTP default (the frontend skips it too).
	if s.DefaultPort < 1 || s.DefaultPort > 65535 || s.DefaultPort == 22 {
		s.DefaultPort = Default().DefaultPort
	}
	// Trimmer section: 0.3 to 5 s (+ rounding margin), else back to "none".
	if seg := s.CustomSoundEnd - s.CustomSoundStart; s.CustomSoundEnd != 0 &&
		(s.CustomSoundStart < 0 || seg < 0.29 || seg > 5.01) {
		s.CustomSoundStart, s.CustomSoundEnd = 0, 0
	}
	if s.NotificationVolume < 0 || s.NotificationVolume > 100 {
		s.NotificationVolume = Default().NotificationVolume
	}
	if s.AutoLockValue < 0 || s.AutoLockValue > 9999 {
		s.AutoLockValue = 0
	}
	if s.AutoLockUnit != "minutes" && s.AutoLockUnit != "hours" {
		s.AutoLockUnit = "minutes"
	}
	if s.HoldToDeleteSeconds < 1 || s.HoldToDeleteSeconds > 3 {
		s.HoldToDeleteSeconds = Default().HoldToDeleteSeconds
	}
	s.HoldToDeleteSeconds = math.Round(s.HoldToDeleteSeconds*10) / 10
	if s.PreviewSpaceMode != "hold" && s.PreviewSpaceMode != "mixed" {
		s.PreviewSpaceMode = "hold"
	}
	s.Background = s.Background.Normalize()
	s.BackgroundConnected = s.BackgroundConnected.Normalize()
	// First form (one picture, "both" = also once connected): the effects
	// once connected start as a copy of the home ones.
	if s.BackgroundScope == "both" {
		s.BackgroundConnectedOn = true
		s.BackgroundConnected = s.Background
	}
	s.BackgroundScope = ""
	s.BackgroundConnected.Image = "" // effects only: the picture is the home one
	if s.BackgroundCardOpacity < 40 || s.BackgroundCardOpacity > 100 {
		s.BackgroundCardOpacity = Default().BackgroundCardOpacity
	}
	if s.BackgroundPanelOpacity < 40 || s.BackgroundPanelOpacity > 100 {
		s.BackgroundPanelOpacity = Default().BackgroundPanelOpacity
	}
	if s.AccentGradientAngle < 0 || s.AccentGradientAngle > 360 {
		s.AccentGradientAngle = Default().AccentGradientAngle
	}
	return s, nil
}

func (s *Settings) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
