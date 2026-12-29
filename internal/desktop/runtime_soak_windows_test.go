//go:build windows && production

package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lxn/win"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v2"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"snaptrans/internal/capture"
	"snaptrans/internal/config"
	"snaptrans/internal/localmt"
)

// Run separately from the placement test (one Wails instance per process).
// No startup hooks, tray, global shortcuts, user files or real screen capture.
func TestHiddenWebViewSoak(t *testing.T) {
	count := os.Getenv("SNAPTRANS_WEBVIEW_SOAK")
	if count == "" {
		t.Skip("opt in with a synthetic test image and cycle count")
	}
	n, err := strconv.Atoi(count)
	require.NoError(t, err)
	require.Positive(t, n)
	require.FileExists(t, "../../frontend/dist/index.html", "build the frontend before running this test")
	defer lockPhysicalDesktop()()
	app, cfg, frame := regionFixture(t)
	raw, err := capture.EncodeOCRPNG(context.Background(), frame)
	require.NoError(t, err)
	// In latency runs hold back the end of the stream so a UI which waits for
	// completion cannot accidentally look as fast as a streaming one.
	slowTail := os.Getenv("SNAPTRANS_TEST_SPLIT_STREAM") == "1"
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := requests.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		var request struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Messages) == 0 {
			http.Error(w, "missing synthetic source", http.StatusBadRequest)
			return
		}
		// Preserve fields from the synthetic invoice. A fabricated number on
		// the first line correctly prevents it from being painted. Encode the
		// cycle in letters so the observer still verifies a fresh response.
		marker := strings.Map(func(d rune) rune { return 'a' + d - '0' }, strconv.FormatInt(id, 10))
		var reply strings.Builder
		for _, line := range strings.Split(request.Messages[len(request.Messages)-1].Content, "\n") {
			index, source, ok := strings.Cut(line, "] ")
			if !ok || !strings.HasPrefix(index, "[") {
				continue
			}
			ascii := strings.Map(func(r rune) rune {
				if r > 127 {
					return ' '
				}
				return r
			}, source)
			fmt.Fprintf(&reply, "%s] sample%s %s\n", index, marker, strings.TrimSpace(ascii))
		}
		if !strings.HasPrefix(reply.String(), "[1] ") {
			http.Error(w, "missing first source row", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"[1] \"}}]}\n\n")
		w.(http.Flusher).Flush()
		body := strings.TrimPrefix(reply.String(), "[1] ")
		if slowTail {
			first, rest, _ := strings.Cut(body, "\n")
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", first)
			w.(http.Flusher).Flush()
			time.Sleep(120 * time.Millisecond)
			body = "\n" + rest
		}
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", body)
	}))
	defer server.Close()
	cfg.BaseURL, cfg.Model, cfg.APIKey = server.URL, "test", "synthetic"
	// This isolated test has no history store. Enable multiple cached regions
	// only for the separate alternating-selection benchmark.
	cfg.RecordHistory = os.Getenv("SNAPTRANS_TEST_ALTERNATE_REGIONS") == "1"
	cfg.AutoCopy, cfg.DirectImageInput = false, false
	preview := os.Getenv("SNAPTRANS_TEST_PREVIEW") == "1"
	if preview {
		// Run the isolated protocol fixture, never an installed subscription CLI.
		fake := filepath.Join(t.TempDir(), "codex-fixture.exe")
		output, err := exec.Command("go", "test", "-c", "-o", fake, "../codex").CombinedOutput()
		require.NoError(t, err, "%s", output)
		t.Setenv("SNAPTRANS_CODEX_FAKE", "prepared-preview")
		cfg.Provider, cfg.CodexPath, cfg.CodexModel = "codex", fake, "test-model"
		cfg.FastTranslation, cfg.DirectImageInput, cfg.AutoDirection = true, true, true
		worker := localmt.Installed(app.lifetimeContext())
		require.NotNil(t, worker)
		app.preview = worker
		t.Cleanup(app.stopBackgroundWork)
	}
	cfg.OCRIdleMinutes = 1
	cfg.LowMemoryMode = os.Getenv("SNAPTRANS_TEST_LOW_MEMORY") == "1"
	store := config.NewStoreAt(filepath.Join(t.TempDir(), "config.json"), "")
	require.NoError(t, store.Save(cfg))
	opts := NewOptions(app, os.DirFS("../../frontend/dist"), store)
	require.Equal(t, cfg.LowMemoryMode, opts.Windows.WebviewGpuIsDisabled)
	if preview {
		require.Equal(t, cfg.CodexPath, app.cfg.CodexPath)
		require.True(t, app.canPreview(app.cfg, warmTranslationDirection(app.cfg)))
	} else {
		require.Equal(t, server.URL, app.cfg.BaseURL)
	}
	stage := os.Getenv("SNAPTRANS_TEST_WARM_STAGE")
	switch stage {
	case "", "capture":
		// Keep the fixture's unstarted worker for the on-demand benchmark.
		app.syncOCRWorker(app.cfg)
	case "startup", "launch":
		app.closeOCRWorker()
	default:
		t.Fatalf("unknown warm-up stage %q", stage)
	}
	var launched time.Time
	opts.OnStartup = func(ctx context.Context) {
		app.ctx = ctx
		t.Logf("stage=%s startup after %v", stage, time.Since(launched))
		if stage == "startup" {
			app.syncOCRWorker(app.cfg)
		}
	}
	opts.OnShutdown = nil
	opts.AlwaysOnTop = false
	opts.Windows.WebviewUserDataPath = testWebViewProfile(t)
	done := make(chan error, 1)
	opts.OnDomReady = func(ctx context.Context) {
		defer wr.Quit(ctx)
		t.Logf("DOM ready after %v", time.Since(launched))
		sample := capture.Result{Frame: frame, ImageBytes: raw, Width: 1920, Height: 1080}
		done <- exerciseWebView(ctx, app, sample, n, launched, t.Logf)
	}
	defer slog.SetDefault(slog.Default())
	launched = time.Now()
	if stage == "launch" {
		require.NoError(t, app.run(opts, wails.Run))
	} else {
		app.initLog()
		require.NoError(t, wails.Run(opts))
	}
	select {
	case err := <-done:
		require.NoError(t, err)
	default:
		t.Fatal("WebView did not initialize")
	}
	if !preview {
		require.Equal(t, int64(n), requests.Load())
	}
	t.Log("original preview restored on pointer release, native pin count checked")
	t.Logf("cycles=%d local_streams=%d", n, requests.Load())
}

