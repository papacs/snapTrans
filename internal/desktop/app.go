package desktop

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"snaptrans/internal/capture"
	"snaptrans/internal/config"
	"snaptrans/internal/history"
	"snaptrans/internal/hotkeys"
	"snaptrans/internal/logfile"
	"snaptrans/internal/ocr"
	"snaptrans/internal/selection"
	"snaptrans/internal/textregion"
	"snaptrans/internal/translator"

	"snaptrans/internal/autostart"

	"github.com/getlantern/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type workflowError struct {
	Generation int    `json:"generation"`
	Stage      string `json:"stage"`
	Message    string `json:"message"`
}

type ocrResultPayload struct {
	Generation int         `json:"generation"`
	Text       string      `json:"text"`
	Blocks     []ocr.Block `json:"blocks"`
}

type TextExtractionResult struct {
	Text   string      `json:"text"`
	Blocks []ocr.Block `json:"blocks"`
}

type translationTokenPayload struct {
	Generation int    `json:"generation"`
	Token      string `json:"token"`
}

type translationDirectionPayload struct {
	Generation int    `json:"generation"`
	Direction  string `json:"direction"`
}

type sentinelPayload struct {
	Generation int `json:"generation"`
}

type App struct {
	ctx           context.Context
	windowStarted time.Time // immutable once Wails starts
	lifetimeCtx   context.Context
	lifetimeStop  context.CancelFunc
	trayIcon      []byte

	configStore  *config.Store
	historyStore *history.Store
	log          *logfile.Logger

	trayMu         sync.Mutex
	captureItem    *systray.MenuItem
	screenshotItem *systray.MenuItem
	replyItem      *systray.MenuItem

	mu                  sync.Mutex
	scrollMu            sync.Mutex
	cfg                 config.Config
	shortcut            *hotkeys.Registration
	screenshotShortcut  *hotkeys.Registration
	replyShortcut       *hotkeys.Registration
	extensionProcessing context.CancelFunc
	extensionRequestID  string
	extensionRevision   uint64
	processing          context.CancelFunc
	extractionCtx       context.Context
	extractionCancel    context.CancelFunc
	ocrWorker           *ocr.Worker
	ocrWorkerConfig     ocrWorkerSettings
	ocrCache            ocrResultCache
	settingsMu          sync.Mutex
	configMu            sync.Mutex
	codexLoginMu        sync.Mutex
	codexLoginCancel    context.CancelFunc
	translationWarmMu   sync.Mutex
	translationWarm     translationWarmState
	translationWarmCtx  context.Context
	translationWarmStop context.CancelFunc
	shuttingDown        bool
	trayOnce            sync.Once

	captureDisplay   captureDisplay
	captureInFlight  bool
	captureEpoch     uint64
	editorCaptureID  uint64
	captureCtx       context.Context
	captureCancel    context.CancelFunc
	captureMode      string
	replyWarmStop    context.CancelFunc
	selectedText     *capture.SelectedText
	windowVisible    bool
	frontendReady    bool
	pendingCapture   *capture.Result
	settingsPending  bool
	capturePrepared  bool
	preparedDisplay  captureDisplay
	captureStartedAt time.Time
	captureEmittedAt time.Time
	captureAssets    *captureAssets
	frame            image.Image
	scrollCapture    *capture.ManualScrollCapture
	scrollOverlay    uintptr
	scrollShortcuts  []*hotkeys.Registration
	finishingScroll  *capture.ManualScrollCapture
	finishingEpoch   uint64
}

func NewApp(trayIcon []byte) *App {
	ctx, cancel := context.WithCancel(context.Background())
	return &App{captureAssets: newCaptureAssets(), trayIcon: trayIcon, lifetimeCtx: ctx, lifetimeStop: cancel}
}

func (a *App) startup(ctx context.Context, loadErr error) {
	a.ctx = ctx
	selection.DefaultReader()

	store := a.configStore
	if store == nil {
		return
	}
	a.historyStore = history.NewStore(filepath.Join(filepath.Dir(store.Path), "history.json"), 50)
	if loadErr != nil {
		a.emitError("config", loadErr, 0)
	}
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	a.log.Infof("snapTrans started version=%s low_memory_mode=%t window_startup_ms=%d", buildVersion(), cfg.LowMemoryMode, a.windowElapsedMS())

	if err := a.registerShortcut(cfg.ShortcutKey); err != nil {
		a.emitError("config", err, 0)
	}
	if err := a.registerScreenshotShortcut(cfg.ScreenshotShortcutKey); err != nil {
		a.emitError("config", err, 0)
	}
	if err := a.registerReplyShortcut(cfg.ReplyShortcutKey); err != nil {
		a.emitError("config", err, 0)
	}

	a.prewarmTranslationConnection()
	a.startTray()
}

func (a *App) shutdown(_ context.Context) {
	a.stopBackgroundWork()
	a.closeOCRWorker()
	a.CancelCodexLogin()
	a.cancelTextAction()
	closeAllPins()
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.shortcut != nil {
		_ = a.shortcut.Unregister()
		a.shortcut = nil
	}
	if a.screenshotShortcut != nil {
		_ = a.screenshotShortcut.Unregister()
		a.screenshotShortcut = nil
	}
	if a.replyShortcut != nil {
		_ = a.replyShortcut.Unregister()
		a.replyShortcut = nil
	}
	if a.processing != nil {
		a.processing()
		a.processing = nil
	}
	if a.scrollCapture != nil {
		a.scrollCapture.Cancel()
		a.scrollCapture = nil
		restoreManualScrollOverlay(a.scrollOverlay)
		a.scrollOverlay = 0
	}
	unregisterScrollShortcuts(a.scrollShortcuts)
	a.scrollShortcuts = nil
	if a.log != nil {
		a.log.Infof("snapTrans stopped")
	}
	systray.Quit()
}

