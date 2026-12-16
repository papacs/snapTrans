package desktop

import (
	"context"
	"fmt"
	"os"

	"snaptrans/internal/autostart"
	"snaptrans/internal/config"
)

// SaveSettings keeps the OS toggle and configuration in one save operation.
// If configuration/hotkey validation fails, restore the previous OS state.
func (a *App) SaveSettings(next config.Config, autoStart bool) error {
	if err := a.prepareOCR(next); err != nil {
		return err
	}
	return a.saveSettings(next, autoStart,
		func() (string, error) { return autostart.ReadCommand(autostartValueName) },
		func(cmd string) error { return autostart.WriteCommand(autostartValueName, cmd) })
}

func (a *App) saveSettings(next config.Config, autoStart bool, readAutoStart func() (string, error), setAutoStart func(string) error) error {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	a.configMu.Lock()
	defer a.configMu.Unlock()
	a.mu.Lock()
	closed := a.shuttingDown
	a.mu.Unlock()
	if closed {
		return context.Canceled
	}
	previous, err := readAutoStart()
	if err != nil {
		return fmt.Errorf("read autostart: %w", err)
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve startup path: %w", err)
	}
	desired := autostart.DesiredCommand(previous, executable, autoStart)
	return saveSettingsChanges(previous, desired, setAutoStart, func() error { return a.saveConfig(next) })
}

func saveSettingsChanges(previous, next string, setAutoStart func(string) error, save func() error) error {
	changed := previous != next
	if changed {
		if err := setAutoStart(next); err != nil {
			return fmt.Errorf("update autostart: %w", err)
		}
	}
	if err := save(); err != nil {
		if changed {
			if rollbackErr := setAutoStart(previous); rollbackErr != nil {
				return fmt.Errorf("save settings: %w; restore autostart failed: %v", err, rollbackErr)
			}
		}
		return err
	}
	return nil
}
