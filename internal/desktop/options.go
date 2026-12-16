package desktop

import (
	"context"
	"fmt"
	"io/fs"
	"os"

	"snaptrans/internal/config"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailswindows "github.com/wailsapp/wails/v2/pkg/options/windows"
)

// Use a process-specific class so geometry changes only target our main
// window, even when another Wails app or a pinned image has focus.
var mainWindowClass = fmt.Sprintf("snapTrans.Main.%d", os.Getpid())

// NewOptions wires the desktop controller to the shared Wails window.
func NewOptions(app *App, assets fs.FS, store *config.Store) *options.App {
	// WebView2 selects the renderer before OnStartup. Load settings once,
	// keeping binding generation and isolated tests independent of user data.
	var loadErr error
	if store != nil {
		app.configStore = store
		app.cfg, loadErr = store.Load()
		if loadErr != nil {
			app.cfg = config.Default()
		}
	}
	return &options.App{
		Title:            "snapTrans",
		Width:            1280,
		Height:           800,
		Frameless:        true,
		AlwaysOnTop:      true,
		StartHidden:      true,
		DisableResize:    true,
		BackgroundColour: &options.RGBA{R: 15, G: 23, B: 42, A: 255},
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: app.captureAssets,
		},
		OnStartup:  func(ctx context.Context) { app.startup(ctx, loadErr) },
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &wailswindows.Options{
			WindowClassName:      mainWindowClass,
			WebviewGpuIsDisabled: app.cfg.LowMemoryMode,
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
			// Settings share this window. Capture hides it before reading the desktop;
			// global content protection would black out settings screenshots.
			ContentProtection: false,
		},
	}
}