func (a *App) LoadConfig() (config.Config, error) {
	a.configMu.Lock()
	defer a.configMu.Unlock()
	a.mu.Lock()
	closed := a.shuttingDown
	a.mu.Unlock()
	if closed {
		return config.Config{}, context.Canceled
	}
	if a.configStore == nil {
		return config.Default(), nil
	}

	cfg, err := a.configStore.Load()
	if err != nil {
		return config.Default(), err
	}

	a.mu.Lock()
	current := a.cfg
	a.mu.Unlock()
	if cfg != current {
		if err := a.applyConfig(cfg, false); err != nil {
			return current, err
		}
	}
	return cfg, nil
}

func (a *App) windowElapsedMS() int64 {
	if a.windowStarted.IsZero() {
		return 0
	}
	return time.Since(a.windowStarted).Milliseconds()
}

// FrontendReady completes the startup handshake after Vue has registered all
// backend event listeners. Any early settings request is delivered while the
// native window is still hidden.
func (a *App) FrontendReady() error {
	openSettings := a.markFrontendReady()
	if a.log != nil {
		a.log.Infof("frontend ready pending_settings=%t frontend_ready_ms=%d", openSettings, a.windowElapsedMS())
	}
	if openSettings {
		a.emitSettingsOpen()
	}
	return nil
}

func (a *App) markFrontendReady() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.frontendReady = true
	if pending := a.pendingCapture; pending != nil {
		a.pendingCapture = nil
		if !a.shuttingDown && a.captureEpoch == pending.CaptureID {
			a.emitCaptureLocked(*pending)
		}
	}
	openSettings := a.settingsPending
	a.settingsPending = false
	return openSettings
}

func (a *App) requestSettingsOpen() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.frontendReady {
		a.settingsPending = true
		return false
	}
	return true
}

func (a *App) emitSettingsOpen() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings-open", map[string]string{})
	}
}

func (a *App) SaveConfig(next config.Config) error {
	if err := a.prepareOCR(next); err != nil {
		return err
	}
	a.configMu.Lock()
	defer a.configMu.Unlock()
	return a.saveConfig(next)
}

// The caller holds configMu across the complete settings transaction.
func (a *App) saveConfig(next config.Config) error {
	return a.applyConfig(next, true)
}

func (a *App) applyConfig(next config.Config, persist bool) error {
	next = next.WithDefaults()
	if next.Provider != "openai-compatible" && next.Provider != "codex" {
		return fmt.Errorf("unsupported model provider: %s", next.Provider)
	}
	if a.configStore == nil {
		return errors.New("config store is not ready")
	}
	if err := validateShortcuts(next); err != nil {
		return err
	}

	a.mu.Lock()
	current := a.cfg
	a.mu.Unlock()

	if err := a.applyConfigAndShortcuts(current, next, persist); err != nil {
		return err
	}

	a.updateTrayShortcuts(next.ShortcutKey, next.ScreenshotShortcutKey)
	a.syncOCRWorker(next)
	a.prewarmTranslationConnection()
	return nil
}

func (a *App) updateTrayShortcuts(shortcut string, screenshotShortcut string) {
	a.trayMu.Lock()
	item := a.captureItem
	screenshotItem := a.screenshotItem
	replyItem := a.replyItem
	a.trayMu.Unlock()
	if item != nil {
		item.SetTitle("Capture / 框选翻译")
	}
	if screenshotItem != nil {
		screenshotItem.SetTitle("Screenshot  " + screenshotShortcut)
	}
	if replyItem != nil {
		a.mu.Lock()
		shortcut := a.cfg.ReplyShortcutKey
		a.mu.Unlock()
		replyItem.SetTitle("Reply / 截图回复  " + shortcut)
	}
}

func (a *App) TriggerCapture() error {
	return a.triggerCaptureMode("translate")
}

func (a *App) TriggerScreenshot() error {
	return a.triggerCaptureMode("screenshot")
}

type ScrollCaptureRequest struct {
	CaptureID uint64 `json:"captureId"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

type ScrollCaptureStepResult struct {
	PreviewImage string `json:"previewImage"`
	Frames       int    `json:"frames"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Appended     bool   `json:"appended"`
	LimitReached bool   `json:"limitReached"`
}