func exerciseWebView(ctx context.Context, app *App, sample capture.Result, n int, launched time.Time, logf func(string, ...any)) error {
	deadline := time.Now().Add(15 * time.Second)
	for {
		app.mu.Lock()
		ready := app.frontendReady
		app.mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Vue did not signal frontend ready")
		}
		time.Sleep(20 * time.Millisecond)
	}
	logf("Vue ready after %v", time.Since(launched))
	events := make(chan string, 8)
	defer wr.EventsOn(ctx, "test-cycle", func(args ...any) { events <- fmt.Sprint(args...) })()
	expect := func(want string) error {
		select {
		case got := <-events:
			if got != want {
				return fmt.Errorf("expected %s, received %s", want, got)
			}
		case <-time.After(20 * time.Second):
			return fmt.Errorf("timed out waiting for %s", want)
		}
		if hwnd := mainWindowHandle(); hwnd == 0 || win.IsWindowVisible(hwnd) {
			return fmt.Errorf("expected hidden test window")
		}
		return nil
	}
	started := make(chan time.Time, 1)
	preview := os.Getenv("SNAPTRANS_TEST_PREVIEW") == "1"
	startEvent := "ocr-start"
	if preview {
		startEvent = "translation-start"
	}
	defer wr.EventsOn(ctx, startEvent, func(_ ...any) { started <- time.Now() })()
	delays := make([]time.Duration, 0, n)
	type timing struct {
		release, token, elapsed time.Duration
		streaming               bool
	}
	first := make(chan timing, 1)
	defer wr.EventsOn(ctx, "test-first", func(args ...any) {
		if len(args) != 3 {
			return
		}
		release, ok1 := args[0].(float64)
		token, ok2 := args[1].(float64)
		streaming, ok3 := args[2].(bool)
		if ok1 && ok2 && ok3 {
			first <- timing{time.Duration(release) * time.Microsecond, time.Duration(token) * time.Microsecond, time.Since(launched), streaming}
		}
	})()
	releaseTimes, tokenTimes := make([]time.Duration, 0, n), make([]time.Duration, 0, n)
	streamed := 0
	alternate := app.cfg.RecordHistory
	wr.WindowExecJS(ctx, "window.testPreview="+strconv.FormatBool(preview)+";window.testAlternate = "+strconv.FormatBool(alternate)+";"+webViewDriver)
	if err := expect("ready"); err != nil {
		return err
	}
	for i := 1; i <= n; i++ {
		if n >= 200 && i == n/2+1 {
			logf("idle for 70s after %d cycles", i-1)
			time.Sleep(70 * time.Second)
		}
		if !alternate {
			app.ocrCache.Clear()
		}
		_, id, ok := app.beginCapture()
		if !ok {
			return fmt.Errorf("capture %d rejected", i)
		}
		app.warmCaptureOCR("translate", id)
		if preview {
			go app.warmPreview(ctx)
		}
		// Reproduce a shortcut in the interval before the listener handshake.
		// The hidden driver is installed first to prevent any visible window.
		early := i == 1 && os.Getenv("SNAPTRANS_TEST_EARLY_CAPTURE") == "1"
		if early {
			app.mu.Lock()
			app.frontendReady = false
			app.mu.Unlock()
		}
		published := time.Now()
		app.publishCapture(sample, "translate", id, "", published)
		app.finishCapture(id)
		if early {
			app.mu.Lock()
			queued := app.pendingCapture != nil && app.pendingCapture.CaptureID == id && app.captureEmittedAt.IsZero()
			app.mu.Unlock()
			if !queued {
				return fmt.Errorf("early capture was not queued")
			}
			if err := app.FrontendReady(); err != nil {
				return err
			}
			logf("released early capture after simulated startup handshake")
		}
		if err := expect(strconv.Itoa(i)); err != nil {
			return err
		}
		select {
		case at := <-started:
			delays = append(delays, at.Sub(published))
		case <-time.After(time.Second):
			return fmt.Errorf("missing OCR start for cycle %d", i)
		}
		select {
		case measurement := <-first:
			if i == 1 {
				logf("launch to first DOM event: %v", measurement.elapsed)
			}
			releaseTimes = append(releaseTimes, measurement.release)
			tokenTimes = append(tokenTimes, measurement.token)
			if measurement.streaming {
				streamed++
			}
		case <-time.After(time.Second):
			return fmt.Errorf("missing first text for cycle %d", i)
		}
		app.mu.Lock()
		retained := app.frame != nil || app.processing != nil
		app.mu.Unlock()
		app.captureAssets.mu.RLock()
		retained = retained || app.captureAssets.bytes != 0 || len(app.captureAssets.images) != 0
		app.captureAssets.mu.RUnlock()
		if retained {
			return fmt.Errorf("retained frame or processing after %d", i)
		}
		if i%50 == 0 {
			logf("cycles=%d", i)
		}
	}
	if os.Getenv("SNAPTRANS_TEST_EDITOR") == "1" {
		// Exercise the async editor through Wails' production asset server.
		_, id, ok := app.beginCapture()
		if !ok {
			return fmt.Errorf("editor capture rejected")
		}
		app.publishCapture(sample, "screenshot", id, "", time.Now())
		app.finishCapture(id)
		if err := expect("editor"); err != nil {
			return err
		}
		if err := app.HideWindow(); err != nil {
			return err
		}
		logf("screenshot editor toolbar loaded")
	}
	reportLatency(logf, "publish to "+startEvent+" (synthetic drag)", delays)
	if preview && n > 1 {
		reportLatency(logf, "warm release to first DOM text", append([]time.Duration{}, releaseTimes[1:]...))
	}
	reportLatency(logf, "release to first DOM text", releaseTimes)
	reportLatency(logf, "first content token to DOM text", tokenTimes)
	logf("text rendered before completion: %d/%d", streamed, n)
	if os.Getenv("SNAPTRANS_TEST_SPLIT_STREAM") == "1" && streamed*10 < n*9 {
		return fmt.Errorf("only %d/%d cycles rendered before the end of the stream", streamed, n)
	}
	return nil
}

