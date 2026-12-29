package desktop

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"snaptrans/internal/config"
	"snaptrans/internal/localmt"
	"snaptrans/internal/logfile"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailswindows "github.com/wailsapp/wails/v2/pkg/options/windows"
)

// Use a process-specific class so geometry changes only target our main
// window, even when another Wails app or a pinned image has focus.
var mainWindowClass = fmt.Sprintf("snapTrans.Main.%d", os.Getpid())

// Run starts the configured local worker alongside WebView initialization.
// Binding generation has no store and must not start any child processes.
func Run(app *App, assets fs.FS, store *config.Store) error {
	return app.run(NewOptions(app, assets, store), wails.Run)
}

func (a *App) initLog() {
	a.log = logfile.NewLogger(filepath.Join(filepath.Dir(a.configStore.Path), "logs", "snaptrans.log"), 0)
	slog.SetDefault(slog.New(slog.NewTextHandler(a.log, nil)))
}

func (app *App) run(opts *options.App, runWindow func(*options.App) error) error {
	app.windowStarted = time.Now()
	if app.configStore != nil {
		app.initLog()
		if worker := localmt.Installed(app.lifetimeContext()); worker != nil {
			app.preview = worker
		}
		app.syncOCRWorker(app.cfg)
	}
	err := runWindow(opts)
	if err != nil {
		// Wails may fail before OnShutdown is installed.
		app.stopBackgroundWork()
		app.closeOCRWorker()
	}
	return err
}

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