// BeginScrollingScreenshot captures the initial frame while the overlay is
// hidden, then cuts an input hole over the selection. The real window receives
// user input while the remaining overlay shows the stitched preview.
func (a *App) BeginScrollingScreenshot(request ScrollCaptureRequest) (capture.ManualScrollStatus, error) {
	if a.ctx == nil {
		return capture.ManualScrollStatus{}, errors.New("scrolling capture requires the desktop app")
	}
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	overlay, err := manualScrollOverlayWindow()
	if err != nil {
		return capture.ManualScrollStatus{}, err
	}

	if request.Width < 32 || request.Height < 32 || request.Width > 16384 || request.Height > 16384 ||
		request.X < -1_000_000 || request.X > 1_000_000 || request.Y < -1_000_000 || request.Y > 1_000_000 {
		return capture.ManualScrollStatus{}, errors.New("invalid scrolling capture region")
	}

	a.mu.Lock()
	if a.shuttingDown || a.captureInFlight || a.scrollCapture != nil {
		a.mu.Unlock()
		return capture.ManualScrollStatus{}, errors.New("another capture is already running")
	}
	if !a.scrollRegionCurrentLocked(request) {
		a.mu.Unlock()
		return capture.ManualScrollStatus{}, errors.New("screenshot selection expired or outside its display")
	}
	a.captureInFlight = true
	a.captureEpoch++
	epoch := a.captureEpoch
	a.cancelProcessingLocked()
	a.startCaptureContextLocked()
	a.selectedText = nil
	a.frame = nil
	wasVisible := a.windowVisible
	a.windowVisible = false
	a.mu.Unlock()

	if !a.hideCaptureWindow(epoch, wasVisible) {
		a.finishCapture(epoch)
		return capture.ManualScrollStatus{}, context.Canceled
	}

	rect := image.Rect(request.X, request.Y, request.X+request.Width, request.Y+request.Height)
	target, err := findManualScrollTarget(rect)
	if err != nil {
		a.finishCapture(epoch)
		return capture.ManualScrollStatus{}, err
	}
	session, err := capture.StartManualScrollCaptureWithSource(
		a.captureContext(epoch),
		rect,
		capture.ManualScrollOptions{},
		func(frameRect image.Rectangle) (image.Image, error) {
			return captureManualScrollRegion(target.window, frameRect)
		},
	)
	if err != nil {
		a.finishCapture(epoch)
		return capture.ManualScrollStatus{}, err
	}

	shortcuts, err := a.registerScrollShortcuts(epoch)
	if err != nil {
		session.Cancel()
		a.finishCapture(epoch)
		return capture.ManualScrollStatus{}, err
	}
	if err := applyManualScrollHole(overlay, rect); err != nil {
		unregisterScrollShortcuts(shortcuts)
		session.Cancel()
		a.finishCapture(epoch)
		return capture.ManualScrollStatus{}, err
	}

	a.mu.Lock()
	if a.shuttingDown || a.captureEpoch != epoch {
		a.mu.Unlock()
		unregisterScrollShortcuts(shortcuts)
		session.Cancel()
		restoreManualScrollOverlay(overlay)
		a.finishCapture(epoch)
		return capture.ManualScrollStatus{}, context.Canceled
	}
	a.scrollCapture = session
	a.scrollOverlay = overlay
	a.scrollShortcuts = shortcuts
	a.windowVisible = true
	a.mu.Unlock()
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	if !showWindowSynchronously(a.ctx, a.lifetimeContext()) {
		a.cancelScrollingScreenshot()
		return capture.ManualScrollStatus{}, context.Canceled
	}
	focusManualScrollTarget(target)
	status := session.Status()
	status.CaptureID = epoch
	return status, nil
}

// StepScrollingScreenshot observes the real window exposed through the overlay
// hole. User wheel and scrollbar input goes directly to that window.
func (a *App) StepScrollingScreenshot() (ScrollCaptureStepResult, error) {
	a.mu.Lock()
	session := a.scrollCapture
	epoch := a.captureEpoch
	a.mu.Unlock()
	if session == nil {
		return ScrollCaptureStepResult{}, errors.New("no scrolling capture is active")
	}

	snapshot, err := session.CaptureNext()
	if err != nil {
		return ScrollCaptureStepResult{}, err
	}
	result := ScrollCaptureStepResult{
		Frames:       snapshot.Frames,
		Width:        snapshot.Width,
		Height:       snapshot.Height,
		Appended:     snapshot.Appended,
		LimitReached: snapshot.LimitReached,
	}
	result.PreviewImage, err = a.storeScrollAsset(session, epoch, false, snapshot.PreviewImageBytes)
	if err != nil {
		return ScrollCaptureStepResult{}, err
	}
	return result, nil
}

func (a *App) FinishScrollingScreenshot() (capture.Result, error) {
	a.scrollMu.Lock()
	session, overlay, epoch := a.takeScrollCapture(true)
	if session == nil {
		a.scrollMu.Unlock()
		return capture.Result{}, errors.New("no scrolling capture is active")
	}
	defer a.finishScrollExport(session)
	_, err := session.CaptureNext()
	a.finishScrollingCaptureWindow(overlay, epoch)
	a.scrollMu.Unlock()
	if err != nil {
		return capture.Result{}, err
	}

	// Encoding can continue after the native window is restored. Settings and
	// the next capture only need to wait for that restoration, not a large PNG.
	result, err := session.Finish()
	if err != nil {
		return capture.Result{}, err
	}
	result.Image, err = a.storeScrollAsset(session, epoch, true, result.ImageBytes)
	if err != nil {
		return capture.Result{}, err
	}
	result.ImageBytes = nil
	if a.log != nil {
		a.log.Infof(
			"manual scrolling capture completed frames=%d image=%dx%d png_bytes=%d",
			result.ScrollFrames,
			result.Width,
			result.Height,
			result.EncodedBytes,
		)
	}
	return result, nil
}

func (a *App) CancelScrollingScreenshot() error {
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	a.cancelScrollingScreenshot()
	return nil
}

// The caller holds scrollMu through native restoration and visibility changes.
func (a *App) cancelScrollingScreenshot() {
	session, overlay, epoch := a.takeScrollCapture(false)
	a.mu.Lock()
	if a.finishingScroll != nil && a.finishingEpoch == a.captureEpoch {
		a.finishingScroll.Cancel()
		a.finishingScroll = nil
	}
	a.mu.Unlock()
	if session == nil {
		return
	}
	session.Cancel()
	a.finishScrollingCaptureWindow(overlay, epoch)
}

func (a *App) takeScrollCapture(finishing bool) (*capture.ManualScrollCapture, uintptr, uint64) {
	a.mu.Lock()
	session := a.scrollCapture
	overlay := a.scrollOverlay
	shortcuts := a.scrollShortcuts
	a.scrollCapture = nil
	a.scrollOverlay = 0
	a.scrollShortcuts = nil
	if finishing && session != nil {
		a.finishingScroll, a.finishingEpoch = session, a.captureEpoch
	}
	epoch := a.captureEpoch
	a.mu.Unlock()
	unregisterScrollShortcuts(shortcuts)
	return session, overlay, epoch
}

func (a *App) finishScrollExport(session *capture.ManualScrollCapture) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.finishingScroll == session {
		a.finishingScroll = nil
	}
}

func (a *App) storeScrollAsset(session *capture.ManualScrollCapture, epoch uint64, final bool, data []byte) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	current := a.scrollCapture
	if final {
		current = a.finishingScroll
	}
	if a.shuttingDown || a.captureEpoch != epoch || current != session || session == nil {
		return "", context.Canceled
	}
	if len(data) == 0 {
		return "", nil
	}
	return a.captureAssets.Store(data), nil
}