// Keep the window hidden. Drive the real Vue mouse and keyboard handlers,
// requiring a fresh streamed result in the DOM before closing each overlay.
const webViewDriver = `(()=>{
 const send=s=>window.runtime.EventsEmit("test-cycle",s);
 try{
 const api=window.go.desktop.App;
 const hidden=async()=>true;
 api.ShowCaptureWindowForCapture=hidden;
 if(api.ShowCaptureWindowForCapture!==hidden) throw Error("show override failed");
 const translate=api.TranslateRegion;
 if(!window.testPreview) api.TranslateRegion=(r,...args)=>translate({...r,refresh:true},...args);
 const find=id=>document.querySelector('[data-testid="'+id+'"]');
 const marker=id=>"sample"+String(id).replace(/\d/g,d=>String.fromCharCode(97+Number(d)));
 let phase="ready",cycle=0,released=0,tokenAt=0,measured=false,complete=false;
 const closeResult=()=>{
    phase="closing";
    window.dispatchEvent(new KeyboardEvent("keydown",{key:"Escape"}));
 };
 const compareOriginal=async()=>{
    const button=find("original-preview-hint");
    const content=find("result-content");
    if (!button || !content) throw Error("missing original preview");
    const pointer=type=>button.dispatchEvent(new PointerEvent(type,{pointerId:1,button:0,isPrimary:true,bubbles:true,cancelable:true}));
    pointer("pointerdown");
    await Promise.resolve();
    if(content.getAttribute("aria-hidden")!=="true") throw Error("original not shown");
    pointer("pointerup");
    await Promise.resolve();
    if(content.getAttribute("aria-hidden")!=="false") throw Error("translation not restored");
    if (await api.ActivePinCount() !== 0) throw Error("unexpected pins in isolated process");
    closeResult();
 };
 window.runtime.EventsOn("translation-token",e=>{if(!tokenAt&&e.token.includes("sample"))tokenAt=performance.now()});
 window.runtime.EventsOn("translation-preview",e=>{if(window.testPreview&&(e.token?.trim()||e.rows?.some(Boolean)))tokenAt=performance.now()});
 window.runtime.EventsOn("translation-done",()=>{complete=true});
 window.runtime.EventsOn("workflow-error",e=>send("error "+e.stage+" "+e.message));
 new MutationObserver(()=>{
    if(phase==="ready"&&find("capture-hint")){
        phase="running";
        const el=find("capture-hint").closest("section");
        const mouse=(type,x,y)=>el.dispatchEvent(new MouseEvent(type,{clientX:x,clientY:y,button:0,bubbles:true}));
        mouse("mousedown",0,0);
        const right=window.testPreview?innerWidth*700/1920:innerWidth-(window.testAlternate&&cycle%2 ? 80 : 1);
        const bottom=window.testPreview?innerHeight*160/1080:innerHeight-1;
        mouse("mousemove",right,bottom);
        measured=false;complete=false;tokenAt=0;released=performance.now();
        mouse("mouseup",right,bottom);
    } else if(phase==="running"&&find("screenshot-toolbar")){
        phase="editor";
        send("editor");
    } else if(phase==="running"&&(window.testPreview ?
        find("local-preview-status") && find("result-content")?.textContent.trim() :
        find("result-panel")?.textContent.includes(marker(cycle+1)))){
        if(!measured){
          const now=performance.now();
          if(!tokenAt) return send("content token missing");
          window.runtime.EventsEmit("test-first",Math.round((now-released)*1000),Math.round((now-tokenAt)*1000),!complete);
          measured=true;
        }
        if(!window.testPreview&&!find("retranslate"))return;
        if (cycle===0) {
           phase="comparing";
           compareOriginal().catch(e=>send(String(e)));
        } else closeResult();
    } else if(phase==="closing"&&!find("result-panel")&&!document.querySelector("section canvas")){
        phase="ready";
        send(String(++cycle));
    }
 }).observe(document.body,{childList:true,subtree:true,characterData:true});
 send("ready");
 }catch(e){send(String(e))}
})()`
