package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

type UISession struct {
	ViewMode               string  `json:"viewMode"`
	SelectedRepoIDs        []int64 `json:"selectedRepoIds"`
	SelectedProfileIDs     []int64 `json:"selectedProfileIds"`
	ActiveUnifiedProfileID int64   `json:"activeUnifiedProfileId"`
}

func (a *App) GetUISession() (UISession, error) {
	session := UISession{ViewMode: "dashboard", SelectedRepoIDs: []int64{}, SelectedProfileIDs: []int64{}}
	raw, err := a.store.GetSetting(a.ctx, "ui_session")
	if err != nil || strings.TrimSpace(raw) == "" {
		return session, nil
	}
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return UISession{ViewMode: "dashboard", SelectedRepoIDs: []int64{}, SelectedProfileIDs: []int64{}}, nil
	}
	switch session.ViewMode {
	case "dashboard", "profile", "compare-profiles", "unified-profile":
	default:
		session.ViewMode = "dashboard"
	}
	if session.SelectedRepoIDs == nil {
		session.SelectedRepoIDs = []int64{}
	}
	if session.SelectedProfileIDs == nil {
		session.SelectedProfileIDs = []int64{}
	}
	return session, nil
}

func (a *App) SaveUISession(session UISession) error {
	if session.SelectedRepoIDs == nil {
		session.SelectedRepoIDs = []int64{}
	}
	if session.SelectedProfileIDs == nil {
		session.SelectedProfileIDs = []int64{}
	}
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return a.store.SetSetting(a.ctx, "ui_session", string(data))
}

func (a *App) GetSettings() (AppSettings, error) {
	theme, _ := a.store.GetSetting(a.ctx, "theme")
	if theme == "" {
		theme = "dark"
	}
	avatars, _ := a.store.GetSetting(a.ctx, "avatars_online_enabled")
	gitBin, _ := a.store.GetSetting(a.ctx, "git_binary_path")
	autoCheck, _ := a.store.GetSetting(a.ctx, "auto_check_updates")
	lang, _ := a.store.GetSetting(a.ctx, "language")
	if lang == "" {
		lang = "en"
	}
	customTheme, _ := a.store.GetSetting(a.ctx, "custom_theme")
	lastSeenVersion, _ := a.store.GetSetting(a.ctx, "last_seen_version")
	autoSyncStr, _ := a.store.GetSetting(a.ctx, "auto_sync_interval_min")
	autoSyncIntervalMin, err := strconv.Atoi(strings.TrimSpace(autoSyncStr))
	if err != nil || autoSyncIntervalMin < 0 {
		autoSyncIntervalMin = 0
	}
	detectRenamesSetting, _ := a.store.GetSetting(a.ctx, "detect_renames")
	timezoneMode, _ := a.store.GetSetting(a.ctx, "timezone_mode")
	if timezoneMode != "author" {
		timezoneMode = "utc"
	}
	return AppSettings{
		Theme:                theme,
		AvatarsOnlineEnabled: avatars != "false",
		GitBinaryPath:        gitBin,
		AutoCheckUpdates:     autoCheck != "false",
		Language:             lang,
		CustomTheme:          customTheme,
		AutoSyncIntervalMin:  autoSyncIntervalMin,
		DetectRenames:        detectRenamesSetting != "false",
		TimezoneMode:         timezoneMode,
		LastSeenVersion:      lastSeenVersion,
	}, nil
}

func (a *App) SaveSettings(s AppSettings) error {
	if err := a.store.SetSetting(a.ctx, "theme", s.Theme); err != nil {
		return err
	}
	av := "false"
	if s.AvatarsOnlineEnabled {
		av = "true"
	}
	if err := a.store.SetSetting(a.ctx, "avatars_online_enabled", av); err != nil {
		return err
	}
	if err := a.store.SetSetting(a.ctx, "git_binary_path", s.GitBinaryPath); err != nil {
		return err
	}
	ac := "false"
	if s.AutoCheckUpdates {
		ac = "true"
	}
	if err := a.store.SetSetting(a.ctx, "auto_check_updates", ac); err != nil {
		return err
	}
	lang := s.Language
	if lang == "" {
		lang = "en"
	}
	if err := a.store.SetSetting(a.ctx, "language", lang); err != nil {
		return err
	}
	if err := a.store.SetSetting(a.ctx, "custom_theme", s.CustomTheme); err != nil {
		return err
	}
	autoSyncInterval := s.AutoSyncIntervalMin
	if autoSyncInterval < 0 {
		autoSyncInterval = 0
	}
	if err := a.store.SetSetting(a.ctx, "auto_sync_interval_min", strconv.Itoa(autoSyncInterval)); err != nil {
		return err
	}
	a.restartAutoSync()
	detectRenames := "false"
	if s.DetectRenames {
		detectRenames = "true"
	}
	if err := a.store.SetSetting(a.ctx, "detect_renames", detectRenames); err != nil {
		return err
	}
	tzMode := s.TimezoneMode
	if tzMode != "author" {
		tzMode = "utc"
	}
	if err := a.store.SetSetting(a.ctx, "timezone_mode", tzMode); err != nil {
		return err
	}
	if a.repoMgr != nil {
		a.repoMgr.SetRenameDetection(s.DetectRenames)
	}
	if v := strings.TrimSpace(s.LastSeenVersion); v != "" {
		if err := a.store.SetSetting(a.ctx, "last_seen_version", v); err != nil {
			return err
		}
	}
	a.runner.SetBinary(s.GitBinaryPath)
	return nil
}