func (a *App) finishScrollingCaptureWindow(overlay uintptr, epoch uint64) {
	restoreManualScrollOverlay(overlay)
	a.finishCapture(epoch)
	a.hideCaptureWindow(epoch, false)
}

func (a *App) triggerCaptureMode(mode string) error {
	a.cancelTextAction()
	wasVisible, epoch, started := a.beginCapture()
	if !started {
		return nil
	}
	if mode == "translate" || mode == "reply" {
		a.prewarmCaptureConnection(mode)
	}

	go func() {
		defer a.finishCapture(epoch)
		a.captureAndEmit(wasVisible, mode, epoch, "")
	}()
	return nil
}

func (a *App) beginCapture() (wasVisible bool, epoch uint64, started bool) {
	// A previous scroll cleanup may already have taken its session but still
	// be restoring or hiding the shared window. Finish it before reusing it.
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.shuttingDown || a.captureInFlight || a.scrollCapture != nil {
		return false, a.captureEpoch, false
	}
	a.captureEpoch++
	a.cancelProcessingLocked()
	a.startCaptureContextLocked()
	a.selectedText = nil
	a.frame = nil
	a.editorCaptureID = 0
	a.captureInFlight = true
	// A new capture invalidates every prior image URL. Do not keep up to eight
	// full-screen encoder buffers alive after their UI has been superseded.
	if a.captureAssets != nil {
		a.captureAssets.Clear()
	}
	wasVisible = a.windowVisible
	a.windowVisible = false
	a.captureStartedAt = time.Now()
	a.captureEmittedAt = time.Time{}
	return wasVisible, a.captureEpoch, true
}

func (a *App) finishCapture(epoch uint64) {
	a.mu.Lock()
	if a.captureEpoch == epoch {
		a.captureInFlight = false
	}
	a.mu.Unlock()
}

func (a *App) hideCaptureWindow(epoch uint64, wait bool) bool {
	a.mu.Lock()
	if a.shuttingDown || a.captureEpoch != epoch {
		a.mu.Unlock()
		return false
	}
	a.windowVisible = false
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
	a.mu.Unlock()
	if wait && a.ctx != nil {
		waitForWindowHidden()
	}
	return a.captureRequestCurrent(epoch)
}

func (a *App) ShowCaptureWindow() error {
	a.showCaptureWindow(0)
	return nil
}

// An image may finish decoding after Escape or another capture. Its old
// callback must not raise the shared window over the new desktop operation.
func (a *App) ShowCaptureWindowForCapture(captureID uint64) bool {
	if captureID == 0 {
		return false
	}
	return a.showCaptureWindow(captureID)
}

func (a *App) captureWindowCurrentLocked(captureID uint64) bool {
	if a.shuttingDown {
		return false
	}
	if a.captureEpoch == captureID && a.frame != nil {
		return true
	}
	// Scroll sessions advance the epoch and release the frame. The original
	// editor can still be restored after a failed scroll, until superseded.
	return captureID != 0 && a.editorCaptureID == captureID && !a.captureInFlight && a.scrollCapture == nil
}

func (a *App) showCaptureWindow(captureID uint64) bool {
	// Serialize native preparation with capture/hide/scroll restoration. A
	// rejected stale callback must not resize the new settings or capture UI.
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	if a.ctx == nil {
		return false
	}

	a.mu.Lock()
	if captureID != 0 && !a.captureWindowCurrentLocked(captureID) {
		a.mu.Unlock()
		return false
	}
	display := a.captureDisplay
	startedAt := a.captureStartedAt
	emittedAt := a.captureEmittedAt
	a.mu.Unlock()
	nativeStartedAt := time.Now()

	// Restore before fullscreen saves the native window placement; otherwise
	// returning to settings could restore the minimized placement.
	restoreStartedAt := time.Now()
	if runtime.WindowIsMinimised(a.ctx) {
		runtime.WindowUnminimise(a.ctx)
	}
	restoreDuration := time.Since(restoreStartedAt)
	prepareStartedAt := time.Now()
	prepareNeeded := a.shouldPrepareCaptureWindow(display)
	var unfullscreenDuration, moveDuration, fullscreenDuration time.Duration
	if prepareNeeded {
		stageStartedAt := time.Now()
		runtime.WindowUnfullscreen(a.ctx)
		unfullscreenDuration = time.Since(stageStartedAt)
		stageStartedAt = time.Now()
		moveWindowToDisplay(a.ctx, display)
		moveDuration = time.Since(stageStartedAt)
		stageStartedAt = time.Now()
		runtime.WindowFullscreen(a.ctx)
		fullscreenDuration = time.Since(stageStartedAt)
	}
	prepareDuration := time.Since(prepareStartedAt)
	a.mu.Lock()
	if captureID != 0 && !a.captureWindowCurrentLocked(captureID) {
		a.mu.Unlock()
		return false
	}
	topmostStartedAt := time.Now()
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	topmostDuration := time.Since(topmostStartedAt)
	a.windowVisible = true
	lifetime := a.lifetimeContextLocked()
	a.mu.Unlock()
	showStartedAt := time.Now()
	if !showWindowSynchronously(a.ctx, lifetime) {
		return false
	}
	showDuration := time.Since(showStartedAt)
	if a.log != nil && !startedAt.IsZero() && !emittedAt.IsZero() {
		a.log.Infof(
			"capture ui ready total_ms=%d bridge_decode_ms=%d frontend_ready_ms=%d native_window_ms=%d "+
				"native_restore_ms=%d native_prepare_needed=%t native_prepare_ms=%d native_unfullscreen_ms=%d "+
				"native_move_ms=%d native_fullscreen_ms=%d native_topmost_ms=%d native_show_barrier_ms=%d",
			time.Since(startedAt).Milliseconds(),
			time.Since(emittedAt).Milliseconds(),
			nativeStartedAt.Sub(emittedAt).Milliseconds(),
			time.Since(nativeStartedAt).Milliseconds(),
			restoreDuration.Milliseconds(),
			prepareNeeded,
			prepareDuration.Milliseconds(),
			unfullscreenDuration.Milliseconds(),
			moveDuration.Milliseconds(),
			fullscreenDuration.Milliseconds(),
			topmostDuration.Milliseconds(),
			showDuration.Milliseconds(),
		)
	}
	return true
}

