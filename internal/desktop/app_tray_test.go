package desktop

import (
	"context"
	"testing"

	"github.com/getlantern/systray"
	"github.com/stretchr/testify/require"
)

func TestTrayOnlySettingsAndQuit(t *testing.T) {
	for _, tc := range []struct{ language, settings, quit string }{
		{"zh-CN", "设置", "退出"}, {"en", "Settings", "Quit"}, {"", "设置", "退出"},
	} {
		var titles []string
		menu := newTrayMenu(tc.language, func(title, tooltip string) *systray.MenuItem {
			titles = append(titles, title)
			return &systray.MenuItem{ClickedCh: make(chan struct{}, 1)}
		})
		require.Equal(t, []string{tc.settings, tc.quit}, titles)
		var actions []string
		menu.settings.ClickedCh <- struct{}{}
		menu.listen(context.Background(), func() error {
			actions = append(actions, "settings")
			menu.quit.ClickedCh <- struct{}{}
			return nil
		}, func() error {
			actions = append(actions, "quit")
			return nil
		})
		require.Equal(t, []string{"settings", "quit"}, actions)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		menu.settings.ClickedCh <- struct{}{}
		unexpected := func() error { t.Fatal("late tray action after shutdown"); return nil }
		menu.listen(ctx, unexpected, unexpected)
	}
}
