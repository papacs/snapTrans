package desktop

import (
	"context"

	"github.com/getlantern/systray"
)

// Menu creation and language changes are serialized by App.configMu.
// Shortcut changes do not rebuild the menu or replace its click channels.
type trayMenu struct {
	settings, quit *systray.MenuItem
}

func trayLabels(language string) (string, string) {
	if language == "en" {
		return "Settings", "Quit"
	}
	return "设置", "退出"
}

func newTrayMenu(language string, add func(string, string) *systray.MenuItem) trayMenu {
	settings, quit := trayLabels(language)
	return trayMenu{settings: add(settings, ""), quit: add(quit, "")}
}

func (m trayMenu) setLanguage(language string) {
	if m.settings == nil {
		return // the tray has not been initialized
	}
	settings, quit := trayLabels(language)
	m.settings.SetTitle(settings)
	m.quit.SetTitle(quit)
}

func (a *App) startTray() {
	a.trayOnce.Do(func() {
		go systray.Run(a.onTrayReady, func() {})
	})
}

func (a *App) onTrayReady() {
	ctx := a.lifetimeContext()
	if len(a.trayIcon) > 0 {
		systray.SetIcon(a.trayIcon)
	}
	systray.SetTitle("snapTrans")
	systray.SetTooltip("snapTrans")

	a.configMu.Lock()
	if ctx.Err() != nil {
		a.configMu.Unlock()
		return
	}
	a.mu.Lock()
	language := a.cfg.UILanguage
	a.mu.Unlock()
	a.tray = newTrayMenu(language, systray.AddMenuItem)
	a.configMu.Unlock()

	// systray runs this callback on its own goroutine.
	a.tray.listen(ctx, a.ShowSettings, a.QuitApp)
}

func (m trayMenu) listen(ctx context.Context, settings, quit func() error) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-m.settings.ClickedCh:
			if !ok || ctx.Err() != nil {
				return
			}
			_ = settings()
		case _, ok := <-m.quit.ClickedCh:
			if ok && ctx.Err() == nil {
				_ = quit()
			}
			return
		}
	}
}