// Changing resolution or scaling can leave the monitor origin unchanged.
// Re-enter fullscreen whenever the frozen frame's display geometry changes.
type captureDisplay struct {
	x, y, width, height int
	scale               float64
}

func (a *App) shouldPrepareCaptureWindow(display captureDisplay) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.capturePrepared && a.preparedDisplay == display {
		return false
	}
	a.capturePrepared = true
	a.preparedDisplay = display
	return true
}

func (a *App) invalidateCaptureWindowPreparation() {
	a.mu.Lock()
	a.capturePrepared = false
	a.mu.Unlock()
}

func (a *App) ProcessImage(base64Crop string, direction string, generation int) error {
	a.mu.Lock()
	cfg := a.cfg.WithDefaults()
	epoch := a.captureEpoch
	a.mu.Unlock()

	a.startProcessing(cfg, base64Crop, translator.NormalizeDirection(direction), generation, epoch)
	return nil
}

// TranslateRegionRequest is a selection in captured-frame pixel coordinates.
type TranslateRegionRequest struct {
	CaptureID   uint64 `json:"captureId"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	InputMode   string `json:"inputMode,omitempty"`
	OCRLanguage string `json:"ocrLanguage,omitempty"`
	Refresh     bool   `json:"refresh,omitempty"`
}

// TranslateRegion runs the OCR and translation workflow directly on the last
// captured frame, avoiding the frontend crop and its base64 round trip over
// the Wails JSON bridge. The frontend still performs the same DPI-aware
// coordinate mapping, so the cropped input matches the previous pipeline.
func (a *App) TranslateRegion(region TranslateRegionRequest, direction string, generation int) error {
	if err := region.validateInput(); err != nil {
		return err
	}
	// The frontend treats selections smaller than 8 px as unusable; keep the
	// same minimum here so tiny-but-valid selections keep working.
	if !validRegion(region) {
		return errors.New("invalid translation region")
	}

	a.mu.Lock()
	frame := a.frame
	cfg := a.cfg.WithDefaults()
	epoch := a.captureEpoch
	a.mu.Unlock()
	if frame == nil {
		return errors.New("no captured frame is available; start a new capture")
	}
	if region.CaptureID != epoch {
		return errors.New("selection expired; capture again")
	}
	cfg = region.inputConfig(cfg)
	if region.bounds(frame).Empty() {
		return errors.New("selection is outside the captured frame")
	}
	a.startRegion(cfg, frame, region, translator.NormalizeDirection(direction), generation)
	return nil
}

// A request may arrive after Escape or a newer capture. Check its source epoch
// under the same lock that replaces the active workflow's cancellation handle.
func (a *App) newProcessingContext(epoch uint64) (context.Context, context.CancelFunc) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.shuttingDown || a.captureEpoch != epoch {
		return nil, nil
	}
	if a.processing != nil {
		a.processing()
	}
	ctx, cancel := context.WithCancel(a.lifetimeContextLocked())
	a.processing = cancel
	return ctx, cancel
}

// startProcessing cancels any in-flight workflow and starts a new one with a
// bounded translation timeout so a stalled API call cannot hang the overlay.
func (a *App) startProcessing(cfg config.Config, base64Crop string, direction translator.Direction, generation int, epoch uint64) {
	ctx, cancel := a.newProcessingContext(epoch)
	if ctx == nil {
		return
	}
	go func() {
		defer cancel()
		a.processImage(ctx, cfg, base64Crop, direction, generation)
	}()
}

// ExtractText runs the existing local OCR pipeline without starting a translation.
func (a *App) ExtractText(base64Image string) (TextExtractionResult, error) {
	if strings.TrimSpace(base64Image) == "" {
		return TextExtractionResult{}, errors.New("image data is required")
	}

	a.mu.Lock()
	cfg := a.cfg.WithDefaults()
	epoch := a.captureEpoch
	a.mu.Unlock()

	ctx, cancel := a.newExtractionContext(epoch)
	if ctx == nil {
		return TextExtractionResult{}, context.Canceled
	}
	defer cancel()
	startedAt := time.Now()
	result, err := a.runOCR(ctx, cfg, base64Image)
	if err != nil {
		if a.log != nil {
			a.log.Errorf("mode=extract-text stage=ocr error_class=%s", ocrErrorClass(err))
		}
		return TextExtractionResult{}, err
	}

	result.Text = strings.TrimSpace(result.Text)
	if result.Text == "" {
		return TextExtractionResult{}, errors.New("OCR returned no text")
	}
	if a.log != nil {
		a.log.Infof("mode=extract-text ocr_ms=%d text_chars=%d blocks=%d", time.Since(startedAt).Milliseconds(), len(result.Text), len(result.Blocks))
	}

	return TextExtractionResult{
		Text:   result.Text,
		Blocks: result.Blocks,
	}, nil
}

func (a *App) HideWindow() error {
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	a.cancelTextAction()
	a.invalidateCaptureRequest()
	a.cancelScrollingScreenshot()
	a.cancelProcessing()
	a.mu.Lock()
	a.windowVisible = false
	a.frame = nil
	a.mu.Unlock()
	if a.captureAssets != nil {
		a.captureAssets.Clear()
	}
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
	return nil
}

func (a *App) QuitApp() error {
	a.stopBackgroundWork()
	systray.Quit()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
	return nil
}

func (a *App) ShowSettings() error {
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	a.cancelTextAction()
	a.invalidateCaptureRequest()
	a.cancelProcessing()
	// Dispose the scrolling input hole before Vue unmounts the editor. Its
	// later cancellation must not hide the newly opened settings window.
	a.cancelScrollingScreenshot()
	a.mu.Lock()
	a.windowVisible = false
	a.mu.Unlock()
	if a.ctx == nil {
		return nil
	}

	// Resize while hidden so the previous screenshot cannot flash inside the
	// compact settings window before Vue has committed the settings shell.
	if runtime.WindowIsMinimised(a.ctx) {
		runtime.WindowUnminimise(a.ctx)
	}
	runtime.WindowHide(a.ctx)
	runtime.WindowUnfullscreen(a.ctx)
	a.invalidateCaptureWindowPreparation()
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
	if !placeSettingsWindow() {
		runtime.WindowSetSize(a.ctx, 680, 780)
		runtime.WindowCenter(a.ctx)
	}
	if !a.requestSettingsOpen() {
		if a.log != nil {
			a.log.Infof("settings request deferred until frontend is ready")
		}
		return nil
	}
	a.emitSettingsOpen()
	return nil
}

func (a *App) settingsWindowCurrentLocked() bool {
	return !a.shuttingDown && !a.captureInFlight && a.frame == nil && a.scrollCapture == nil
}

// ShowSettingsWindow is called by Vue only after the settings shell has been
// committed to the DOM, so an unrendered transparent WebView is never exposed.
func (a *App) ShowSettingsWindow() error {
	a.scrollMu.Lock()
	defer a.scrollMu.Unlock()
	a.mu.Lock()
	current := a.settingsWindowCurrentLocked()
	a.mu.Unlock()
	if !current {
		return nil
	}
	if a.ctx == nil {
		return nil
	}

	if !showWindowSynchronously(a.ctx, a.lifetimeContext()) {
		return context.Canceled
	}
	a.mu.Lock()
	a.windowVisible = true
	a.mu.Unlock()
	if a.log != nil {
		a.log.Infof("settings window shown after frontend render")
	}
	return nil
}

func (a *App) captureAndEmit(wasVisible bool, mode string, epoch uint64, notice string) {
	if a.ctx == nil || !a.captureRequestCurrent(epoch) {
		return
	}

	startedAt := time.Now()
	a.warmCaptureOCR(mode, epoch)
	if !a.hideCaptureWindow(epoch, wasVisible) {
		return
	}

	result, err := capture.ActiveDisplay(a.captureContext(epoch))
	if err != nil {
		if !a.captureRequestCurrent(epoch) {
			return
		}
		a.emitError("capture", err, 0)
		if _, dialogErr := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
			Type:    runtime.ErrorDialog,
			Title:   "snapTrans capture failed",
			Message: err.Error(),
			Buttons: []string{"OK"},
		}); dialogErr != nil && a.log != nil {
			a.log.Errorf("capture error dialog failed error_class=%s", logfile.ErrorClass(dialogErr))
		}
		return
	}

	a.publishCapture(result, mode, epoch, notice, startedAt)
}

func (a *App) publishCapture(result capture.Result, mode string, epoch uint64, notice string, startedAt time.Time) {
	a.mu.Lock()
	if a.shuttingDown || a.captureEpoch != epoch {
		a.mu.Unlock()
		return
	}
	a.selectedText = result.SelectedText
	a.captureMode = mode
	if mode == "screenshot" {
		a.editorCaptureID = epoch
	}
	result.Notice = notice
	scale := 1.0
	if len(result.Displays) > 0 && result.Displays[0].Scale > 0 {
		scale = result.Displays[0].Scale
	}
	a.captureDisplay = captureDisplay{result.OriginX, result.OriginY, result.Width, result.Height, scale}
	defer a.mu.Unlock()
	result.Image = a.captureAssets.Store(result.ImageBytes)
	a.frame = result.Frame
	result.Frame = nil
	result.ImageBytes = nil
	result.Mode = mode
	result.CaptureID = epoch
	if a.log != nil {
		a.log.Infof(
			"capture completed total_ms=%d capture_ms=%d encode_ms=%d image=%dx%d origin=(%d,%d) scale=%.2f png_mode=%s png_bytes=%d payload_bytes=%d",
			time.Since(startedAt).Milliseconds(),
			result.CaptureDuration.Milliseconds(),
			result.EncodeDuration.Milliseconds(),
			result.Width,
			result.Height,
			result.OriginX,
			result.OriginY,
			scale,
			result.CompressionMode,
			result.EncodedBytes,
			len(result.Image),
		)
	}

	// Keep the frozen frame from the actual shortcut. OnStartup can register
	// hotkeys before Vue subscribes. Only queue the small event payload here.
	if !a.frontendReady {
		a.pendingCapture = &result
		return
	}
	a.emitCaptureLocked(result)
}

func (a *App) emitCaptureLocked(result capture.Result) {
	a.captureEmittedAt = time.Now()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "capture-start", result)
	}
}

func (a *App) startTray() {
	a.trayOnce.Do(func() {
		go systray.Run(a.onTrayReady, func() {})
	})
}

func (a *App) onTrayReady() {
	if len(a.trayIcon) > 0 {
		systray.SetIcon(a.trayIcon)
	}
	systray.SetTitle("snapTrans")
	systray.SetTooltip("snapTrans · Select text or capture to translate")

	captureItem := systray.AddMenuItem("Capture  Alt+Q", "Start screenshot translation")
	screenshotItem := systray.AddMenuItem("Screenshot  Alt+W", "Capture and annotate an image")
	replyItem := systray.AddMenuItem("Reply / 截图回复  Alt+R", "Capture context and draft a reply")
	settingsItem := systray.AddMenuItem("Settings", "Open settings")
	restorePinsItem := systray.AddMenuItem("Unlock pins / 恢复贴钉交互", "Disable click-through on all pinned images")
	closePinsItem := systray.AddMenuItem("Close pins / 关闭所有贴钉", "Close pinned images")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Quit", "Exit snapTrans")

	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	captureItem.SetTitle("Capture / 框选翻译")
	screenshotItem.SetTitle("Screenshot  " + cfg.ScreenshotShortcutKey)
	replyItem.SetTitle("Reply / 截图回复  " + cfg.ReplyShortcutKey)
	a.trayMu.Lock()
	a.captureItem = captureItem
	a.screenshotItem = screenshotItem
	a.replyItem = replyItem
	a.trayMu.Unlock()

	go func() {
		for {
			select {
			case <-captureItem.ClickedCh:
				_ = a.TriggerCapture()
			case <-screenshotItem.ClickedCh:
				_ = a.TriggerScreenshot()
			case <-replyItem.ClickedCh:
				_ = a.TriggerReply()
			case <-restorePinsItem.ClickedCh:
				restoreAllPins()
			case <-closePinsItem.ClickedCh:
				closeAllPins()
			case <-settingsItem.ClickedCh:
				_ = a.ShowSettings()
			case <-quitItem.ClickedCh:
				_ = a.QuitApp()
				return
			}
		}
	}()
}

func (a *App) processImage(ctx context.Context, cfg config.Config, base64Crop string, direction translator.Direction, generation int) {
	if ctx.Err() != nil {
		return
	}
	startedAt := time.Now()
	if cfg.DirectImageInput {
		a.processVisionImage(ctx, cfg, base64Crop, direction, generation, startedAt)
		return
	}
	runtime.EventsEmit(a.ctx, "ocr-start", sentinelPayload{Generation: generation})

	result, err := a.runOCR(ctx, cfg, base64Crop)
	a.finishOCR(ctx, cfg, result, err, direction, generation, startedAt)
}

func (a *App) finishOCR(ctx context.Context, cfg config.Config, result ocr.Result, err error, direction translator.Direction, generation int, startedAt time.Time) {
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		a.emitError("ocr", err, generation)
		return
	}
	ocrElapsed := time.Since(startedAt)
	if a.log != nil {
		a.log.Infof("generation=%d ocr_ms=%d text_chars=%d blocks=%d", generation, ocrElapsed.Milliseconds(), len(result.Text), len(result.Blocks))
	}
	if result.Text == "" {
		a.emitError("ocr", errors.New("OCR returned no text"), generation)
		return
	}

	a.processText(ctx, cfg, result.Text, result.Blocks, direction, generation, startedAt, "ocr")
}

func (a *App) processText(ctx context.Context, cfg config.Config, text string, blocks []textregion.Block, direction translator.Direction, generation int, startedAt time.Time, source string) {
	if ctx.Err() != nil {
		return
	}
	if direction == translator.DirectionAuto {
		direction = translator.DetectDirection(text)
	}
	runtime.EventsEmit(a.ctx, "translation-direction", translationDirectionPayload{
		Generation: generation,
		Direction:  string(direction),
	})

	runtime.EventsEmit(a.ctx, "text-regions", textRegionsPayload{Generation: generation, Text: text, Blocks: blocks, Source: source})
	runtime.EventsEmit(a.ctx, "translation-start", sentinelPayload{Generation: generation})
	translationStartedAt := time.Now()
	var firstTokenOnce sync.Once
	emitTranslationToken := func(token string) {
		firstTokenOnce.Do(func() {
			if a.log != nil {
				a.log.Infof(
					"generation=%d first_token_ms=%d translation_wait_ms=%d",
					generation,
					time.Since(startedAt).Milliseconds(),
					time.Since(translationStartedAt).Milliseconds(),
				)
			}
		})
		if ctx.Err() != nil {
			return
		}
		runtime.EventsEmit(a.ctx, "translation-token", translationTokenPayload{
			Generation: generation,
			Token:      token,
		})
	}
	if translated, ok := localLabelTranslation(ctx, cfg, text, direction); ok {
		emitTranslationToken(translated)
		if ctx.Err() != nil {
			return
		}
		runtime.EventsEmit(a.ctx, "translation-done", sentinelPayload{Generation: generation})
		a.saveHistory(text, translated, string(direction))
		return
	}

	var translated strings.Builder
	options := translationTaskOptions(cfg)
	options.Source = source
	client := translator.NewOpenAICompatible(options)
	translationCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.TranslationTimeoutSeconds)*time.Second)
	defer cancel()
	err := client.Translate(translationCtx, text, direction, func(token string) {
		translated.WriteString(token)
		emitTranslationToken(token)
	})
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			err = fmt.Errorf("translation timed out after %d seconds: %w", cfg.TranslationTimeoutSeconds, err)
		}
		a.emitError("translation", err, generation)
		return
	}

	if ctx.Err() != nil {
		return
	}
	runtime.EventsEmit(a.ctx, "translation-done", sentinelPayload{Generation: generation})
	if a.log != nil {
		a.log.Infof("generation=%d direction=%s total_ms=%d", generation, direction, time.Since(startedAt).Milliseconds())
	}
	a.saveHistory(text, translated.String(), string(direction))
}

func (a *App) saveHistory(source string, translated string, direction string) {
	a.configMu.Lock()
	defer a.configMu.Unlock()
	a.mu.Lock()
	record := a.cfg.RecordHistory && !a.shuttingDown
	a.mu.Unlock()
	if !record {
		return
	}
	if a.historyStore == nil {
		return
	}
	if err := a.historyStore.Add(source, translated, direction); err != nil {
		a.emitError("config", fmt.Errorf("save history: %w", err), 0)
	}
}

func (a *App) GetHistory() ([]history.Entry, error) {
	if a.historyStore == nil {
		return []history.Entry{}, nil
	}
	return a.historyStore.List()
}

func (a *App) ClearHistory() error {
	a.ocrCache.Clear()
	if a.historyStore == nil {
		return nil
	}
	return a.historyStore.ClearRecent()
}

// TestConnection verifies the configured LLM endpoint with the current
// settings without saving them.
func (a *App) TestConnection(draft config.Config) error {
	cfg := draft.WithDefaults()

	if cfg.Provider != "openai-compatible" && cfg.Provider != "codex" {
		return fmt.Errorf("unsupported model provider: %s", cfg.Provider)
	}
	client := translator.NewOpenAICompatible(translationOptions(cfg))
	timeout := 15 * time.Second
	if cfg.Provider == "codex" {
		timeout = 45 * time.Second
	}
	ctx, cancel := context.WithTimeout(a.lifetimeContext(), timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	return client.Ping(ctx, cfg.DirectImageInput)
}

type EnvironmentStatus struct {
	OCRStatus            string   `json:"ocrStatus"`
	UnavailableShortcuts []string `json:"unavailableShortcuts"`
	OCRReady             bool     `json:"ocrReady"`
	OCRDetail            string   `json:"ocrDetail"`
	APIKeyConfigured     bool     `json:"apiKeyConfigured"`
	Shortcut             string   `json:"shortcut"`
	ScreenshotShortcut   string   `json:"screenshotShortcut"`
}

const autostartValueName = "snapTrans"

func (a *App) GetVersion() string {
	return buildVersion()
}

// OpenLogFolder reveals the local log directory in Explorer.
func (a *App) OpenLogFolder() error {
	if a.log == nil {
		return errors.New("log folder is not available")
	}
	dir := a.log.Dir()
	if dir == "" {
		return errors.New("log folder is not available")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return exec.Command("explorer", dir).Start()
}

func (a *App) SetAutoStart(enabled bool) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("autostart: resolve executable: %w", err)
	}
	return autostart.Set(autostartValueName, executable, enabled)
}

func (a *App) IsAutoStartEnabled() (bool, error) {
	return autostart.IsEnabled(autostartValueName)
}

// GetEnvironmentStatus inspects saved settings only. Do file I/O outside the lock.
func (a *App) GetEnvironmentStatus() EnvironmentStatus {
	a.mu.Lock()
	cfg := a.cfg.WithDefaults()
	unavailable := []string{}
	if a.shortcut == nil {
		unavailable = append(unavailable, cfg.ShortcutKey)
	}
	if a.screenshotShortcut == nil {
		unavailable = append(unavailable, cfg.ScreenshotShortcutKey)
	}
	if a.replyShortcut == nil {
		unavailable = append(unavailable, cfg.ReplyShortcutKey)
	}
	a.mu.Unlock()

	status := EnvironmentStatus{
		UnavailableShortcuts: unavailable,
		APIKeyConfigured:     strings.TrimSpace(cfg.APIKey) != "",
		Shortcut:             cfg.ShortcutKey,
		ScreenshotShortcut:   cfg.ScreenshotShortcutKey,
	}

	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	resolved, err := ocr.ResolveExecutablePath(cfg.RapidOCRPath, cwd, executable)
	if err != nil {
		status.OCRStatus = "missing"
		status.OCRReady = false
		status.OCRDetail = err.Error()
		return status
	}
	status.OCRStatus = ocr.CheckInstallation(resolved, cfg.OCRLanguage)
	status.OCRReady = status.OCRStatus == "verified"
	status.OCRDetail = resolved
	return status
}

func (a *App) registerShortcut(shortcut string) error {
	if shortcut == "" {
		shortcut = config.Default().ShortcutKey
	}

	registration, err := hotkeys.Register(shortcut, func() {
		_ = a.TriggerTranslation()
	})
	if err != nil {
		return err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.shortcut != nil {
		_ = a.shortcut.Unregister()
	}
	a.shortcut = registration
	return nil
}

func (a *App) registerScreenshotShortcut(shortcut string) error {
	if shortcut == "" {
		shortcut = config.Default().ScreenshotShortcutKey
	}

	registration, err := hotkeys.Register(shortcut, func() {
		_ = a.TriggerScreenshot()
	})
	if err != nil {
		return err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screenshotShortcut != nil {
		_ = a.screenshotShortcut.Unregister()
	}
	a.screenshotShortcut = registration
	return nil
}

// SaveScreenshot opens the native Windows save dialog and writes a PNG.
func (a *App) SaveScreenshot(dataURL string) (string, error) {
	if a.ctx == nil {
		return "", errors.New("application window is not ready")
	}
	encoded, ok := strings.CutPrefix(dataURL, "data:image/png;base64,")
	if !ok {
		return "", errors.New("screenshot must be a PNG data URL")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode screenshot: %w", err)
	}
	if len(data) == 0 || len(data) > 64*1024*1024 {
		return "", errors.New("screenshot data is empty or too large")
	}

	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save screenshot",
		DefaultFilename: "snapTrans-" + time.Now().Format("20060102-150405") + ".png",
		Filters:         []runtime.FileFilter{{DisplayName: "PNG image (*.png)", Pattern: "*.png"}},
	})
	if err != nil || path == "" {
		return path, err
	}
	if filepath.Ext(path) == "" {
		path += ".png"
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) cancelProcessing() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancelProcessingLocked()
}

func (a *App) cancelProcessingLocked() {
	if a.processing != nil {
		a.processing()
		a.processing = nil
	}
	if a.extractionCancel != nil {
		a.extractionCancel()
		a.extractionCtx, a.extractionCancel = nil, nil
	}
}

func (a *App) emitError(stage string, err error, generation int) {
	if a.ctx == nil || err == nil {
		return
	}
	if a.log != nil {
		a.log.Errorf("stage=%s generation=%d error_class=%s", stage, generation, logfile.ErrorClass(err))
	}

	runtime.EventsEmit(a.ctx, "workflow-error", workflowError{
		Generation: generation,
		Stage:      stage,
		Message:    err.Error(),
	})
}
