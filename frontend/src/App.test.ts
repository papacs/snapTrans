import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App.vue";
import tweetOCR from "./utils/fixtures/tweet-ocr.json";

enableAutoUnmount(afterEach);

const backendMocks = vi.hoisted(() => {
  type Listener = (payload: unknown) => void;
  const listeners = new Map<string, Set<Listener>>();
  const defaultConfig = {
    features: {textExtraction:true, tableExtraction:true, pin:true, textActions:true, redaction:true, historyTools:true, memeExplanation:false, learningCards:false, shareCards:false, imageCompare:false},
    uiLanguage: "zh-CN" as const,
    theme: "light" as const,
    shortcutKey: "Alt+Q",
    screenshotShortcutKey: "Alt+W",
    apiKey: "",
    baseURL: "https://api.deepseek.com",
    model: "deepseek-chat",
    provider: "openai-compatible" as "openai-compatible" | "codex",
    codexPath: "",
    codexModel: "",
    codexReasoningEffort: "low" as const,
    directImageInput: false,
    fastTranslation: true,
    replyShortcutKey: "Alt+R",
    rapidOCRPath: "./RapidOCR-json_v0.2.0",
    rapidOCRTimeoutSeconds: 15,
    translationTimeoutSeconds: 60,
    autoDirection: false,
    targetLanguage: "to-zh" as "to-zh" | "to-en" | "to-th",
    ocrLanguage: "default" as "default" | "th" | "auto",
    persistentOCR: true,
    ocrIdleMinutes: 5,
    lowMemoryMode: false,
    autoCopy: false,
    systemPrompt: "",
    glossary: ""
  };

  function emit(eventName: string, payload: unknown): void {
    for (const listener of listeners.get(eventName) ?? []) {
      listener(payload);
    }
  }

  return {
    defaultConfig,
    listeners,
    emit,
    copyImageDataUrl: vi.fn(async () => {}),
    beginScrollingScreenshot: vi.fn(async (): Promise<import("./services/backend").ManualScrollStatus> => ({
      frames: 1,
      width: 440,
      height: 290
    })),
    stepScrollingScreenshot: vi.fn(async () => ({
      previewImage: "data:image/png;base64,cHJldmlldw==",
      frames: 2,
      width: 440,
      height: 580,
      appended: true
    })),
    finishScrollingScreenshot: vi.fn(async () => ({
      image: "data:image/png;base64,bG9uZw==",
      width: 440,
      height: 870,
      originX: 80,
      originY: 70,
      source: "browser" as const,
      mode: "screenshot" as const,
      scrollFrames: 3
    })),
    cancelScrollingScreenshot: vi.fn(async () => {}),
    copyText: vi.fn(async () => {}),
    extractText: vi.fn(async () => ({
      text: "\u622a\u56fe\u91cc\u7684\u6587\u5b57\u53ef\u4ee5\u7f16\u8f91\u548c\u590d\u5236\u3002",
      blocks: [] as import("./services/backend").OCRBlockPayload[]
    })),
    frontendReady: vi.fn(async () => {}),
    getHistory: vi.fn(async (): Promise<import("./services/backend").HistoryEntry[]> => []),
    getCodexStatus: vi.fn(async () => ({authenticated:true,email:"",plan:"plus",models:[]})),
    testConnection: vi.fn(async (_config: unknown) => {}),
    startTextAction: vi.fn(async (_request: import("./services/backend").TextActionRequest) => {}),
    warmReply: vi.fn(async (_scene: import("./utils/reply").ReplyScene, _inputMode: "ocr" | "image") => {}),
    cancelTextAction: vi.fn(async (_id: string) => {}),
    saveConfig: vi.fn(async (_config: unknown, _autoStart?: boolean) => {}),
    setAutoStart: vi.fn(async () => {}),
    isAutoStartEnabled: vi.fn(async () => false),
    hideWindow: vi.fn(async () => {}),
    minimizeWindow: vi.fn(() => {}),
    isDesktop: false,
    reportTranslationTiming: vi.fn(async (_timing: import("./services/backend").TranslationTiming) => {}),
    getEnvironmentStatus: vi.fn(async (): Promise<import("./services/backend").EnvironmentStatus | null> => null),
    loadConfig: vi.fn(async () => ({ ...defaultConfig })),
    processImage: vi.fn(async (_image: string, _direction: string, _generation: number) => {}),
    translateSelection: vi.fn(async (_id: string, _direction: string, _generation: number) => {}),
    translateRegion: vi.fn(async (_region: unknown, _direction: string, _generation: number) => {}),
    saveScreenshot: vi.fn(async () => "capture.png"),
    showCaptureWindow: vi.fn(async (_captureId?: number) => true),
    showSettingsWindow: vi.fn(async () => {}),
    triggerCapture: vi.fn(async () => {
      emit("capture-start", {
        image: "data:image/png;base64,ZmFrZQ==",
        width: 800,
        height: 600,
        originX: 0,
        originY: 0,
        source: "browser"
      });
    }),
    triggerScreenshot: vi.fn(async () => {
      emit("capture-start", {
        image: "data:image/png;base64,ZmFrZQ==",
        width: 800,
        height: 600,
        originX: 0,
        originY: 0,
        source: "browser",
        mode: "screenshot"
      });
    })
  };
});

vi.mock("./services/backend", () => ({
  activePinCount: async () => 0,
  beginScrollingScreenshot: backendMocks.beginScrollingScreenshot,
  cancelScrollingScreenshot: backendMocks.cancelScrollingScreenshot,
  copyImageDataUrl: backendMocks.copyImageDataUrl,
  copyText: backendMocks.copyText,
  extractText: backendMocks.extractText,
  defaultConfig: backendMocks.defaultConfig,
  frontendReady: backendMocks.frontendReady,
  finishScrollingScreenshot: backendMocks.finishScrollingScreenshot,
  getHistory: backendMocks.getHistory,
  hasWailsBackend: () => backendMocks.isDesktop,
  hideWindow: backendMocks.hideWindow,
  minimizeWindow: backendMocks.minimizeWindow,
  loadConfig: backendMocks.loadConfig,
  onBackendEvent: (eventName: string, callback: (payload: unknown) => void) => {
    const listeners = backendMocks.listeners.get(eventName) ?? new Set<(payload: unknown) => void>();
    listeners.add(callback);
    backendMocks.listeners.set(eventName, listeners);
    return () => listeners.delete(callback);
  },
  processImage: backendMocks.processImage,
  saveScreenshot: backendMocks.saveScreenshot,
  saveConfig: backendMocks.saveConfig,
  testConnection: backendMocks.testConnection,
  startTextAction: backendMocks.startTextAction,
  warmReply: backendMocks.warmReply,
  cancelTextAction: backendMocks.cancelTextAction,
  triggerReply: vi.fn(async () => backendMocks.emit("capture-start", {image:"data:image/png;base64,ZmFrZQ==",width:800,height:600,source:"browser",mode:"reply"})),
  setAutoStart: backendMocks.setAutoStart,
  isAutoStartEnabled: backendMocks.isAutoStartEnabled,
  getEnvironmentStatus: backendMocks.getEnvironmentStatus,
  reportTranslationTiming: backendMocks.reportTranslationTiming,
  requestSettings: vi.fn(async () => backendMocks.emit("settings-open", {})),
  getCodexStatus: backendMocks.getCodexStatus,
  loginCodex: vi.fn(async () => {}),
  cancelCodexLogin: vi.fn(async () => {}),
  getVersion: vi.fn(async () => "test"),
  showCaptureWindow: backendMocks.showCaptureWindow,
  showSettingsWindow: backendMocks.showSettingsWindow,
  stepScrollingScreenshot: backendMocks.stepScrollingScreenshot,
  translateRegion: backendMocks.translateRegion,
  translateSelection: backendMocks.translateSelection,
  triggerCapture: backendMocks.triggerCapture,
  triggerScreenshot: backendMocks.triggerScreenshot
}));

class MockImage {
  naturalWidth = 800;
  naturalHeight = 600;
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;

  set src(_value: string) {
    queueMicrotask(() => this.onload?.());
  }
  removeAttribute(_name: string): void {}
}

class ControlledImage {
  naturalWidth = 800;
  naturalHeight = 600;
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  source = "";

  set src(value: string) {
    this.source = value;
    controlledImages.push(this);
  }

  resolve(): void {
    this.onload?.();
  }
  removeAttribute(name: string): void {
    if (name === "src") this.source = "";
  }
}

class MockFileReader {
	result: string | ArrayBuffer | null = null;
	error: DOMException | null = null;
	onload: (() => void) | null = null;
	onerror: (() => void) | null = null;

	readAsDataURL(_blob: Blob): void {
		this.result = "data:image/png;base64,c2VsZWN0aW9u";
		queueMicrotask(() => this.onload?.());
	}
}

const controlledImages: ControlledImage[] = [];
let drawImageMock: ReturnType<typeof vi.fn>;

function stylePx(style: string | undefined, property: string): number {
  const match = new RegExp(`${property}:\\s*(-?\\d+(?:\\.\\d+)?)px`).exec(style ?? "");
  return match ? Number.parseFloat(match[1]) : Number.NaN;
}

describe("App capture cancellation", () => {
  beforeEach(() => {
    backendMocks.listeners.clear();
    backendMocks.hideWindow.mockClear();
    backendMocks.minimizeWindow.mockClear();
    backendMocks.copyImageDataUrl.mockClear();
    backendMocks.beginScrollingScreenshot.mockClear();
    backendMocks.cancelScrollingScreenshot.mockClear();
    backendMocks.finishScrollingScreenshot.mockClear();
    backendMocks.stepScrollingScreenshot.mockClear();
    backendMocks.copyText.mockClear();
    backendMocks.extractText.mockClear();
    backendMocks.frontendReady.mockClear();
    backendMocks.getHistory.mockClear();
    backendMocks.getCodexStatus.mockClear();
    backendMocks.isDesktop = false;
    backendMocks.processImage.mockClear();
    backendMocks.translateRegion.mockClear();
    backendMocks.translateSelection.mockClear();
    backendMocks.startTextAction.mockClear();
    backendMocks.warmReply.mockClear();
    backendMocks.cancelTextAction.mockClear();
    backendMocks.saveScreenshot.mockClear();
    backendMocks.showCaptureWindow.mockClear();
    backendMocks.showSettingsWindow.mockClear();
    backendMocks.triggerCapture.mockClear();
    backendMocks.loadConfig.mockClear();
    controlledImages.length = 0;
    drawImageMock = vi.fn();
    vi.stubGlobal("Image", MockImage);
		vi.stubGlobal("FileReader", MockFileReader);
    const getImageData = vi.fn((x: number, _y: number, width: number) => {
      const textColor =
        x > 150 && width > 500
          ? [255, 83, 22, 255, 250, 91, 30, 255]
          : [248, 250, 252, 255, 242, 245, 250, 255];

      return {
        data: new Uint8ClampedArray([
          18, 24, 38, 255,
          20, 26, 40, 255,
          19, 25, 39, 255,
          18, 24, 38, 255,
          19, 25, 39, 255,
          ...textColor
        ])
      };
    });
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({
      clearRect: vi.fn(),
      scale: vi.fn(), rect: vi.fn(), clip: vi.fn(),
      drawImage: drawImageMock,
      fillRect: vi.fn(),
      fillText: vi.fn(),
      beginPath: vi.fn(),
      ellipse: vi.fn(),
      getImageData,
      lineTo: vi.fn(),
      measureText: vi.fn(function(this: CanvasRenderingContext2D, text: string) {
        const size=Number(this.font?.match(/([\d.]+)px/)?.[1] ?? 16);
        return {width:Array.from(text).reduce((sum,char)=>sum+size*(/[\p{Script=Han}]/u.test(char)?1:/\s/.test(char)?0.3:0.55),0)};
      }),
      moveTo: vi.fn(),
      restore: vi.fn(),
      save: vi.fn(),
      stroke: vi.fn(),
      strokeRect: vi.fn()
    } as unknown as CanvasRenderingContext2D);
		vi.spyOn(HTMLCanvasElement.prototype, "toBlob").mockImplementation((callback) => {
			callback(new Blob(["selection"], { type: "image/png" }));
		});
    vi.spyOn(HTMLCanvasElement.prototype, "toDataURL").mockReturnValue("data:image/png;base64,c2VsZWN0aW9u");
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue({
      x: 0,
      y: 0,
      left: 0,
      top: 0,
      right: 800,
      bottom: 600,
      width: 800,
      height: 600,
      toJSON: () => ({})
    } as DOMRect);
  });

  afterEach(() => {
    backendMocks.testConnection.mockReset();
    backendMocks.saveConfig.mockReset();
    backendMocks.setAutoStart.mockClear();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("starts reply drafting on mouse release without starting translation", async () => {
    const wrapper = mount(App); await flushPromises();
    await wrapper.get('[data-testid="trigger-reply"]').trigger("click"); await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0,clientX:80,clientY:80});
    await layer.trigger("mousemove", {clientX:460,clientY:300});
    await layer.trigger("mouseup", {button:0,clientX:460,clientY:300}); await flushPromises();
    expect(wrapper.find('[data-testid="reply-panel"]').exists()).toBe(true);
    expect(backendMocks.startTextAction).toHaveBeenCalledWith(expect.objectContaining({action:"reply",region:{x:80,y:80,width:380,height:220}}));
    expect(backendMocks.translateRegion).not.toHaveBeenCalled();
    expect(backendMocks.processImage).not.toHaveBeenCalled();
    const request=backendMocks.startTextAction.mock.calls[0]![0];
    await wrapper.get('[aria-label="关闭回复助手"]').trigger("click");await flushPromises();
    expect(backendMocks.cancelTextAction).toHaveBeenCalledWith(request.id);
    expect(backendMocks.hideWindow).toHaveBeenCalled();
  });

  it.each([false, true])("warms only the remembered reply scene and input mode before selection (image=%s)", async directImageInput => {
    sessionStorage.setItem("snaptrans.reply.scene", "work");
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig,directImageInput});
    backendMocks.warmReply.mockRejectedValueOnce(new Error("Warmup unavailable"));
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    expect(backendMocks.warmReply).not.toHaveBeenCalled();
    await backendMocks.triggerScreenshot();
    await flushPromises();
    expect(backendMocks.warmReply).not.toHaveBeenCalled();
    backendMocks.emit("capture-start", {image:"data:image/png;base64,test",captureId:35,width:800,height:600,mode:"reply"});
    await flushPromises();
    expect(backendMocks.warmReply).toHaveBeenCalledExactlyOnceWith("work",directImageInput ? "image" : "ocr");
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
    expect(backendMocks.startTextAction).not.toHaveBeenCalled();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0,clientX:80,clientY:80});
    await layer.trigger("mouseup", {button:0,clientX:460,clientY:300});
    await flushPromises();
    expect(backendMocks.startTextAction).toHaveBeenCalledWith(expect.objectContaining({action:"reply",scene:"work",region:{captureId:35,x:80,y:80,width:380,height:220},inputMode:directImageInput ? "image" : "ocr"}));
    expect(backendMocks.warmReply).toHaveBeenCalledTimes(1);
    sessionStorage.removeItem("snaptrans.reply.scene");
  });

  it("can reply from a vision translation without OCR text", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig,directImageInput:true});
    const wrapper = mount(App); await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click"); await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0,clientX:80,clientY:80});
    await layer.trigger("mouseup", {button:0,clientX:460,clientY:300}); await flushPromises();
    backendMocks.emit("text-regions", {generation:1,source:"image",text:"",blocks:[]});
    backendMocks.emit("translation-start", {generation:1});
    backendMocks.emit("translation-token", {generation:1,token:"图片中的译文"});
    backendMocks.emit("translation-done", {generation:1}); await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toContain("图片中的译文");
    expect(wrapper.find('[aria-label="Show full translation"]').exists()).toBe(true);
    await wrapper.get('[data-testid="reply-from-result"]').trigger("click"); await flushPromises();
    expect(backendMocks.startTextAction).toHaveBeenCalledWith(expect.objectContaining({action:"reply",inputMode:"image",text:"",region:{x:80,y:80,width:380,height:220}}));
  });

  async function startScreenshot(directImageInput = true, autoCopy = false) {
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig, directImageInput, autoCopy});
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0, clientX:80, clientY:80});
    await layer.trigger("mousemove", {clientX:460, clientY:300});
    expect(wrapper.get('[data-testid="transfer-hint"]').text()).toBe(directImageInput ? "发送选区图片" : "只发送文字");
    await layer.trigger("mouseup", {button:0, clientX:460, clientY:300});
    await flushPromises();
    expect(wrapper.find('[data-testid="retranslate"]').exists()).toBe(false);
    backendMocks.emit("translation-start", {generation:1});
    return wrapper;
  }

  it("shows a local draft through refinement, then replaces it and only auto-copies the final result", async () => {
    const wrapper = await startScreenshot(true, true);
    backendMocks.emit("translation-preview", {generation:0, token:"上次译文"});
    backendMocks.emit("translation-preview", {generation:1, token:"本机初稿"});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toContain("本机初稿");
    expect(wrapper.get('[data-testid="local-preview-status"]').text()).toContain("精译中");
    backendMocks.emit("translation-token", {generation:1, token:"精"});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toContain("本机初稿");
    expect(backendMocks.copyText).not.toHaveBeenCalled();
    backendMocks.emit("translation-token", {generation:1, token:"译结果"});
    backendMocks.emit("translation-done", {generation:1});
    backendMocks.emit("translation-preview", {generation:1, token:"过期初稿"});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toContain("精译结果");
    expect(wrapper.find('[data-testid="local-preview-status"]').exists()).toBe(false);
    expect(backendMocks.copyText).toHaveBeenCalledExactlyOnceWith("精译结果");
  });

  it("keeps a complete draft labeled if the final stream fails and clears it on retry", async () => {
    const wrapper = await startScreenshot(true, true);
    backendMocks.emit("translation-preview", {generation:1, token:"本机初稿"});
    backendMocks.emit("translation-token", {generation:1, token:"精"});
    backendMocks.emit("workflow-error", {generation:1, stage:"translation", message:"timeout"});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toContain("本机初稿");
    expect(wrapper.get('[data-testid="partial-translation"]').text()).toContain("精译失败");
    expect(backendMocks.copyText).not.toHaveBeenCalled();
    await wrapper.get('[aria-label="Retry translation"]').trigger("click");
    await flushPromises();
    backendMocks.emit("translation-token", {generation:2, token:"优先显示"});
    backendMocks.emit("translation-preview", {generation:2, token:"迟到的快译"});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toContain("优先显示");
    expect(wrapper.find('[data-testid="local-preview-status"]').exists()).toBe(false);
  });

  it("places a vision draft and plain final labels in the same slots without rewriting the copied result", async () => {
    const wrapper = await startScreenshot(true, true);
    const blocks = ["Support", "System status", "Careers"].map((text,i) => ({
      text, x: i * .32, y: .3, width: .26, height: .1
    }));
    backendMocks.emit("text-regions",{generation:1, source:"image", text:"", blocks});
    backendMocks.emit("translation-preview",{generation:1,token:"支持\n系统状态\n招聘"});
    await flushPromises();
    const labels = () => wrapper.findAll('[data-testid="ocr-block"]');
    expect(labels().map(b => b.text())).toEqual(["支持","系统状态","招聘"]);
    const left = labels().map(b => stylePx(b.attributes("style"),"left"));
    const final = "帮助 | 运行状态 | 职位";
    backendMocks.emit("translation-token",{generation:1,token:final});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    expect(labels().map(b => b.text())).toEqual(["帮助","运行状态","职位"]);
    expect(labels().map(b => stylePx(b.attributes("style"),"left"))).toEqual(left);
    expect(backendMocks.copyText).toHaveBeenCalledWith(final);
    expect(wrapper.get('[data-testid="result-panel"]').classes()).not.toContain("bg-white");
  });

  it("keeps the visible row and exact styles when a refined label cannot fit", async () => {
    const wrapper = await startScreenshot(true, true);
    const blocks = ["Support","Account","Help"].map((text,i) => ({
      text,x:.32*i,y:.3,width:.23,height:.1
    }));
    backendMocks.emit("text-regions",{generation:1,source:"image",blocks});
    backendMocks.emit("translation-preview",{generation:1,token:"支持\n账户\n帮助"});
    await flushPromises();
    const labels = () => wrapper.findAll('[data-testid="ocr-block"]');
    const styles = (value="") => value.split(";").map(s=>s.trim()).sort();
    const before = labels().map(b => ({node:b.element,style:styles(b.attributes("style"))}));
    expect(before).toHaveLength(3);
    const final = "技术支持 | 账户 | 通过我们的帮助中心了解所有详细信息和使用说明";
    backendMocks.emit("translation-token",{generation:1,token:final});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    expect(labels()).toHaveLength(3);
    labels().forEach((b,i) => {
      expect(b.element).toBe(before[i]!.node);
      expect(styles(b.attributes("style"))).toEqual(before[i]!.style);
    });
    expect(labels().map(b => b.text())).toEqual(["技术支持","账户","帮助"]);
    expect(wrapper.get('[data-testid="layout-partial"]').text()).toContain("保留快译");
    expect(wrapper.get('[data-testid="result-panel"]').classes()).not.toContain("bg-white");
    expect(backendMocks.copyText).toHaveBeenCalledWith(final);
  });

  it("lays out a document from image metadata without a local translation", async () => {
    const wrapper = await startScreenshot();
    const blocks = ["Your account has been updated", "reader@example.com", "Open account"].map((text,i) => ({
      text, x: .05, y: .1 + .28 * i, width: .8, height: .09
    }));
    backendMocks.emit("text-regions",{generation:1, source:"image",text:"", blocks});
    backendMocks.emit("text-regions",{generation:1, source:"image",text:"", blocks:[]});
    backendMocks.emit("translation-token",{generation:1, token:"您的账号已更新。\n\nreader@example.com\n打开账号"});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    expect(wrapper.find('[data-testid="translation-result"]').exists()).toBe(false);
    expect(wrapper.get('[data-testid="translation-line"]').text()).toContain("您的账号已更新");
    expect(wrapper.get('[data-testid="ocr-block"]').text()).toBe("打开账号");
    expect(wrapper.get('[data-testid="result-panel"]').text()).not.toContain("reader@example.com");
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    expect(wrapper.get('[data-testid="full-translation"]').text()).toContain("reader@example.com");
  });

  it.each(["M", "区"])("keeps the document anchored across two OCR bands, a %s mail glyph and extra final text", async glyph => {
    const wrapper = await startScreenshot();
    const boxes = [
      {text:"Order 1234 was processed.", x:.07,y:.05,width:.82,height:.09},
      {text:"Please read the report.", x:.07,y:.21,width:.82,height:.09},
      {text:glyph,x:.05,y:.45,width:.05,height:.07},
      {text:"reader@example.com",x:.15,y:.45,width:.5,height:.07},
      {text:"Email address",x:.15,y:.58,width:.38,height:.07},
      {text:"View account",x:.3,y:.82,width:.4,height:.09}
    ];
    const layout = (blocks:typeof boxes) => backendMocks.emit("text-regions", {generation:1,source:"image",text:"",blocks});
    const preview = (rows:string[]) => backendMocks.emit("translation-preview", {generation:1,direction:"to-zh",rows});
    const placed = () => wrapper.findAll('[data-testid="ocr-block"],[data-testid="translation-line"]');
    const positions = () => placed().map(b => ["left","top","font-size"].map(k=>stylePx(b.attributes("style"),k)));
    const first = ["订单 1234 已完成。","请阅读报告。"];
    layout(boxes.slice(0,2));
    preview(first);
    await flushPromises();
    expect(placed().map(b=>b.text())).toEqual(first);
    const anchors=positions();
    layout(boxes);
    preview([...first,"","","邮箱地址","查看账号"]);
    await flushPromises();
    expect(positions().slice(0,2)).toEqual(anchors);
    const all = positions();
    expect(all).toHaveLength(4);
    const final = "**订单 1234 已处理。**\n\n请阅读这份报告。\n\nreader@example.com  \n电子邮箱地址\n\n**查看账号**\n\n额外页脚";
    backendMocks.emit("translation-token",{generation:1,token:final});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    expect(wrapper.find('[data-testid="translation-result"]').exists()).toBe(false);
    expect(placed().map(b=>b.text())).toEqual(["订单 1234 已处理。","请阅读这份报告。","电子邮箱地址","查看账号"]);
    expect(positions()).toEqual(all);
    expect(wrapper.get('[data-testid="layout-partial"]').text()).toContain("未对齐");
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    expect(wrapper.get('[data-testid="full-translation"]').text()).toContain("额外页脚");
  });

  async function completedScreenshot(directImageInput = true) {
    const wrapper = await startScreenshot(directImageInput);
    backendMocks.emit("translation-token", {generation:1, token:"此通知单"});
    backendMocks.emit("translation-done", {generation:1});
    await flushPromises();
    return wrapper;
  }

  it("corrects a successful image translation in place and keeps Thai OCR for target changes only in this capture", async () => {
    const wrapper = await completedScreenshot();
    const region = { x:80, y:80, width:380, height:220, ocrLanguage:"th" };
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    await wrapper.get('[data-testid="ocr-th"]').trigger("click");
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(region, "to-zh", 2, "ocr");
    backendMocks.emit("translation-start", {generation:2});
    backendMocks.emit("translation-token", {generation:2, token:"发票"});
    backendMocks.emit("translation-done", {generation:2});
    await flushPromises();
    expect(wrapper.text()).toContain("发票");
    expect(wrapper.text()).not.toContain("此通知单");
    expect(wrapper.find('[data-testid="restore-result"]').exists()).toBe(false);
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    await wrapper.get('[data-testid="target-to-th"]').trigger("click");
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(region, "to-th", 3, "ocr");
    expect(backendMocks.saveConfig).not.toHaveBeenCalled();
    backendMocks.emit("capture-start", {image:"data:image/png;base64,ZmFrZQ==",width:800,height:600,source:"browser",mode:"translate"});
    await flushPromises();
    expect(wrapper.get('[data-testid="capture-hint"]').text()).toContain("发送选区图片");
    expect(wrapper.find('[data-testid="restore-result"]').exists()).toBe(false);
  });

  it("only sends a region to vision after explicit choice and restores the previous result on failure", async () => {
    const wrapper = await completedScreenshot(false);
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    await flushPromises();
    expect(wrapper.find('[data-testid="retranslate-menu"]').exists()).toBe(false);
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    expect(backendMocks.translateRegion).toHaveBeenCalledTimes(1);
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    await wrapper.get('[data-testid="use-image"]').trigger("click");
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({x:80,y:80,width:380,height:220}, "to-zh", 2, "image");
    backendMocks.emit("workflow-error", {generation:2,stage:"translation",message:"image rejected"});
    await flushPromises();
    await wrapper.get('[data-testid="restore-result"]').trigger("click");
    backendMocks.emit("translation-token", {generation:2, token:"stale"});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toBe("此通知单");
    expect(backendMocks.translateRegion).toHaveBeenCalledTimes(2);
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    await wrapper.get('[data-testid="regenerate"]').trigger("click");
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({x:80,y:80,width:380,height:220,refresh:true}, "to-zh", 4);
  });

  it.each([false, true])("offers an explicit OCR retry after vision failure (partial=%s)", async partial => {
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig,directImageInput:true});
    const wrapper = mount(App); await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click"); await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0,clientX:80,clientY:80});
    await layer.trigger("mouseup", {button:0,clientX:460,clientY:300}); await flushPromises();
    backendMocks.emit("text-regions", {generation:1,source:"image",text:"",blocks:[]});
    if (partial) backendMocks.emit("translation-token", {generation:1,token:"Half translation"});
    backendMocks.emit("workflow-error", {generation:1,stage:"translation",message:"image rejected"}); await flushPromises();
    await wrapper.get('[data-testid="retry-with-ocr"]').trigger("click"); await flushPromises();
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({x:80,y:80,width:380,height:220},"to-zh",2,"ocr");
    expect(backendMocks.saveConfig).not.toHaveBeenCalled();
    expect(wrapper.get('[data-testid="translation-progress"]').text()).toContain("识别文字中...");
    backendMocks.emit("workflow-error", {generation:2,stage:"translation",message:"offline"}); await flushPromises();
    expect(wrapper.find('[data-testid="retry-with-ocr"]').exists()).toBe(false);
    wrapper.unmount();
  });

  it.each(["processing", "streaming", "done", "error"])("Escape closes a %s result and cancels the workflow", async (state) => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0,clientX:80,clientY:80});
    await layer.trigger("mouseup", {button:0,clientX:480,clientY:280});
    await flushPromises();
    if (state === "streaming" || state === "done") backendMocks.emit("translation-token", {generation:1,token:"[1] 你好"});
    if (state === "done") backendMocks.emit("translation-done", {generation:1});
    if (state === "error") backendMocks.emit("workflow-error", {generation:1,stage:"translation",message:"offline"});
    await flushPromises();
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(true);
    window.dispatchEvent(new KeyboardEvent("keydown", {key:"Escape"}));
    await flushPromises();
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(false);
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
    backendMocks.emit("translation-token", {generation:1,token:"late"});
    await flushPromises();
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(false);
  });


  it("lays out tweet paragraphs locally even when the selection includes social counters", async () => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", {button:0,clientX:14,clientY:80});
    await layer.trigger("mouseup", {button:0,clientX:607,clientY:394});
    await flushPromises();
    backendMocks.emit("ocr-result", {generation:1,...tweetOCR});
    backendMocks.emit("translation-token", {generation:1,token:[
      "[1] Tibo@thsottiaux·8小时",
      "[2] Brent 是桌面应用品质和体验提升的最大功臣之一。",
      "[3] 桌面应用。",
      "[4] 日复一日，不断改进。",
      "[5] Brent Traut @btraut·9小时",
      "[6] 上周，我为 ChatGPT 桌面应用提交了一项更新，",
      "[7] 让长线程加载更快。不只是一点，而是快了很多。",
      "[8] 长线程加载速度提升超过 90%。",
      "[9] 长线程内存占用减少超过 90%。",
      "[10] Q 107", "[11] t7 51", "[12] 2,941", "[13] l.l 27万"
    ].join("\n")});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    const paragraphs=wrapper.findAll("[data-testid='translation-line']");
    expect(paragraphs.length).toBeGreaterThanOrEqual(5);
    expect(paragraphs.every(line=>line.attributes("style")?.includes("text-align: left"))).toBe(true);
    expect(paragraphs.some(line=>line.text().includes("内存占用"))).toBe(true);
  });

  it("cancels capture selection with right click", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();

    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);

    await wrapper.find("section.cursor-crosshair").trigger("contextmenu");
    await flushPromises();

    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(false);
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it("cancels capture selection with Escape", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();

    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);

    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    await flushPromises();

    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(false);
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it("supports Ctrl+Z in the screenshot annotation toolbar and copies the image", async () => {
    const wrapper = mount(App);
    await flushPromises();

    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,ZmFrZQ==",
      width: 800,
      height: 600,
      originX: 0,
      originY: 0,
      source: "browser",
      mode: "screenshot"
    });
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 520, clientY: 360 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 520, clientY: 360 }));
    await flushPromises();

    const screenshotToolbar = await vi.waitFor(() => wrapper.get("[data-testid='screenshot-toolbar']"), { timeout: 3000 });
    expect(screenshotToolbar.classes()).toContain("flex-wrap");
    expect(screenshotToolbar.classes()).not.toContain("overflow-x-auto");
    expect(backendMocks.processImage).not.toHaveBeenCalled();

    await wrapper.find("[data-testid='annotation-rectangle']").trigger("click");
    const editor = wrapper.find("[data-testid='screenshot-editor'] canvas");
    await editor.trigger("mousedown", { button: 0, clientX: 120, clientY: 120 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 260, clientY: 220 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 260, clientY: 220 }));
    await flushPromises();
    const undoButton = wrapper.find("[data-testid='annotation-undo']");
    expect((undoButton.element as HTMLButtonElement).disabled).toBe(false);

    const undoEvent = new KeyboardEvent("keydown", {
      key: "z",
      ctrlKey: true,
      bubbles: true,
      cancelable: true
    });
    window.dispatchEvent(undoEvent);
    await flushPromises();

    expect(undoEvent.defaultPrevented).toBe(true);
    expect((undoButton.element as HTMLButtonElement).disabled).toBe(true);

    await wrapper.find("[data-testid='screenshot-complete']").trigger("click");
    await flushPromises();

    expect(backendMocks.copyImageDataUrl).toHaveBeenCalledWith("data:image/png;base64,c2VsZWN0aW9u");
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  async function editingScreenshot() {
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerScreenshot();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 80, clientY: 70 });
    await layer.trigger("mouseup", { clientX: 520, clientY: 360 });
    await vi.waitFor(() => wrapper.get("[data-testid='screenshot-toolbar']"), { timeout: 3000 });
    return wrapper;
  }

  it("screenshot completion does not close a new capture when an older copy finishes", async () => {
    const wrapper = await editingScreenshot();
    let finish!: () => void;
    backendMocks.copyImageDataUrl.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve; }));
    await wrapper.get("[data-testid='screenshot-complete']").trigger("click");
    await backendMocks.triggerScreenshot();
    await flushPromises();
    finish();
    await flushPromises();

    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
  });

  it.each(["success", "failure"])("screenshot save ignores an older %s after a new screenshot starts", async outcome => {
    const wrapper = await editingScreenshot();
    let finish!: (path: string) => void;
    let fail!: (error: Error) => void;
    backendMocks.saveScreenshot.mockImplementationOnce(() => new Promise<string>((resolve, reject) => { finish = resolve; fail = reject; }));
    await wrapper.get("[data-testid='screenshot-save']").trigger("click");
    await backendMocks.triggerScreenshot();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 80, clientY: 70 });
    await layer.trigger("mouseup", { clientX: 520, clientY: 360 });
    await flushPromises();
    if (outcome === "success") finish("older.png");
    else fail(new Error("OLDER_SAVE_FAILURE"));
    await flushPromises();

    expect(wrapper.find("[data-testid='screenshot-editor']").exists()).toBe(true);
    expect(wrapper.find("[data-testid='screenshot-notice']").exists()).toBe(false);
  });

  it.each(["complete", "save"])("screenshot %s deduplicates repeated actions until its bridge call completes", async action => {
    const wrapper = await editingScreenshot();
    let finish!: () => void;
    const bridge = action === "complete" ? backendMocks.copyImageDataUrl : backendMocks.saveScreenshot;
    if (action === "complete") backendMocks.copyImageDataUrl.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve; }));
    else backendMocks.saveScreenshot.mockImplementationOnce(() => new Promise<string>(resolve => { finish = () => resolve("saved.png"); }));
    const button = wrapper.get(`[data-testid='screenshot-${action}']`);
    await button.trigger("click");
    await button.trigger("click");
    expect(bridge).toHaveBeenCalledTimes(1);
    expect(wrapper.get("[data-testid='screenshot-notice']").text()).toBe(action === "complete" ? "正在复制..." : "正在保存...");
    finish();
    await flushPromises();
    if (action === "complete") expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
    else expect(wrapper.get("[data-testid='screenshot-notice']").text()).toBe("截图已保存");
  });

  it.each(["complete", "save"])("screenshot %s keeps the concrete failure and permits retry", async action => {
    const wrapper = await editingScreenshot();
    if (action === "complete") backendMocks.copyImageDataUrl.mockRejectedValueOnce(new Error("Clipboard is busy"));
    else backendMocks.saveScreenshot.mockRejectedValueOnce(new Error("Save folder is read-only"));
    const button = wrapper.get(`[data-testid='screenshot-${action}']`);
    await button.trigger("click");
    await flushPromises();
    expect(wrapper.get("[data-testid='screenshot-notice']").text()).toBe(action === "complete" ? "Clipboard is busy" : "Save folder is read-only");
    await button.trigger("click");
    await flushPromises();
    expect(action === "complete" ? backendMocks.copyImageDataUrl : backendMocks.saveScreenshot).toHaveBeenCalledTimes(2);
  });

  it("extracts screenshot text into an editable side panel and copies the edited text", async () => {
    let finishExtraction!: () => void;
    backendMocks.extractText.mockImplementationOnce(() => new Promise((resolve) => {
      finishExtraction = () => resolve({ text: "\u622a\u56fe\u91cc\u7684\u6587\u5b57\u53ef\u4ee5\u7f16\u8f91\u548c\u590d\u5236\u3002", blocks: [] });
    }));

    const wrapper = mount(App);
    await flushPromises();

    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,ZmFrZQ==",
      width: 800,
      height: 600,
      originX: 0,
      originY: 0,
      source: "browser",
      mode: "screenshot"
    });
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 520, clientY: 360 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 520, clientY: 360 }));
    await flushPromises();

    await wrapper.find("[data-testid='screenshot-extract-text']").trigger("click");
    await flushPromises();
    const panel = wrapper.find("[data-testid='text-extraction-panel']");
    const textarea = panel.find("textarea");
    expect(panel.exists()).toBe(true);
    expect(panel.find("[data-testid='text-extraction-loading']").exists()).toBe(true);
    expect((textarea.element as HTMLTextAreaElement).disabled).toBe(true);

    finishExtraction();
    await flushPromises();
    expect(panel.find("[data-testid='text-extraction-loading']").exists()).toBe(false);
    expect((textarea.element as HTMLTextAreaElement).disabled).toBe(false);

    expect(backendMocks.extractText).toHaveBeenCalledWith("data:image/png;base64,c2VsZWN0aW9u");
    expect(backendMocks.processImage).not.toHaveBeenCalled();
    expect((textarea.element as HTMLTextAreaElement).value).toBe("\u622a\u56fe\u91cc\u7684\u6587\u5b57\u53ef\u4ee5\u7f16\u8f91\u548c\u590d\u5236\u3002");

    await textarea.setValue("\u7f16\u8f91\u540e\u7684\u8bc6\u522b\u6587\u5b57");
    await panel.find("[data-testid='copy-extracted-text']").trigger("click");
    await flushPromises();

    expect(backendMocks.copyText).toHaveBeenCalledWith("\u7f16\u8f91\u540e\u7684\u8bc6\u522b\u6587\u5b57");
  });

  it("extracts a screenshot table, lets users edit cells, and copies TSV or Markdown", async () => {
    backendMocks.extractText.mockResolvedValueOnce({
      text: "品名 数量 苹果 2 香蕉 3",
      blocks: [
        { text: "品名", x: 0.08, y: 0.08, width: 0.16, height: 0.08 },
        { text: "数量", x: 0.62, y: 0.09, width: 0.12, height: 0.08 },
        { text: "苹果", x: 0.09, y: 0.34, width: 0.14, height: 0.08 },
        { text: "2", x: 0.63, y: 0.35, width: 0.05, height: 0.08 },
        { text: "香蕉", x: 0.08, y: 0.60, width: 0.14, height: 0.08 },
        { text: "3", x: 0.62, y: 0.61, width: 0.05, height: 0.08 },
      ],
    });

    const wrapper = mount(App);
    await flushPromises();

    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,ZmFrZQ==",
      width: 800,
      height: 600,
      originX: 0,
      originY: 0,
      source: "browser",
      mode: "screenshot",
    });
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 520, clientY: 360 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 520, clientY: 360 }));
    await flushPromises();

    await wrapper.find("[data-testid='screenshot-extract-table']").trigger("click");
    await flushPromises();

    const panel = wrapper.find("[data-testid='table-extraction-panel']");
    expect(panel.exists()).toBe(true);
    expect(backendMocks.extractText).toHaveBeenCalledWith("data:image/png;base64,c2VsZWN0aW9u");
    expect(wrapper.find("[data-testid='text-extraction-panel']").exists()).toBe(false);

    await panel.find("[data-testid='table-cell-1-1']").setValue("12");
    await panel.find("[data-testid='copy-table-tsv']").trigger("click");
    await flushPromises();
    expect(backendMocks.copyText).toHaveBeenCalledWith("品名\t数量\n苹果\t12\n香蕉\t3");

    await panel.find("[data-testid='copy-table-markdown']").trigger("click");
    await flushPromises();
    expect(backendMocks.copyText).toHaveBeenLastCalledWith(
      "| 品名 | 数量 |\n| --- | --- |\n| 苹果 | 12 |\n| 香蕉 | 3 |",
    );
  });
  it("keeps the native capture visible beneath the screenshot annotation layer", async () => {
    const wrapper = mount(App);
    await flushPromises();

    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,ZmFrZQ==",
      width: 800,
      height: 600,
      originX: 0,
      originY: 0,
      source: "browser",
      mode: "screenshot"
    });
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 520, clientY: 360 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 520, clientY: 360 }));
    await flushPromises();

    const viewport = wrapper.find("[data-testid='screenshot-viewport']");
    const annotationCanvas = viewport.find("canvas");
    expect(viewport.classes()).not.toContain("bg-white");
    expect(annotationCanvas.classes()).toContain("bg-transparent");
    expect(drawImageMock).toHaveBeenCalledTimes(2);
  });

  it("keeps a live full preview while observing user-driven scrolling", async () => {
    vi.useFakeTimers();
    const wrapper = mount(App);
    await flushPromises();

    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,ZmFrZQ==",
      width: 800,
      height: 600,
      originX: 100,
      originY: 200,
      source: "browser",
      mode: "screenshot"
    });
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 520, clientY: 360 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 520, clientY: 360 }));
    await flushPromises();

    await wrapper.find("[data-testid='screenshot-scroll-down']").trigger("click");
    await flushPromises();

    expect(backendMocks.beginScrollingScreenshot).toHaveBeenCalledWith({
      x: 180,
      y: 270,
      width: 440,
      height: 290
    });
    expect(wrapper.find("[data-testid='manual-scroll-controller']").exists()).toBe(true);
    expect(wrapper.find("[data-testid='manual-scroll-current']").exists()).toBe(true);
    expect(wrapper.get("[data-testid='manual-scroll-current']").classes()).not.toContain("bg-white");
    expect(wrapper.get("[data-testid='manual-scroll-current']").classes()).toContain("outline-2");
    expect(wrapper.find("[data-testid='manual-scroll-preview']").exists()).toBe(true);

    const showCallsBeforePoll = backendMocks.showCaptureWindow.mock.calls.length;
    await vi.advanceTimersByTimeAsync(120);
    await flushPromises();

    expect(backendMocks.stepScrollingScreenshot).toHaveBeenCalledWith();
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledTimes(showCallsBeforePoll);
    expect(wrapper.find("[data-testid='manual-scroll-preview']").text()).toContain("2 帧");
    expect(wrapper.find("img[alt='当前滚动画面']").exists()).toBe(false);
    expect(wrapper.find("img[alt='完整滚动截图预览']").attributes("src")).toContain("cHJldmlldw==");

    await wrapper.find("[data-testid='manual-scroll-complete']").trigger("click");
    await flushPromises();

    expect(backendMocks.finishScrollingScreenshot).toHaveBeenCalledTimes(1);
    expect(backendMocks.copyImageDataUrl).toHaveBeenCalledWith("data:image/png;base64,bG9uZw==");
    expect(wrapper.find("[data-testid='manual-scroll-controller']").exists()).toBe(false);
    expect(wrapper.find("[data-testid='screenshot-editor']").exists()).toBe(false);
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  async function startScrollingCapture() {
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerScreenshot();
    await flushPromises();
    await wrapper.get("section.cursor-crosshair").trigger("mousedown", {button:0,clientX:80,clientY:70});
    window.dispatchEvent(new MouseEvent("mouseup", {button:0,clientX:520,clientY:360}));
    await flushPromises();
    await wrapper.get('[data-testid="screenshot-scroll-down"]').trigger("click");
    await flushPromises();
    return wrapper;
  }

  it("recovers scrolling capture after a temporary frame failure and shows the error beside the preview", async () => {
    vi.useFakeTimers();
    backendMocks.stepScrollingScreenshot.mockRejectedValueOnce(new Error("TEMPORARY_CAPTURE_FAILURE"));
    const wrapper = await startScrollingCapture();
    await vi.advanceTimersByTimeAsync(120);
    await flushPromises();
    expect(wrapper.get('[data-testid="manual-scroll-preview"]').text()).toContain("TEMPORARY_CAPTURE_FAILURE");
    await vi.advanceTimersByTimeAsync(750);
    await flushPromises();
    expect(backendMocks.stepScrollingScreenshot).toHaveBeenCalledTimes(2);
    expect(wrapper.get('[data-testid="manual-scroll-preview"]').text()).not.toContain("TEMPORARY_CAPTURE_FAILURE");
  });

  it("continues observing scrolling while a preview image is still decoding", async () => {
    vi.useFakeTimers();
    const wrapper = await startScrollingCapture();
    vi.stubGlobal("Image", ControlledImage);
    await vi.advanceTimersByTimeAsync(120 + 180);
    await flushPromises();
    expect(backendMocks.stepScrollingScreenshot).toHaveBeenCalledTimes(2);
    expect(wrapper.get("img[alt='完整滚动截图预览']").attributes("src")).toContain("cHJldmlldw==");
  });

  it.each(["finish", "cancel"] as const)("handles the native scrolling %s command while the capture window is unfocused", async action => {
    const wrapper = await startScrollingCapture();
    backendMocks.emit("scroll-capture-command", {action});
    await flushPromises();
    expect(action === "finish" ? backendMocks.finishScrollingScreenshot : backendMocks.cancelScrollingScreenshot).toHaveBeenCalledTimes(1);
    expect(wrapper.find('[data-testid="manual-scroll-controller"]').exists()).toBe(false);
  });

  it("queues a native finish command until scrolling capture has finished starting", async () => {
    let begin!: (value: {frames:number;width:number;height:number}) => void;
    backendMocks.beginScrollingScreenshot.mockImplementationOnce(() => new Promise(resolve => {begin=resolve;}));
    const wrapper = await startScrollingCapture();
    backendMocks.emit("scroll-capture-command", {action:"finish"});
    await flushPromises();
    expect(backendMocks.finishScrollingScreenshot).not.toHaveBeenCalled();
    begin({frames:1,width:440,height:290});
    await flushPromises();
    expect(backendMocks.finishScrollingScreenshot).toHaveBeenCalledTimes(1);
    expect(wrapper.find('[data-testid="manual-scroll-controller"]').exists()).toBe(false);
  });

  it("ignores native commands belonging to an earlier scrolling session", async () => {
    vi.useFakeTimers();
    backendMocks.beginScrollingScreenshot.mockResolvedValueOnce({captureId:12,frames:1,width:440,height:290});
    const wrapper = await startScrollingCapture();
    await vi.advanceTimersByTimeAsync(120);
    await flushPromises();
    backendMocks.emit("scroll-capture-command", {captureId:11,action:"finish"});
    await flushPromises();
    expect(backendMocks.finishScrollingScreenshot).not.toHaveBeenCalled();
    backendMocks.emit("scroll-capture-command", {captureId:12,action:"finish"});
    await flushPromises();
    expect(backendMocks.finishScrollingScreenshot).toHaveBeenCalledTimes(1);
    expect(wrapper.find('[data-testid="manual-scroll-controller"]').exists()).toBe(false);
  });

  it("drops an earlier scrolling session's command queued while a new session is starting", async () => {
    let begin!: (value: import("./services/backend").ManualScrollStatus) => void;
    backendMocks.beginScrollingScreenshot.mockImplementationOnce(() => new Promise(resolve => {begin=resolve;}));
    const wrapper = await startScrollingCapture();
    backendMocks.emit("scroll-capture-command", {captureId:11,action:"cancel"});
    begin({captureId:12,frames:1,width:440,height:290});
    await flushPromises();
    expect(backendMocks.cancelScrollingScreenshot).not.toHaveBeenCalled();
    expect(wrapper.find('[data-testid="manual-scroll-controller"]').exists()).toBe(true);
  });

  it("cancels the manual scrolling session from its floating controller", async () => {
    const wrapper = mount(App);
    await flushPromises();

    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,ZmFrZQ==",
      width: 800,
      height: 600,
      originX: 0,
      originY: 0,
      source: "browser",
      mode: "screenshot"
    });
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 520, clientY: 360 }));
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 520, clientY: 360 }));
    await flushPromises();

    await wrapper.find("[data-testid='screenshot-scroll-down']").trigger("click");
    await flushPromises();
    await wrapper.find("[data-testid='manual-scroll-cancel']").trigger("click");
    await flushPromises();

    expect(backendMocks.cancelScrollingScreenshot).toHaveBeenCalledTimes(1);
    expect(wrapper.find("[data-testid='manual-scroll-controller']").exists()).toBe(false);
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it.each(["success", "failure"] as const)("does not complete or reopen a cancelled scrolling capture after a late finish %s", async outcome => {
    let finish!: (result: Awaited<ReturnType<typeof backendMocks.finishScrollingScreenshot>>) => void;
    let fail!: (error: Error) => void;
    let cancel!: () => void;
    backendMocks.finishScrollingScreenshot.mockImplementationOnce(() => new Promise((resolve, reject) => { finish = resolve; fail = reject; }));
    backendMocks.cancelScrollingScreenshot.mockImplementationOnce(() => new Promise<void>(resolve => { cancel = resolve; }));
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerScreenshot();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    await layer.trigger("mouseup", { button: 0, clientX: 520, clientY: 360 });
    await flushPromises();
    await wrapper.get('[data-testid="screenshot-scroll-down"]').trigger("click");
    await flushPromises();
    await wrapper.get('[data-testid="manual-scroll-complete"]').trigger("click");
    await wrapper.get('[data-testid="manual-scroll-cancel"]').trigger("click");
    const showCalls = backendMocks.showCaptureWindow.mock.calls.length;
    if (outcome === "success") finish({ image: "data:image/png;base64,old", width: 440, height: 870, originX: 0, originY: 0, source: "browser", mode: "screenshot", scrollFrames: 3 });
    else fail(new Error("OLD_SCROLL_FINISH_FAILURE"));
    await flushPromises();
    expect(backendMocks.copyImageDataUrl).not.toHaveBeenCalled();
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledTimes(showCalls);
    expect(wrapper.text()).not.toContain("OLD_SCROLL_FINISH_FAILURE");
    cancel();
    await flushPromises();
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it("does not cancel the next capture when an old scrolling begin finishes after cancellation", async () => {
    let finishBegin!: (result: {frames:number;width:number;height:number}) => void;
    backendMocks.beginScrollingScreenshot.mockImplementationOnce(() => new Promise(resolve => { finishBegin = resolve; }));
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerScreenshot();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { button: 0, clientX: 80, clientY: 70 });
    await layer.trigger("mouseup", { button: 0, clientX: 520, clientY: 360 });
    await flushPromises();
    await wrapper.get('[data-testid="screenshot-scroll-down"]').trigger("click");
    await wrapper.get('[data-testid="manual-scroll-cancel"]').trigger("click");
    await flushPromises();
    await backendMocks.triggerScreenshot();
    await flushPromises();
    finishBegin({frames:1,width:440,height:290});
    await flushPromises();
    expect(backendMocks.cancelScrollingScreenshot).toHaveBeenCalledTimes(1);
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
    expect(backendMocks.copyImageDataUrl).not.toHaveBeenCalled();
  });

  it("ignores an older screenshot that finishes loading after a newer capture", async () => {
    vi.stubGlobal("Image", ControlledImage);
    mount(App);
    await flushPromises();

    const olderPayload = {
      image: "data:image/png;base64,b2xkZXI=",
      width: 800,
      height: 600,
      originX: 0,
      originY: 0,
      source: "desktop"
    };
    const newerPayload = {
      ...olderPayload,
      image: "data:image/png;base64,bmV3ZXI="
    };

    backendMocks.emit("capture-start", olderPayload);
    await flushPromises();
    expect(controlledImages).toHaveLength(1);

    backendMocks.emit("capture-start", newerPayload);
    await flushPromises();

    expect(controlledImages).toHaveLength(2);
    const [olderImage, newerImage] = controlledImages;
    newerImage.resolve();
    await flushPromises();

    expect(drawImageMock).toHaveBeenCalledTimes(1);
    expect(drawImageMock.mock.calls[0]?.[0]).toBe(newerImage);
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledTimes(1);

    olderImage.resolve();
    await flushPromises();

    expect(drawImageMock).toHaveBeenCalledTimes(1);
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledTimes(1);
  });

  it("stops an obsolete image decode immediately when a new capture replaces it", async () => {
    vi.stubGlobal("Image", ControlledImage);
    mount(App);
    await flushPromises();
    backendMocks.emit("capture-start", {image:"data:image/png;base64,old",width:800,height:600});
    await flushPromises();
    const oldImage = controlledImages[0]!;
    backendMocks.emit("capture-start", {image:"data:image/png;base64,new",width:800,height:600});
    await flushPromises();
    expect(oldImage.onload).toBeNull();
    expect(oldImage.source).toBe("");
  });

  it("releases the decoded image after drawing and the frozen canvas after closing", async () => {
    vi.stubGlobal("Image", ControlledImage);
    const wrapper = mount(App);
    await flushPromises();
    backendMocks.emit("capture-start", {image:"data:image/png;base64,frame",width:800,height:600});
    await flushPromises();
    const image = controlledImages[0]!;
    image.resolve();
    await flushPromises();
    expect(image.source).toBe("");
    const canvas = wrapper.get<HTMLCanvasElement>("canvas").element;
    expect(canvas.width * canvas.height).toBeGreaterThan(0);
    window.dispatchEvent(new KeyboardEvent("keydown", {key:"Escape"}));
    await flushPromises();
    expect(canvas.width * canvas.height).toBe(0);
  });

  it.each([false, true])("keeps the frozen frame until native hide returns (new capture=%s)", async replace => {
    let finishHide!: () => void;
    backendMocks.hideWindow.mockImplementationOnce(() => new Promise<void>(resolve => {finishHide=resolve;}));
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    const canvas = wrapper.get<HTMLCanvasElement>("canvas").element;
    window.dispatchEvent(new KeyboardEvent("keydown", {key:"Escape"}));
    await flushPromises();
    expect(canvas.width * canvas.height).toBeGreaterThan(0);
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
    if (replace) {
      backendMocks.emit("capture-start", {image:"data:image/png;base64,new",width:800,height:600});
      await flushPromises();
    }
    finishHide();
    await flushPromises();
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(replace);
    expect(canvas.width * canvas.height > 0).toBe(replace);
  });

  function captureBounds(width: number, height: number) {
    vi.mocked(HTMLElement.prototype.getBoundingClientRect).mockReturnValue({
      x: 0, y: 0, left: 0, top: 0, right: width, bottom: height, width, height, toJSON: () => ({})
    } as DOMRect);
  }

  it("keeps the original pixels for translation, resizing and image copy at fractional DPI", async () => {
    vi.stubGlobal("Image", class extends MockImage { naturalWidth = 2256; naturalHeight = 1504; });
    captureBounds(1289, 859);
    const wrapper = mount(App);
    await flushPromises();
    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,test", captureId: 17, width: 2256, height: 1504, originX: -2256, originY: -424,
      displays: [{ x: 0, y: 0, width: 1289, height: 859, scale: 1.75 }], source: "wails", mode: "translate"
    });
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 1289, clientY: 859 });
    await layer.trigger("mousemove", { clientX: 201, clientY: 120 });
    expect(wrapper.get('[data-testid="selection-size"]').text()).toBe("1904 × 1294");
    await layer.trigger("mouseup", { clientX: 201, clientY: 120 });
    await flushPromises();
    const region = { captureId: 17, x: 352, y: 210, width: 1904, height: 1294 };
    expect(backendMocks.translateRegion).toHaveBeenCalledExactlyOnceWith(region, "to-zh", 1);
    backendMocks.emit("ocr-result", { generation: 1, text: "Test", blocks: [{ text: "Test", x: .1, y: .1, width: .3, height: .1 }] });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] 译文" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    captureBounds(1128, 752);
    window.dispatchEvent(new Event("resize"));
    await flushPromises();
    const style = wrapper.get('[data-testid="result-panel"]').attributes("style");
    expect(stylePx(style, "left")).toBe(176);
    expect(stylePx(style, "top")).toBe(105);
    expect(stylePx(style, "width")).toBe(952);
    expect(stylePx(style, "height")).toBe(647);
    drawImageMock.mockClear();
    await wrapper.get("button[aria-label='Copy translated screenshot']").trigger("click");
    await flushPromises();
    expect(drawImageMock).toHaveBeenCalledWith(expect.anything(), 352, 210, 1904, 1294, 0, 0, 1904, 1294);
  });

  it("moves the drag anchor with the frozen frame and keeps the capture ID through a retry", async () => {
    const wrapper = mount(App);
    await flushPromises();
    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,test", width: 800, height: 600, captureId: 19, source: "wails", mode: "translate"
    });
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 80, clientY: 70 });
    captureBounds(400, 300);
    window.dispatchEvent(new Event("resize"));
    await layer.trigger("mouseup", { clientX: 260, clientY: 180 });
    await flushPromises();
    const region = { captureId: 19, x: 80, y: 70, width: 440, height: 290 };
    expect(backendMocks.translateRegion).toHaveBeenCalledExactlyOnceWith(region, "to-zh", 1);
    backendMocks.emit("translation-token", { generation: 1, token: "译文" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    captureBounds(800, 600);
    window.dispatchEvent(new Event("resize"));
    await flushPromises();
    await wrapper.get("button[aria-label='Reverse translation direction']").trigger("click");
    await flushPromises();
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(region, "to-en", 2);
  });

  it("keeps the edited crop and negative desktop origin when the viewport changes", async () => {
    const wrapper = mount(App);
    await flushPromises();
    backendMocks.emit("capture-start", {
      image: "data:image/png;base64,test", width: 800, height: 600, captureId: 22, originX: -800, originY: -300,
      source: "wails", mode: "screenshot"
    });
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 80, clientY: 70 });
    await layer.trigger("mouseup", { clientX: 520, clientY: 360 });
    await flushPromises();
    const canvas = wrapper.get<HTMLCanvasElement>('[data-testid="screenshot-viewport"] canvas').element;
    captureBounds(400, 300);
    window.dispatchEvent(new Event("resize"));
    await flushPromises();
    expect(stylePx(wrapper.get('[data-testid="screenshot-viewport"]').attributes("style"), "width")).toBe(220);
    expect(canvas.width).toBe(440);
    await wrapper.get('[data-testid="screenshot-scroll-down"]').trigger("click");
    expect(backendMocks.beginScrollingScreenshot).toHaveBeenCalledWith({ captureId: 22, x: -720, y: -230, width: 440, height: 290 });
  });

  it("keeps drawing when the pointer leaves the capture surface and shows the clamped size", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 100, clientY: 100 });
    window.dispatchEvent(new MouseEvent("mousemove", { clientX: 920, clientY: 760 }));
    await flushPromises();

    expect(wrapper.find("[data-testid='selection-size']").text()).toBe("700 × 500");

    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 920, clientY: 760 }));
    await flushPromises();

    expect(backendMocks.translateRegion).toHaveBeenCalledTimes(1);
  });

  it("recovers from a captured image that fails to decode", async () => {
    vi.stubGlobal("Image", ControlledImage);
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();

    controlledImages[0]!.onerror?.();
    await flushPromises();

    expect(wrapper.get("[data-testid='result-error']").text()).toContain("Failed to load captured image");
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(false);
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledTimes(1);

    await backendMocks.triggerCapture();
    await flushPromises();
    controlledImages[1]!.resolve();
    await flushPromises();
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
    expect(wrapper.find("[data-testid='result-error']").exists()).toBe(false);
  });

  it("ignores an older captured image that fails after a newer capture is ready", async () => {
    vi.stubGlobal("Image", ControlledImage);
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    controlledImages[1]!.resolve();
    await flushPromises();

    controlledImages[0]!.onerror?.();
    await flushPromises();

    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
    expect(wrapper.find("[data-testid='result-error']").exists()).toBe(false);
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledTimes(1);
  });

  it.each(["cancel", "new capture"])("ignores a late selection submission failure after %s", async action => {
    let rejectTranslation!: (error: Error) => void;
    backendMocks.translateRegion.mockImplementationOnce(() => new Promise((_resolve, reject) => {
      rejectTranslation = reject;
    }));
    const wrapper = mount(App);
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { button: 0, clientX: 80, clientY: 80 });
    await layer.trigger("mouseup", { button: 0, clientX: 460, clientY: 300 });
    await flushPromises();

    if (action === "cancel") window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    else await backendMocks.triggerCapture();
    await flushPromises();
    rejectTranslation(new Error("STALE_SELECTION_FAILURE"));
    await flushPromises();

    expect(wrapper.find("[data-testid='result-error']").exists()).toBe(false);
    expect(wrapper.text()).not.toContain("STALE_SELECTION_FAILURE");
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(action === "new capture");
    expect(wrapper.find("button[aria-label='Capture']").exists()).toBe(action === "cancel");
  });

  it("shows OCR feedback immediately when submitting a selection", async () => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();

    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { button: 0, clientX: 100, clientY: 100 });
    window.dispatchEvent(new MouseEvent("mouseup", { button: 0, clientX: 620, clientY: 420 }));
    await flushPromises();

    expect(wrapper.find("[data-testid='result-panel']").text()).toContain("识别文字中...");
    expect(wrapper.get("[data-testid='result-actions']").classes()).toContain("flex-wrap");
    expect(backendMocks.translateRegion).toHaveBeenCalledTimes(1);

    const resultPanel = wrapper.find("[data-testid='result-panel']");
    expect(resultPanel.classes()).not.toContain("backdrop-blur-[2px]");
    expect(resultPanel.classes()).not.toContain("bg-white/92");
  });

  it.each(["ctrlKey", "metaKey"])("saves settings with %s+S through the form", async modifier => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    await wrapper.get("[data-testid='api-key-input']").setValue("keyboard-test-key");

    const shortcut = new KeyboardEvent("keydown", { key: "s", [modifier]: true, cancelable: true });
    window.dispatchEvent(shortcut);
    await flushPromises();

    expect(shortcut.defaultPrevented).toBe(true);
    expect(backendMocks.saveConfig).toHaveBeenCalledWith(expect.objectContaining({ apiKey: "keyboard-test-key" }), false);
    expect(wrapper.find("form").exists()).toBe(false);
  });

  it("does not submit settings with the save shortcut while recording a hotkey", async () => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    await wrapper.get("[data-testid='settings-tab-capture']").trigger("click");
    await wrapper.get("button[title='Record shortcut']").trigger("click");

    window.dispatchEvent(new KeyboardEvent("keydown", { key: "s", ctrlKey: true, cancelable: true }));
    await flushPromises();

    expect(backendMocks.saveConfig).not.toHaveBeenCalled();
    expect(wrapper.find("form").exists()).toBe(true);
  });

  it("ignores repeated save shortcuts while settings are saving", async () => {
    let finishSave!: () => void;
    backendMocks.saveConfig.mockImplementationOnce(() => new Promise(resolve => { finishSave = resolve; }));
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    window.dispatchEvent(new KeyboardEvent("keydown", { key: "s", ctrlKey: true, cancelable: true }));
    await flushPromises();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "s", ctrlKey: true, cancelable: true }));
    await flushPromises();
    expect(backendMocks.saveConfig).toHaveBeenCalledTimes(1);
    finishSave();
    await flushPromises();
  });

  it.each([
    ["translate", "拖动选择区域，松手即翻译"],
    ["screenshot", "拖动选择区域，松手即编辑"],
    ["reply", "拖动选择区域，松手即生成回复"]
  ])("shows the immediate action hint for %s capture", async (mode, hint) => {
    const wrapper = mount(App);
    await flushPromises();
    backendMocks.emit("capture-start", { image: "data:image/png;base64,ZmFrZQ==", width: 800, height: 600, source: "browser", mode });
    await flushPromises();

    expect(wrapper.get("[data-testid='capture-hint']").text()).toContain(hint);
    await wrapper.get("section.cursor-crosshair").trigger("mousedown", { button: 0, clientX: 80, clientY: 80 });
    expect(wrapper.find("[data-testid='capture-hint']").exists()).toBe(false);
  });

  it("ignores translation events from the previous capture after a new selection starts", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    let captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    await backendMocks.triggerCapture();
    await flushPromises();
    captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 40, clientY: 40 });
    await captureLayer.trigger("mousemove", { clientX: 240, clientY: 120 });
    await captureLayer.trigger("mouseup", { clientX: 240, clientY: 120 });
    await flushPromises();

    expect(backendMocks.translateRegion.mock.calls[0]?.[2]).toBe(1);
    expect(backendMocks.translateRegion.mock.calls[1]?.[2]).toBe(2);

    backendMocks.emit("translation-token", { generation: 1, token: "STALE_RESULT" });
    backendMocks.emit("translation-token", { generation: 2, token: "CURRENT_RESULT" });
    backendMocks.emit("translation-done", { generation: 2 });
    await flushPromises();

    expect(wrapper.text()).not.toContain("STALE_RESULT");
    expect(wrapper.text()).toContain("CURRENT_RESULT");
  });

  it("hides the desktop settings window when closed from the title action", async () => {
    backendMocks.isDesktop = true;
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    expect(wrapper.find("form").exists()).toBe(true);

    await wrapper.find("button[aria-label='Close']").trigger("click");
    await flushPromises();

    expect(wrapper.find("form").exists()).toBe(false);
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it("minimizes settings without closing the form or losing unsaved edits", async () => {
    backendMocks.isDesktop = true;
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    const keyInput = wrapper.find("[data-testid='api-key-input']");
    await keyInput.setValue("unsaved-test-key");
    const minimizeButton = wrapper.get("[data-testid='settings-minimize']");
    expect(minimizeButton.attributes("title")).toBe("最小化到任务栏");
    expect(minimizeButton.attributes("style")).toContain("--wails-draggable: no-drag");
    expect(minimizeButton.element.nextElementSibling?.getAttribute("aria-label")).toBe("Close");

    await minimizeButton.trigger("click");
    await flushPromises();

    expect(backendMocks.minimizeWindow).toHaveBeenCalledTimes(1);
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    expect(wrapper.find("[data-testid='settings-shell']").exists()).toBe(true);
    expect((keyInput.element as HTMLInputElement).value).toBe("unsaved-test-key");

    await wrapper.find("[data-testid='locale-en']").trigger("click");
    expect(minimizeButton.attributes("aria-label")).toBe("Minimize to taskbar");
  });

  it("renders settings as a single-window shell with grouped content and fixed actions", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    expect(wrapper.find("[data-testid='settings-shell']").exists()).toBe(true);
    expect(wrapper.find("[data-testid='settings-scroll']").exists()).toBe(true);
    expect(wrapper.findAll("[data-testid='settings-section']")).toHaveLength(3);
    expect(wrapper.find("[data-testid='settings-footer']").exists()).toBe(true);
  });

  it("shows one category at a time and keeps navigation outside the scroll area", async () => {
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    expect(wrapper.findAll('[role="tab"]')).toHaveLength(6);
    expect(wrapper.findAll('[role="tabpanel"]').filter(panel => panel.isVisible())).toHaveLength(1);
    expect(wrapper.get('#settings-panel-ai').isVisible()).toBe(true);
    const scroll = wrapper.get('[data-testid="settings-scroll"]').element as HTMLElement;
    expect(scroll.contains(wrapper.get('[data-testid="settings-navigation"]').element)).toBe(false);
    scroll.scrollTop = 450;
    await wrapper.get('[data-testid="settings-tab-experiments"]').trigger('click');
    expect(scroll.scrollTop).toBe(0);
    expect(wrapper.get('#settings-panel-ai').isVisible()).toBe(false);
    expect(wrapper.get('#settings-panel-experiments').isVisible()).toBe(true);
    expect(wrapper.get('[data-testid="feature-shareCards"]').isVisible()).toBe(true);
    expect(wrapper.get('[data-testid="feature-pin"]').isVisible()).toBe(false);
    expect(wrapper.findAll('[role="tabpanel"]').filter(panel => panel.isVisible())).toHaveLength(1);
  });

  it("reveals an invalid field in another category instead of silently blocking save", async () => {
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    const baseURL = wrapper.get('#settings-panel-ai input[type="url"]');
    await baseURL.setValue('invalid-url');
    await wrapper.get('[data-testid="settings-tab-experiments"]').trigger('click');
    await wrapper.get('form').trigger('submit');
    await flushPromises();
    expect(wrapper.get('#settings-panel-ai').isVisible()).toBe(true);
    expect(document.activeElement).toBe(baseURL.element);
    expect(backendMocks.saveConfig).not.toHaveBeenCalled();
  });

  it("switches the settings theme and keeps the API key masked without a reveal control", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    const themeToggle = wrapper.find("[data-testid='theme-toggle']");
    expect(wrapper.find("main").classes()).not.toContain("dark");
    expect(themeToggle.attributes("aria-pressed")).toBe("false");
    expect(wrapper.find("[data-testid='api-key-input']").attributes("type")).toBe("password");
    expect(wrapper.find("button[aria-label='Show API key']").exists()).toBe(false);

    await themeToggle.trigger("click");

    expect(wrapper.find("main").classes()).toContain("dark");
    expect(themeToggle.attributes("aria-pressed")).toBe("true");
    expect(themeToggle.attributes("aria-label")).toBe("\u5207\u6362\u4e3a\u6d45\u8272\u4e3b\u9898");
  });

  it("opens settings in Chinese and can switch the page to English", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    expect(wrapper.text()).toContain("设置");
    expect(wrapper.text()).toContain("AI 服务");
    expect(wrapper.text()).toContain("保存更改");

    await wrapper.find("[data-testid='locale-en']").trigger("click");
    await flushPromises();

    expect(wrapper.text()).toContain("Settings");
    expect(wrapper.text()).toContain("AI service");
    expect(wrapper.text()).toContain("Save changes");
  });

  it("uses a native Wails drag region for the settings title bar", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    expect(wrapper.find("[data-testid='settings-drag-region']").attributes("style")).toContain(
      "--wails-draggable: drag"
    );
    expect(wrapper.find("[data-testid='locale-en']").attributes("style")).toContain(
      "--wails-draggable: no-drag"
    );
  });

  it("treats a null desktop history payload as an empty list", async () => {
    backendMocks.getHistory.mockResolvedValueOnce(null as never);
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Settings']").trigger("click");
    await flushPromises();

    expect(wrapper.find("[data-testid='settings-shell']").exists()).toBe(true);
    await wrapper.get('[data-testid="settings-tab-library"]').trigger("click");
    await flushPromises();
    expect(wrapper.text()).toContain("\u6682\u65e0\u7ffb\u8bd1\u8bb0\u5f55\u3002");
  });

  it("handles a settings event while the initial config is still loading", async () => {
    let resolveConfig!: (config: typeof backendMocks.defaultConfig) => void;
    backendMocks.loadConfig.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveConfig = resolve;
        })
    );

    const wrapper = mount(App);
    await vi.waitFor(() => expect(backendMocks.loadConfig).toHaveBeenCalledTimes(1));
    backendMocks.emit("settings-open", {});
    resolveConfig({ ...backendMocks.defaultConfig });
    await flushPromises();

    expect(wrapper.find("[data-testid='settings-shell']").exists()).toBe(true);
  });

  it("shows the desktop settings window only after the settings shell renders", async () => {
    backendMocks.isDesktop = true;
    const wrapper = mount(App);
    await flushPromises();

    let settingsRenderedWhenShown = false;
    backendMocks.showSettingsWindow.mockImplementationOnce(async () => {
      settingsRenderedWhenShown = wrapper.find("[data-testid='settings-shell']").exists();
    });

    backendMocks.emit("settings-open", {});
    await flushPromises();

    expect(backendMocks.showSettingsWindow).toHaveBeenCalledTimes(1);
    expect(settingsRenderedWhenShown).toBe(true);
  });

  it("shows a translating placeholder while waiting for the first streamed token", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    backendMocks.emit("translation-start", { generation: 1 });
    await flushPromises();

    const progress = wrapper.find("[data-testid='translation-progress']");
    const card = wrapper.find("[data-testid='translation-progress-card']");
    expect(progress.text()).toContain("翻译中...");
    expect(progress.classes()).toEqual(expect.arrayContaining(["absolute", "inset-0", "items-center", "justify-center"]));
    expect(card.classes()).toEqual(expect.arrayContaining(["flex", "items-center", "gap-2.5"]));
  });

  it("expands dense plain translations while preserving a readable font size", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 260, clientY: 74 });
    await captureLayer.trigger("mouseup", { clientX: 260, clientY: 74 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "\u8fd9\u662f\u4e00\u4e2a\u5185\u5bb9\u8f83\u5bc6\u96c6\u7684\u7ffb\u8bd1\u7ed3\u679c\uff0c\u9700\u8981\u6839\u636e\u9009\u533a\u5bbd\u5ea6\u548c\u9ad8\u5ea6\u81ea\u52a8\u8c03\u6574\u5b57\u53f7\uff0c\u4fdd\u8bc1\u8bd1\u6587\u90fd\u80fd\u5728\u533a\u57df\u5185\u5b8c\u6574\u663e\u793a\u3002" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const result = wrapper.find("[data-testid='translation-result']");
    const fontSize = stylePx(result.attributes("style"), "font-size");
    expect(fontSize).toBe(16);
    expect(stylePx(wrapper.get('[data-testid="result-panel"]').attributes("style"), "height")).toBeGreaterThan(54);
    expect(result.classes()).toContain("overflow-y-auto");
  });

  it("shows the first translated fragment immediately and batches the rest per frame", async () => {
    const frames: FrameRequestCallback[] = [];
    const requestFrame = vi.fn((callback: FrameRequestCallback) => {
      frames.push(callback);
      return frames.length;
    });
    vi.stubGlobal("requestAnimationFrame", requestFrame);
    vi.stubGlobal("cancelAnimationFrame", vi.fn());

    const wrapper = mount(App);
    await flushPromises();
    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 420, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 420, clientY: 80 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "[1] 流式" });
    backendMocks.emit("translation-token", { generation: 1, token: "翻译" });
    await flushPromises();

    expect(requestFrame).toHaveBeenCalledTimes(1);
    expect(wrapper.text()).toContain("流式");
    expect(wrapper.text()).not.toContain("流式翻译");

    frames.shift()?.(16);
    await flushPromises();
    expect(wrapper.text()).toContain("流式翻译");
  });

  it("expands a thin result selection for a long translation error", async () => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 80, clientY: 70 });
    await captureLayer.trigger("mousemove", { clientX: 500, clientY: 102 });
    await captureLayer.trigger("mouseup", { clientX: 500, clientY: 102 });
    await flushPromises();

    backendMocks.emit("ocr-result", {
      generation: 1,
      blocks: [{ text: "Every key authenticates requests to the gateway", x: 0, y: 0, width: 0.96, height: 0.7 }]
    });
    backendMocks.emit("workflow-error", {
      generation: 1,
      stage: "translation",
      message: 'Post "https://litellm.example/v1/chat/completions": EOF'
    });
    await flushPromises();

    const resultPanel = wrapper.find("[data-testid='result-panel']");
    expect(stylePx(resultPanel.attributes("style"), "height")).toBeGreaterThanOrEqual(112);
    expect(wrapper.find("[data-testid='result-error']").classes()).toContain("break-words");
  });

  it("does not show a full-screen mask before the user starts drawing", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();

    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
    expect(wrapper.html()).not.toContain("bg-slate-950/20");
  });

  it("anchors the result panel to the selected region", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 120, clientY: 140 });
    await captureLayer.trigger("mousemove", { clientX: 380, clientY: 220 });
    await captureLayer.trigger("mouseup", { clientX: 380, clientY: 220 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "\u6d4b\u8bd5" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const resultPanel = wrapper.find("section.z-20");
    expect(resultPanel.attributes("style")).toContain("left: 120px");
    expect(resultPanel.attributes("style")).toContain("top: 140px");
    expect(resultPanel.attributes("style")).toContain("width: 260px");
    expect(resultPanel.attributes("style")).toContain("min-height: 80px");
  });

  it("fits complete short labels as their indexed translations stream", async () => {
    const frames: FrameRequestCallback[] = [];
    let frameID = 0;
    vi.stubGlobal("requestAnimationFrame", vi.fn((callback: FrameRequestCallback) => { frames.push(callback); return ++frameID; }));
    vi.stubGlobal("cancelAnimationFrame", vi.fn());
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 14, clientY: 20 });
    await layer.trigger("mouseup", { clientX: 603, clientY: 527 });
    await flushPromises();
    const box = (text: string, x: number, y: number, width: number, height: number) => ({
      text, x: x / 589, y: y / 507, width: width / 589, height: height / 507,
    });
    backendMocks.emit("ocr-result", { generation: 1, blocks: [
      box("Hi 聪,", 25, 31, 43, 23),
      box("The rankings order every model by tokens sent through the API.", 27, 139, 513, 20),
      box("Pick one near the top for the work you have in mind.", 26, 163, 517, 20),
      box("NEXT", 27, 366, 33, 16),
    ] });
    backendMocks.emit("translation-token", { generation: 1, token: "[" });
    backendMocks.emit("translation-token", { generation: 1, token: "1]" });
    await flushPromises();
    expect(wrapper.find("[data-testid='translation-progress']").exists()).toBe(true);
    expect(wrapper.findAll("[data-testid='ocr-block']")).toHaveLength(0);
    backendMocks.emit("translation-token", { generation: 1, token: " 嗨，" });
    await flushPromises();
    expect(wrapper.get("[data-testid='ocr-block']").text()).toBe("嗨，");

    backendMocks.emit("translation-token", { generation: 1, token: "聪，\n[4] 下一" });
    frames.shift()?.(32);
    await flushPromises();
    expect(wrapper.findAll("[data-testid='ocr-block']").map(label => label.text())).toEqual(["嗨，聪，", "下一"]);

    backendMocks.emit("translation-token", { generation: 1, token: "步" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    const labels = wrapper.findAll("[data-testid='ocr-block']");
    expect(labels.map(label => label.text())).toEqual(["嗨，聪，", "下一步"]);
    expect(labels.every(label => label.attributes("title") === undefined)).toBe(true);
    expect(stylePx(labels[0]!.attributes("style"), "left")).toBe(25);
    expect(stylePx(labels[1]!.attributes("style"), "width")).toBe(33);
  });

  it("keeps repaired region translations in source order for full text and copy", async () => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 14, clientY: 20 });
    await layer.trigger("mouseup", { clientX: 314, clientY: 180 });
    await flushPromises();
    backendMocks.emit("ocr-result", { generation: 1, blocks: [
      { text: "The first paragraph stays in its original place.", x: 0, y: 0.1, width: 0.2, height: 0.1 },
      { text: "The second paragraph stays in its original place.", x: 0, y: 0.4, width: 0.2, height: 0.1 },
      { text: "The third paragraph stays in its original place.", x: 0, y: 0.7, width: 0.2, height: 0.1 },
    ] });
    const third = "第三行这是需要完整显示的较长译文";
    backendMocks.emit("translation-token", { generation: 1, token: "[1] 第一行旧稿\n[3] " + third });
    backendMocks.emit("translation-token", { generation: 1, token: "\n[2] 第二行\n[1] 第一行已修正\n[99] 超出选区的多余内容" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    const expected = "第一行已修正\n第二行\n" + third;
    await wrapper.get("button[aria-label='Show full translation']").trigger("click");
    expect(wrapper.get("aside .whitespace-pre-wrap").text()).toBe(expected);
    await wrapper.get("button[aria-label='Copy translated text']").trigger("click");
    await flushPromises();
    expect(backendMocks.copyText).toHaveBeenCalledWith(expected);
  });

  it("renders translated OCR blocks at their original positions", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 148, clientY: 26 });
    await captureLayer.trigger("mousemove", { clientX: 600, clientY: 78 });
    await captureLayer.trigger("mouseup", { clientX: 600, clientY: 78 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        { text: "Neutral", x: 0.16, y: 0.2, width: 0.15, height: 0.36 },
        { text: "Negative", x: 0.39, y: 0.2, width: 0.17, height: 0.36 },
        { text: "Positive", x: 0.62, y: 0.2, width: 0.18, height: 0.36 }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "\u4e2d\u6027\n\u8d1f\u9762\n\u6b63\u9762" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const labels = wrapper.findAll("[data-testid='ocr-block']");
    const resultPanel = wrapper.find("section.z-20");
    expect(resultPanel.classes()).toContain("ring-1");
    expect(resultPanel.classes()).not.toContain("border-2");
    expect(labels).toHaveLength(3);
    expect(labels[0].text()).toBe("\u4e2d\u6027");
    expect(labels[1].text()).toBe("\u8d1f\u9762");
    expect(labels[2].text()).toBe("\u6b63\u9762");
    expect(labels[2].attributes("style")).toContain("left: 280px");
    expect(labels[2].attributes("style")).toContain("top: 10px");
    expect(labels[2].attributes("style")).toContain("width: 81px");
    expect(labels[2].attributes("style")).toContain("height: 19px");
    expect(labels[2].attributes("style")).toContain("font-size: 14px");
    expect(labels[2].attributes("style")).toContain("font-weight: 400");
    expect(labels[2].attributes("style")).toContain("color: rgb(248, 250, 252)");
    // Browsers serialize opaque rgba(...,1) as rgb(...); match either form.
    expect(labels[2].attributes("style")).toMatch(/background-color: rgba?\(19,\s*25,\s*39/);
    expect(labels[2].attributes("style")).toContain("box-shadow: none");
    expect(wrapper.find("button[aria-label='Copy translated screenshot']").exists()).toBe(true);
  });

	it("keeps dense navigation translations on the source row", async () => {
		const wrapper = mount(App);
		await flushPromises();

		await wrapper.find("button[aria-label='Capture']").trigger("click");
		await flushPromises();
		const captureLayer = wrapper.find("section.cursor-crosshair");
		await captureLayer.trigger("mousedown", { clientX: 20, clientY: 80 });
		await captureLayer.trigger("mousemove", { clientX: 780, clientY: 480 });
		await captureLayer.trigger("mouseup", { clientX: 780, clientY: 480 });
		await flushPromises();

		backendMocks.emit("ocr-result", {
			generation: 1,
			blocks: [
				{ text: "All Models", x: 0.01, y: 0.04, width: 0.08, height: 0.08 },
				{ text: "Add Model", x: 0.11, y: 0.04, width: 0.08, height: 0.08 },
				{ text: "LLM Credentials", x: 0.21, y: 0.04, width: 0.13, height: 0.08 },
				{ text: "Health Status", x: 0.36, y: 0.04, width: 0.11, height: 0.08 },
				{ text: "Model Retry Settings", x: 0.49, y: 0.04, width: 0.16, height: 0.08 },
				{
					text: "To access these models: Create a Virtual Key without selecting a team on the Virtual Keys page",
					x: 0.02,
					y: 0.58,
					width: 0.78,
					height: 0.12
				}
			]
		});
		backendMocks.emit("translation-token", {
			generation: 1,
			token: "[1] 所有模型\n[2] 添加模型\n[3] 大语言模型凭证\n[4] 健康状态\n[5] 模型重试设置\n[6] 要访问这些模型，请在虚拟密钥页面创建一个未选择团队的虚拟密钥"
		});
		backendMocks.emit("translation-done", { generation: 1 });
		await flushPromises();

		const labels = wrapper.findAll("[data-testid='ocr-block']");
		expect(labels).toHaveLength(5);
		expect(wrapper.findAll("[data-testid='translation-line']")).toHaveLength(1);
		const firstRowTops = labels.slice(0, 5).map((label) => stylePx(label.attributes("style"), "top"));
		expect(new Set(firstRowTops)).toEqual(new Set([16]));
	});

	it("keeps a login form translation inside each source text box", async () => {
		const wrapper = mount(App);
		await flushPromises();

		await wrapper.find("button[aria-label='Capture']").trigger("click");
		await flushPromises();
		const captureLayer = wrapper.find("section.cursor-crosshair");
		await captureLayer.trigger("mousedown", { clientX: 8, clientY: 8 });
		await captureLayer.trigger("mousemove", { clientX: 792, clientY: 592 });
		await captureLayer.trigger("mouseup", { clientX: 792, clientY: 592 });
		await flushPromises();

		backendMocks.emit("ocr-result", {
			generation: 1,
			blocks: [
				{ text: "LiteLLM", x: 0.38, y: 0.09, width: 0.12, height: 0.05 },
				{ text: "Login", x: 0.41, y: 0.17, width: 0.07, height: 0.04 },
				{ text: "Access your LiteLLM Admin UI.", x: 0.36, y: 0.23, width: 0.2, height: 0.03 },
				{ text: "Default Credentials", x: 0.3, y: 0.31, width: 0.15, height: 0.04 },
				{
					text: "By default, Username is admin and Password is your set LiteLLM Proxy MASTER_KEY",
					x: 0.3,
					y: 0.37,
					width: 0.34,
					height: 0.07
				},
				{
					text: "Need to setup UI credentials or SSO? Check the documentation.",
					x: 0.3,
					y: 0.48,
					width: 0.3,
					height: 0.06
				},
				{ text: "Username", x: 0.25, y: 0.58, width: 0.08, height: 0.03 },
				{ text: "admin", x: 0.26, y: 0.63, width: 0.06, height: 0.03 },
				{ text: "Password", x: 0.25, y: 0.7, width: 0.08, height: 0.03 },
				{ text: "Login", x: 0.42, y: 0.8, width: 0.05, height: 0.04 },
				{ text: "Login with SSO", x: 0.38, y: 0.89, width: 0.13, height: 0.04 }
			]
		});
		backendMocks.emit("translation-token", {
			generation: 1,
			token: "[1] [1] 2 LiteLLM\n[2] 登录\n[3] 访问您的 LiteLLM 管理界面。\n[4] 默认凭据\n[5] 默认情况下，用户名为 admin，密码为您设置的 LiteLLM Proxy MASTER_KEY\n[6] 需要设置界面凭据或 SSO？请查看文档。\n[7] 用户名\n[8] admin\n[9] 密码\n[10] 登录\n[11] 使用 SSO 登录"
		});
		backendMocks.emit("translation-done", { generation: 1 });
		await flushPromises();

		const labels = wrapper.findAll("[data-testid='ocr-block']");
		expect(wrapper.findAll("[data-testid='translation-line']")).toHaveLength(3);
		expect(wrapper.findAll("[data-testid='translation-cover']")).toHaveLength(0);
		expect(labels.map((label) => label.text())).not.toContain("[1] 2 LiteLLM");
		expect(labels.find((label) => label.text() === "登录")?.attributes("style")).toContain("width: 55px");
	});

  it("renders only trusted translated OCR replacements and drops leaked delimiters", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 120, clientY: 40 });
    await captureLayer.trigger("mousemove", { clientX: 720, clientY: 360 });
    await captureLayer.trigger("mouseup", { clientX: 720, clientY: 360 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        { text: "Top 10 Model Popularity", x: 0.35, y: 0.08, width: 0.3, height: 0.08 },
        { text: "30", x: 0.92, y: 0.88, width: 0.04, height: 0.06 },
        { text: "Neutral", x: 0.55, y: 0.9, width: 0.1, height: 0.06 },
        { text: "Negative", x: 0.68, y: 0.9, width: 0.12, height: 0.06 },
        { text: "Positive", x: 0.82, y: 0.9, width: 0.11, height: 0.06 }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "OCR_TEXT_BEGIN\n[1] \u5341\u5927\u70ed\u95e8\u6a21\u578b\n[2] 30\n[3] \u4e2d\u6027\n[4] \u8d1f\u9762\n[5] \u6b63\u9762\nOCR_TEXT_END" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const labels = wrapper.findAll("[data-testid='ocr-block'], [data-testid='translation-line']");
    expect(labels.map((label) => label.text())).toEqual([
      "\u5341\u5927\u70ed\u95e8\u6a21\u578b",
      "\u4e2d\u6027",
      "\u8d1f\u9762",
      "\u6b63\u9762"
    ]);
    expect(wrapper.text()).not.toContain("OCR_TEXT_BEGIN");
    expect(wrapper.text()).not.toContain("OCR_TEXT_END");
    expect(labels.some((label) => label.text() === "30")).toBe(false);
    expect(labels[0].attributes("style")).toContain("white-space: pre");
    expect(labels[0].attributes("style")).toContain("overflow: hidden");
    expect(labels[0].attributes("style")).toContain("box-shadow: none");
  });

  it("renders prose OCR translations from each original text line position", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "State of the Art of Coding Models",
          x: 0.24,
          y: 0,
          width: 0.52,
          height: 0.12
        },
        {
          text: "The space of AI-assisted coding is evolving rapidly.",
          x: 0,
          y: 0.15,
          width: 0.86,
          height: 0.08
        },
        {
          text: "Each day, the pipeline",
          x: 0,
          y: 0.34,
          width: 0.32,
          height: 0.09
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] \u7f16\u7801\u6a21\u578b\u6280\u672f\u73b0\u72b6\n[2] AI \u8f85\u52a9\u7f16\u7801\u7684\u9886\u57df\u6b63\u5728\u8fc5\u901f\u6f14\u53d8\u3002\n[3] \u6bcf\u5929\uff0c\u8fd9\u6761\u6d41\u7a0b" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const lines = wrapper.findAll("[data-testid='translation-line']");
    expect(lines).toHaveLength(3);
    expect(wrapper.findAll("[data-testid='ocr-block']")).toHaveLength(0);
    expect(wrapper.find("[data-testid='translation-flow']").exists()).toBe(false);
    expect(lines[0].text()).toBe("\u7f16\u7801\u6a21\u578b\u6280\u672f\u73b0\u72b6");
    expect(lines[0].attributes("style")).toContain("left: 189px");
    expect(lines[0].attributes("style")).toContain("top: 0px");
    expect(lines[0].attributes("style")).toContain("font-size: 26px");
    expect(lines[0].attributes("style")).toContain("color: rgb(248, 250, 252)");
    expect(lines[1].attributes("style")).toContain("left: 0px");
    expect(lines[1].attributes("style")).toContain("top: 53px");
    expect(lines[1].attributes("style")).toContain("font-size: 24px");
    expect(lines[1].attributes("style")).toContain("text-align: left");
  });

  it("keeps target-language Chinese rows while translating nearby English rows in place", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "\u5982\u679c\u8fd8\u6ca1\u6709\u5b89\u88c5 Wails\uff0c\u4e5f\u53ef\u4ee5\u7528\u6a21\u62df\u622a\u56fe\u548c\u6d41\u5f0f\u54cd\u5e94\u9884\u89c8\u524d\u7aef\uff1a",
          x: 0,
          y: 0.15,
          width: 0.72,
          height: 0.08
        },
        {
          text: "If Wails is not installed yet, the frontend can still be previewed with a simulated capture.",
          x: 0,
          y: 0.4,
          width: 0.86,
          height: 0.08
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] \u5982\u679c\u8fd8\u6ca1\u6709\u5b89\u88c5 Wails\uff0c\u4e5f\u53ef\u4ee5\u7528\u6a21\u62df\u622a\u56fe\u548c\u6d41\u5f0f\u54cd\u5e94\u9884\u89c8\u524d\u7aef\uff1a\n[2] \u5982\u679c\u5c1a\u672a\u5b89\u88c5 Wails\uff0c\u524d\u7aef\u4ecd\u53ef\u901a\u8fc7\u6a21\u62df\u622a\u56fe\u8fdb\u884c\u9884\u89c8\u3002" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const lines = wrapper.findAll("[data-testid='translation-line']");
    expect(lines).toHaveLength(2);
    expect(lines[0].text()).toContain("\u5982\u679c\u8fd8\u6ca1\u6709\u5b89\u88c5 Wails");
    expect(lines[1].text()).toContain("\u524d\u7aef\u4ecd\u53ef\u901a\u8fc7\u6a21\u62df\u622a\u56fe");
    expect(wrapper.findAll("[data-testid='translation-cover']")).toHaveLength(0);
  });

  it("uses hanging indentation for translated numbered list lines", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "2. Prompts an LLM to select those posts whose titles are about LLMs or coding in general.",
          x: 0.02,
          y: 0.28,
          width: 0.9,
          height: 0.08
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] 2. \u63d0\u793a\u4e00\u4e2a\u5927\u8bed\u8a00\u6a21\u578b\u7b5b\u9009\u51fa\u6807\u9898\u6d89\u53ca LLM \u6216\u7f16\u7801\u7684\u5e16\u5b50\uff0c\u56e0\u4e3a\u6211\u4eec\u8ba4\u4e3a\u8fd9\u4e9b\u5e16\u5b50\u4e2d\u4f1a\u6709\u66f4\u591a\u76f8\u5173\u8ba8\u8bba\u3002" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const line = wrapper.find("[data-testid='translation-line']");
    expect(line.exists()).toBe(true);
    expect(line.text()).toMatch(/^2\./);
    expect(line.attributes("style")).toContain("text-align: left");
    for (const continuation of line.findAll("span").slice(1)) {
      expect(stylePx(continuation.attributes("style"), "padding-left")).toBeGreaterThan(0);
    }
  });

  it("keeps independent columns anchored when a long translation needs full view", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "The space of AI-assisted coding is evolving rapidly with the latest developments.",
          x: 0.58,
          y: 0.15,
          width: 0.42,
          height: 0.08
        },
        {
          text: "Each day, the pipeline",
          x: 0,
          y: 0.19,
          width: 0.32,
          height: 0.08
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] AI \u8f85\u52a9\u7f16\u7801\u9886\u57df\u6b63\u5728\u5feb\u901f\u53d1\u5c55\uff0c\u672c\u6587\u901a\u8fc7\u6355\u6349 Hacker News \u8bc4\u8bba\u4e2d\u7f16\u7801\u6a21\u578b\u7684\u6d41\u884c\u5ea6\u548c\u7528\u6237\u60c5\u7eea\uff0c\u8bd5\u56fe\u8ddf\u4e0a\u6700\u65b0\u8fdb\u5c55\u3002\n[2] \u6bcf\u65e5\u6d41\u7a0b\uff1a" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const lines = wrapper.findAll("[data-testid='translation-line']");
    expect(lines).toHaveLength(2);

    const firstStyle = lines[0].attributes("style");
    const secondStyle = lines[1].attributes("style");
    const firstTop = stylePx(firstStyle, "top");
    const firstHeight = stylePx(firstStyle, "height");
    const firstLineHeight = stylePx(firstStyle, "line-height");
    const secondTop = stylePx(secondStyle, "top");

    expect(firstHeight).toBeGreaterThanOrEqual(firstLineHeight);
    expect(firstTop).toBe(53);
    expect(secondTop).toBe(67);
    await wrapper.get("button[aria-label='Show full translation']").trigger("click");
    expect(wrapper.text()).toContain("Hacker News");
  });

  it("keeps dense numbered prose legible and bounded instead of shrinking it excessively", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "2. Prompts an LLM to select those posts whose titles are about LLMs or coding in general.",
          x: 0.02,
          y: 0.32,
          width: 0.9,
          height: 0.08
        },
        {
          text: "3. For each post, sends the title and comments to Gemini and asks it to identify models.",
          x: 0.04,
          y: 0.42,
          width: 0.9,
          height: 0.08
        },
        {
          text: "I wanted the ability to audit the process and the results.",
          x: 0,
          y: 0.52,
          width: 0.86,
          height: 0.08
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] 2. \u63d0\u793a\u4e00\u4e2a LLM\uff08\u5927\u8bed\u8a00\u6a21\u578b\uff09\u7b5b\u9009\u51fa\u6807\u9898\u6d89\u53ca LLM \u6216\u7f16\u7801\u7684\u5e16\u5b50\uff08\u6700\u591a50\u7bc7\uff09\uff0c\u56e0\u4e3a\u6211\u4eec\u8ba4\u4e3a\u8fd9\u4e9b\u5e16\u5b50\u4e2d\u7684\u8ba8\u8bba\u66f4\u5177\u76f8\u5173\u6027\uff08\u4e2a\u4eba\u5047\u8bbe\uff09\u3002\n[2] 3. \u5bf9\u6bcf\u7bc7\u5e16\u5b50\uff0c\u5c06\u6807\u9898\u548c\u8bc4\u8bba\u53d1\u9001\u81f3 Gemini\uff0c\u8981\u6c42\u5176\u4ece OpenRouter \u6a21\u578b\u5217\u8868\u4e2d\u8bc6\u522b\u6a21\u578b\uff0c\u5e76\u8bc4\u4f30\u6bcf\u6761\u8bc4\u8bba\u4e2d\u5bf9\u6bcf\u4e2a\u63d0\u53ca\u6a21\u578b\u7684\u60c5\u611f\u503e\u5411\u3002\n[3] \u6211\u5e0c\u671b\u80fd\u591f\u5ba1\u8ba1\u6d41\u7a0b\u548c\u7ed3\u679c\u3002" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const lines = wrapper.findAll("[data-testid='translation-line']");
    expect(lines).toHaveLength(3);

    const firstStyle = lines[0].attributes("style");
    const secondStyle = lines[1].attributes("style");
    expect(stylePx(firstStyle, "font-size")).toBeGreaterThanOrEqual(19);
    expect(stylePx(secondStyle, "font-size")).toBeGreaterThanOrEqual(19);
    expect(firstStyle).toContain("box-sizing: border-box");
    expect(secondStyle).toContain("box-sizing: border-box");
  });

  it("keeps streamed translations visible when a translation error arrives after partial output", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        { text: "The space of AI-assisted coding is evolving rapidly.", x: 0, y: 0, width: 0.86, height: 0.08 },
        { text: "Each day, the pipeline", x: 0, y: 0.2, width: 0.32, height: 0.08 }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] AI \u8f85\u52a9\u7f16\u7801\u7684\u9886\u57df\u6b63\u5728\u8fc5\u901f\u6f14\u53d8\u3002" });
    backendMocks.emit("workflow-error", {
      stage: "translation",
      message: "translation incomplete: expected 2 numbered translation lines, got 1; missing [2]; received [1]"
    });
    await flushPromises();

    expect(wrapper.text()).toContain("AI \u8f85\u52a9\u7f16\u7801");
    expect(wrapper.find("[data-testid='partial-translation']").text()).toContain("翻译中断");
    expect(wrapper.find("button[aria-label='Retry translation']").exists()).toBe(true);
    expect(wrapper.findAll("[data-testid='translation-line']")).toHaveLength(1);
  });

  it("leaves untranslated source rows visible without copying them as translations", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "The space of AI-assisted coding is evolving rapidly.",
          x: 0,
          y: 0,
          width: 0.86,
          height: 0.08
        },
        {
          text: "You can open a comment by appending the comment ID to https://news.ycombinator.com/item?id=.",
          x: 0,
          y: 0.78,
          width: 0.88,
          height: 0.07
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] AI \u8f85\u52a9\u7f16\u7801\u7684\u9886\u57df\u6b63\u5728\u8fc5\u901f\u6f14\u53d8\u3002\n[2] You can open a comment by appending the comment ID to https://news.ycombinator.com/item?id=." });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const translatedLines = wrapper.findAll("[data-testid='translation-line']");
    const covers = wrapper.findAll("[data-testid='translation-cover']");
    expect(translatedLines).toHaveLength(1);
    expect(covers).toHaveLength(0);
    expect(wrapper.text()).not.toContain("You can open a comment");
  });

  it("does not discard similar translations from distinct source regions", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 14, clientY: 132 });
    await captureLayer.trigger("mousemove", { clientX: 1068, clientY: 486 });
    await captureLayer.trigger("mouseup", { clientX: 1068, clientY: 486 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [
        {
          text: "I wanted the ability to audit the process and the results, for debugging and sanity checks.",
          x: 0,
          y: 0.62,
          width: 0.9,
          height: 0.08
        },
        {
          text: "results are logged to a Google Sheet, where you can see the comment IDs and sentiment.",
          x: 0,
          y: 0.7,
          width: 0.9,
          height: 0.08
        },
        {
          text: "You can open a comment by appending the comment ID to https://news.ycombinator.com/item?id=.",
          x: 0,
          y: 0.82,
          width: 0.88,
          height: 0.07
        }
      ]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] \u6211\u5e0c\u671b\u80fd\u591f\u5ba1\u8ba1\u6d41\u7a0b\u4e0e\u7ed3\u679c\uff0c\u7528\u4e8e\u8c03\u8bd5\u53ca\u5b9a\u671f\u9a8c\u8bc1\u6a21\u578b\u8f93\u51fa\u3002\u56e0\u6b64\u7ed3\u679c\u8bb0\u5f55\u5728 Google Sheet \u4e2d\uff0c\u53ef\u67e5\u770b\u63d0\u53ca\u7279\u5b9a\u6a21\u578b\u7684\u8bc4\u8bba ID \u53ca\u6a21\u578b\u5224\u5b9a\u7684\u60c5\u611f\u503e\u5411\u3002\n[2] \u6211\u5e0c\u671b\u80fd\u591f\u5ba1\u8ba1\u6d41\u7a0b\u548c\u7ed3\u679c\uff0c\u7528\u4e8e\u8c03\u8bd5\u4ee5\u53ca\u5076\u5c14\u5bf9\u6a21\u578b\u8f93\u51fa\u8fdb\u884c\u5408\u7406\u6027\u68c0\u67e5\u3002\u56e0\u6b64\uff0c\u7ed3\u679c\u4f1a\u8bb0\u5f55\u5230 Google \u8868\u683c\u4e2d\uff0c\u4f60\u53ef\u4ee5\u770b\u5230\u63d0\u53ca\u7279\u5b9a\u6a21\u578b\u7684\u8bc4\u8bba ID \u4ee5\u53ca\u6a21\u578b\u5224\u65ad\u51fa\u7684\u60c5\u611f\u503e\u5411\u3002\n[3] \u4f60\u53ef\u4ee5\u901a\u8fc7\u5c06\u8bc4\u8bba ID \u9644\u52a0\u5230 https://news.ycombinator.com/item?id= \u6765\u6253\u5f00\u8bc4\u8bba\u3002" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const translatedLines = wrapper.findAll("[data-testid='translation-line']");
    const covers = wrapper.findAll("[data-testid='translation-cover']");
    expect(translatedLines).toHaveLength(3);
    expect(covers).toHaveLength(0);
    await wrapper.get("button[aria-label='Show full translation']").trigger("click");
    expect(wrapper.text()).toContain("\u6211\u5e0c\u671b\u80fd\u591f\u5ba1\u8ba1\u6d41\u7a0b\u4e0e\u7ed3\u679c");
    expect(wrapper.text()).toContain("\u5076\u5c14\u5bf9\u6a21\u578b\u8f93\u51fa\u8fdb\u884c\u5408\u7406\u6027\u68c0\u67e5");
    expect(wrapper.text()).toContain("https://news.ycombinator.com/item?id=");
  });

  async function nativeResult() {
    const wrapper = mount(App); await flushPromises();
    backendMocks.emit("capture-start", {image:"data:image/png;base64,ZmFrZQ==",width:1600,height:1200,source:"wails",mode:"translate",
      selectedText:{id:"selection-1",x:.2,y:.15,width:.4,height:.2,blocks:[{text:"A selected paragraph",x:0,y:0,width:.9,height:.3,background:"#ffffff",foreground:"#172033"}]}});
    await flushPromises(); return wrapper;
  }
  it("has an opaque frozen frame ready when showing native selection translation", async () => {
    const wrapper = mount(App);
    await flushPromises();
    let classesAtShow: string[] = [];
    backendMocks.showCaptureWindow.mockImplementationOnce(async () => {
      classesAtShow = wrapper.get("canvas").element.parentElement!.className.split(" ");
      return true;
    });
    backendMocks.emit("capture-start", {image:"data:image/png;base64,fake",width:800,height:600,mode:"translate",
      selectedText:{id:"selection-1",x:.2,y:.15,width:.4,height:.2,blocks:[]}});
    await flushPromises();
    expect(classesAtShow).toContain("opacity-100");
    expect(classesAtShow).not.toContain("transition-opacity");
  });
  it("does not submit a native translation when the backend rejects an obsolete capture", async () => {
    const wrapper = mount(App);
    await flushPromises();
    backendMocks.showCaptureWindow.mockResolvedValueOnce(false);
    backendMocks.emit("capture-start", {captureId:12,image:"data:image/png;base64,fake",width:800,height:600,mode:"translate",
      selectedText:{id:"obsolete",x:.2,y:.15,width:.4,height:.2,blocks:[]}});
    await flushPromises();
    expect(backendMocks.showCaptureWindow).toHaveBeenCalledWith(12);
    expect(backendMocks.translateSelection).not.toHaveBeenCalled();
    wrapper.unmount();
  });
  it("starts native selection translation in place without a box or OCR",async()=>{
    const wrapper=await nativeResult();
    expect(backendMocks.translateSelection).toHaveBeenCalledWith("selection-1","to-zh",1);
    expect(backendMocks.translateRegion).not.toHaveBeenCalled();
    expect(backendMocks.processImage).not.toHaveBeenCalled();
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(false);
    expect(wrapper.get("[data-testid='result-panel']").attributes("style")).toContain("left: 160px");
    expect(wrapper.get("[data-testid='result-panel']").attributes("style")).toContain("top: 90px");
    expect(wrapper.get("[data-testid='result-panel']").text()).not.toContain("OCR");
    backendMocks.emit("text-regions",{generation:1,source:"selection",text:"A selected paragraph",blocks:[{text:"A selected paragraph",x:0,y:0,width:.9,height:.3,background:"#ffffff",foreground:"#172033"}]});
    backendMocks.emit("translation-token",{generation:1,token:"[1] 选中的段落"});
    backendMocks.emit("translation-done",{generation:1});await flushPromises();
    expect(wrapper.text()).toContain("选中的段落");
    expect(wrapper.get("[data-testid='translation-line']").attributes("style")).toContain("background-color: rgb(255, 255, 255)");
  });
  it("keeps native result refresh text-only",async()=>{
    const wrapper=await nativeResult();
    backendMocks.emit("translation-token",{generation:1,token:"[1] 选中文字"});
    backendMocks.emit("translation-done",{generation:1});await flushPromises();
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    expect(wrapper.find('[data-testid="use-image"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="ocr-th"]').exists()).toBe(false);
    await wrapper.get('[data-testid="regenerate"]').trigger("click");
    expect(backendMocks.translateSelection).toHaveBeenLastCalledWith("selection-1","to-zh",2,true);
    expect(backendMocks.translateRegion).not.toHaveBeenCalled();
  });
  it("reverses and retries a native selection without falling back to OCR",async()=>{
    const wrapper=await nativeResult();
    backendMocks.emit("translation-token",{generation:1,token:"[1] 选中文字"});backendMocks.emit("translation-done",{generation:1});await flushPromises();
    await wrapper.get("button[aria-label='Reverse translation direction']").trigger("click");await flushPromises();
    expect(backendMocks.translateSelection).toHaveBeenLastCalledWith("selection-1","to-en",2);
    backendMocks.emit("workflow-error",{generation:2,stage:"translation",message:"offline"});await flushPromises();
    await wrapper.get("button[aria-label='Retry translation']").trigger("click");await flushPromises();
    expect(backendMocks.translateSelection).toHaveBeenLastCalledWith("selection-1","to-en",3);
    expect(wrapper.get("[data-testid=translation-progress]").text()).not.toContain("OCR");
    expect(backendMocks.translateRegion).not.toHaveBeenCalled();
  });
  it("ignores native selection responses after closing",async()=>{
    const wrapper=await nativeResult();
    window.dispatchEvent(new KeyboardEvent("keydown",{key:"Escape"}));await flushPromises();
    backendMocks.emit("text-regions",{generation:1,source:"selection",blocks:[{text:"Stale",x:0,y:0,width:1,height:1}]});
    backendMocks.emit("translation-token",{generation:1,token:"不应该出现"});backendMocks.emit("translation-done",{generation:1});await flushPromises();
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(false);
    expect(wrapper.text()).not.toContain("不应该出现");
  });

  async function completedCopyResult({ complete = true, withBlocks = false } = {}) {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 40, clientY: 40 });
    await layer.trigger("mousemove", { clientX: 300, clientY: 140 });
    await layer.trigger("mouseup", { clientX: 300, clientY: 140 });
    await flushPromises();
    if (withBlocks) {
      backendMocks.emit("ocr-result", { generation: 1, text: "Original", blocks: [{ text: "Original", x: 0, y: 0, width: 1, height: 0.5 }] });
    }
    backendMocks.emit("translation-token", { generation: 1, token: "测试译文" });
    if (complete) backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    return wrapper;
  }

  it.each(["success", "failure"] as const)("ignores old original-copy feedback when a new result is already visible (%s)", async outcome => {
    const wrapper = await completedCopyResult({ complete: false, withBlocks: true });
    backendMocks.emit("workflow-error", { generation: 1, stage: "ocr", message: "OCR interrupted" });
    await flushPromises();
    let finish!: () => void;
    let fail!: (error: Error) => void;
    backendMocks.copyText.mockImplementationOnce(() => new Promise<void>((resolve, reject) => { finish = resolve; fail = reject; }));
    await wrapper.get('button[aria-label="Copy original text"]').trigger("click");
    expect(backendMocks.copyText).toHaveBeenCalledWith("Original");
    await backendMocks.triggerCapture();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 40, clientY: 40 });
    await layer.trigger("mouseup", { clientX: 300, clientY: 140 });
    backendMocks.emit("translation-token", { generation: 2, token: "新的译文" });
    backendMocks.emit("translation-done", { generation: 2 });
    await flushPromises();
    if (outcome === "success") finish(); else fail(new Error("clipboard unavailable"));
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toBe("新的译文");
    expect(wrapper.text()).not.toContain(outcome === "success" ? "已复制" : "复制失败");
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
  });

  it("reuses completed overlay rows when a dense table continues streaming", async () => {
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 1, clientY: 1 });
    await layer.trigger("mouseup", { clientX: 798, clientY: 598 });
    const blocks = Array.from({ length: 280 }, (_, i) => ({
      text: "Save", x: (i % 10) / 10, y: Math.floor(i / 10) / 28, width: .073, height: .022
    }));
    backendMocks.emit("ocr-result", { generation: 1, text: "Save", blocks });
    backendMocks.emit("translation-token", { generation: 1, token: blocks.map((_, i) => "[" + (i + 1) + "] 保存").join("\n") });
    await flushPromises();
    const rows = () => wrapper.findAll('[data-testid="ocr-block"]');
    expect(rows()).toHaveLength(280);
    const canvas = wrapper.get("canvas").element as HTMLCanvasElement;
    const samples = vi.mocked(canvas.getContext("2d")!.getImageData);
    samples.mockClear();
    backendMocks.emit("translation-token", { generation: 1, token: "好" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    expect(rows().at(-1)?.text()).toBe("保存好");
    expect(rows()[0]!.text()).toBe("保存");
    expect(samples.mock.calls.length).toBeLessThanOrEqual(1);
  });

  it("ignores duplicate completion and late stream events after a terminal result", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({ ...backendMocks.defaultConfig, autoCopy: true });
    const wrapper = await completedCopyResult();
    expect(backendMocks.copyText).toHaveBeenCalledTimes(1);
    backendMocks.emit("translation-token", { generation: 1, token: "过期译文" });
    backendMocks.emit("translation-start", { generation: 1 });
    backendMocks.emit("ocr-start", { generation: 1 });
    backendMocks.emit("translation-done", { generation: 1 });
    backendMocks.emit("workflow-error", { generation: 1, stage: "translation", message: "LATE_ERROR" });
    await flushPromises();
    expect(wrapper.get("[data-testid='translation-result']").text()).toBe("测试译文");
    expect(wrapper.find("[data-testid='translation-progress']").exists()).toBe(false);
    expect(wrapper.find("[data-testid='partial-translation']").exists()).toBe(false);
    expect(wrapper.text()).not.toContain("LATE_ERROR");
    expect(backendMocks.copyText).toHaveBeenCalledTimes(1);
  });

  it("keeps completed source regions and direction unchanged after late metadata", async () => {
    const wrapper = await completedCopyResult({ withBlocks: true });
    const style = wrapper.get("[data-testid='ocr-block']").attributes("style");
    const changed = { text: "CORRUPTED_SOURCE", x: 0.5, y: 0.5, width: 0.2, height: 0.1 };
    backendMocks.emit("ocr-result", { generation: 1, text: "CORRUPTED_SOURCE", blocks: [changed] });
    backendMocks.emit("text-regions", { generation: 1, source: "ocr", text: "CORRUPTED_SOURCE", blocks: [changed] });
    backendMocks.emit("translation-direction", { generation: 1, direction: "to-en" });
    await flushPromises();
    expect(wrapper.get("[data-testid='ocr-block']").attributes("style")).toBe(style);
    expect(wrapper.get("button[aria-label='Reverse translation direction']").attributes("title")).toBe("翻译成英文");
    await wrapper.get("[data-testid='reply-from-result']").trigger("click");
    await flushPromises();
    expect(backendMocks.startTextAction).toHaveBeenCalledWith(expect.objectContaining({ text: "Original" }));
  });

  it("keeps OCR timeout terminal, permits retry, and preserves an interrupted translation", async () => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 40, clientY: 40 });
    await layer.trigger("mouseup", { clientX: 300, clientY: 140 });
    await flushPromises();
    backendMocks.emit("workflow-error", { generation: 1, stage: "ocr", message: "OCR timed out" });
    await flushPromises();
    expect(wrapper.get("[data-testid='result-error']").text()).toContain("OCR timed out");
    backendMocks.emit("translation-token", { generation: 1, token: "过期译文" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    expect(wrapper.get("[data-testid='result-error']").text()).toContain("OCR timed out");
    await wrapper.get("button[aria-label='Retry translation']").trigger("click");
    await flushPromises();
    backendMocks.emit("translation-token", { generation: 2, token: "保留部分译文" });
    backendMocks.emit("workflow-error", { generation: 2, stage: "translation", message: "stream interrupted" });
    backendMocks.emit("translation-done", { generation: 2 });
    await flushPromises();
    expect(wrapper.get("[data-testid='partial-translation']").text()).toContain("翻译中断");
    expect(wrapper.get("[data-testid='translation-result']").text()).toBe("保留部分译文");
    await wrapper.get("button[aria-label='Retry translation']").trigger("click");
    await flushPromises();
    backendMocks.emit("translation-token", { generation: 3, token: "最终译文" });
    backendMocks.emit("translation-done", { generation: 3 });
    await flushPromises();
    expect(wrapper.get("[data-testid='translation-result']").text()).toBe("最终译文");
    expect(wrapper.find("[data-testid='partial-translation']").exists()).toBe(false);
  });

  it("holds the original with a primary pointer and restores it on leave, cancel or blur", async () => {
    const wrapper = await completedCopyResult({ withBlocks: true });
    const button = wrapper.get('button[data-testid="original-preview-hint"]');
    const pressed = () => button.attributes("aria-pressed");
    const pointer = async (type: string, pointerId = 7, mouseButton = 0) => {
      const event = new MouseEvent(type, { button: mouseButton, bubbles: true, cancelable: true });
      button.element.dispatchEvent(Object.assign(event, { pointerId }));
      await flushPromises();
    };
    await pointer("pointerdown", 7, 2);
    expect(pressed()).toBe("false");
    for (const event of ["pointerup", "pointerleave", "pointercancel", "blur"]) {
      await pointer("pointerdown");
      expect(pressed()).toBe("true");
      await pointer("pointerup", 9);
      expect(pressed()).toBe("true");
      await pointer(event);
      expect(pressed()).toBe("false");
    }
    await pointer("pointerdown");
    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space" }));
    await pointer("pointerup");
    expect(pressed()).toBe("true");
    window.dispatchEvent(new KeyboardEvent("keyup", { key: " ", code: "Space" }));
    await flushPromises();
    expect(pressed()).toBe("false");
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
  });

  it.each([false, true])("holds Space to reveal the frozen original and restores on release (OCR blocks=%s)", async withBlocks => {
    const wrapper = await completedCopyResult({ withBlocks });
    const panel = wrapper.get("[data-testid='result-panel']");
    const toolbar = wrapper.get("[data-testid='result-actions']");
    const panelStyle = panel.attributes("style");
    const toolbarStyle = toolbar.attributes("style");
    expect(wrapper.get("[data-testid='original-preview-hint']").text()).toContain("Space");
    const press = new KeyboardEvent("keydown", { key: " ", code: "Space", cancelable: true });
    window.dispatchEvent(press);
    await flushPromises();

    expect(press.defaultPrevented).toBe(true);
    expect(wrapper.get("[data-testid='result-content']").classes()).toContain("invisible");
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("true");
    expect(panel.classes()).not.toContain("bg-white");
    expect(panel.classes()).not.toContain("ring-1");
    for (const property of ["left", "top", "width", "height"]) {
      expect(stylePx(panel.attributes("style"), property)).toBe(stylePx(panelStyle, property));
    }
    expect(toolbar.attributes("style")).toBe(toolbarStyle);
    expect(toolbar.element.closest("[aria-hidden='true']")).toBeNull();

    window.dispatchEvent(new KeyboardEvent("keyup", { key: " ", code: "Space" }));
    await flushPromises();
    expect(wrapper.get("[data-testid='result-content']").classes()).not.toContain("invisible");
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");
  });

  it("restores the translation on window blur and does not carry Space preview into a new capture", async () => {
    const wrapper = await completedCopyResult();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space" }));
    await flushPromises();
    window.dispatchEvent(new Event("blur"));
    await flushPromises();
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");

    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space" }));
    await flushPromises();
    await backendMocks.triggerCapture();
    await flushPromises();
    const layer = wrapper.get("section.cursor-crosshair");
    await layer.trigger("mousedown", { clientX: 40, clientY: 40 });
    await layer.trigger("mouseup", { clientX: 300, clientY: 140 });
    backendMocks.emit("translation-token", { generation: 2, token: "New translation" });
    backendMocks.emit("translation-done", { generation: 2 });
    await flushPromises();
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");
    expect(wrapper.get("[data-testid='translation-result']").text()).toBe("New translation");
  });

  it("temporarily hides the expanded translation together with the overlay", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({ ...backendMocks.defaultConfig, directImageInput: true });
    const wrapper = await completedCopyResult();
    await wrapper.get("button[aria-label='Show full translation']").trigger("click");
    const expanded = wrapper.get("aside");
    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space" }));
    await flushPromises();
    expect(expanded.element.closest("[aria-hidden='true']")).not.toBeNull();
    window.dispatchEvent(new KeyboardEvent("keyup", { key: " ", code: "Space" }));
    await flushPromises();
    expect(wrapper.get("aside").text()).toContain("测试译文");
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");
  });

  it.each(["ctrlKey", "metaKey"])("copies and closes a completed result with %s+Enter without duplicate copies", async modifier => {
    const wrapper = await completedCopyResult();
    let finishCopy!: () => void;
    backendMocks.copyText.mockImplementationOnce(() => new Promise<void>(resolve => { finishCopy = resolve; }));
    const shortcut = new KeyboardEvent("keydown", { key: "Enter", [modifier]: true, cancelable: true });
    window.dispatchEvent(shortcut);
    await flushPromises();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", [modifier]: true, cancelable: true }));
    await flushPromises();

    expect(shortcut.defaultPrevented).toBe(true);
    expect(backendMocks.copyText).toHaveBeenCalledExactlyOnceWith("测试译文");
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    expect(wrapper.get("button[aria-label='Copy translated text']").attributes("aria-keyshortcuts")).toContain("Control+Enter");
    finishCopy();
    await flushPromises();
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(false);
  });

  it("waits for streaming to finish before enabling the copy shortcut and permits copying a partial result", async () => {
    const wrapper = await completedCopyResult({ complete: false });
    await flushPromises();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true }));
    await flushPromises();
    expect(backendMocks.copyText).not.toHaveBeenCalled();
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(true);

    backendMocks.emit("workflow-error", { generation: 1, stage: "translation", message: "Connection interrupted" });
    await flushPromises();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true }));
    await flushPromises();
    expect(backendMocks.copyText).toHaveBeenCalledExactlyOnceWith("测试译文");
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it("ignores result shortcuts while composing, repeating Enter, or adding extra modifiers", async () => {
    const wrapper = await completedCopyResult();
    for (const options of [{ isComposing: true }, { keyCode: 229 }, { altKey: true }, { shiftKey: true }]) {
      window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space", ...options }));
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true, ...options }));
    }
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true, repeat: true }));
    await flushPromises();
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");
    expect(backendMocks.copyText).not.toHaveBeenCalled();
  });

  it.each(["input", "textarea", "select", "contenteditable"])("preserves typing keys inside %s controls", async kind => {
    const wrapper = await completedCopyResult();
    const control = document.createElement(kind === "contenteditable" ? "div" : kind);
    if (kind === "contenteditable") control.setAttribute("contenteditable", "true");
    document.body.appendChild(control);
    try {
      const press = new KeyboardEvent("keydown", { key: " ", code: "Space", bubbles: true, cancelable: true });
      control.dispatchEvent(press);
      control.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true, bubbles: true }));
      await flushPromises();
      expect(press.defaultPrevented).toBe(false);
      expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");
      expect(backendMocks.copyText).not.toHaveBeenCalled();
    } finally {
      control.remove();
    }
  });

  it.each(["reply", "extensions"])("keeps result shortcuts out of the %s panel", async kind => {
    const wrapper = await completedCopyResult();
    await wrapper.get(kind === "reply" ? "[data-testid='reply-from-result']" : "[data-testid='result-extensions']").trigger("click");
    await flushPromises();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space" }));
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true }));
    await flushPromises();
    expect(wrapper.get("[data-testid='result-content']").attributes("aria-hidden")).toBe("false");
    expect(backendMocks.copyText).not.toHaveBeenCalled();
  });

  it.each([{ isComposing: true }, { keyCode: 229 }])("keeps settings open when Escape belongs to an IME composition (%s)", async options => {
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", ...options }));
    await flushPromises();
    expect(wrapper.find("[data-testid='settings-shell']").exists()).toBe(true);
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
  });

  it("detects Codex only while its settings category is active", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({ ...backendMocks.defaultConfig, provider: "codex" });
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    expect(backendMocks.getCodexStatus).toHaveBeenCalledTimes(1);

    await wrapper.get("[data-testid='settings-tab-library']").trigger("click");
    await wrapper.get("button[aria-label='Close']").trigger("click");
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    expect(backendMocks.getCodexStatus).toHaveBeenCalledTimes(1);

    await wrapper.get("[data-testid='settings-tab-ai']").trigger("click");
    await flushPromises();
    expect(backendMocks.getCodexStatus).toHaveBeenCalledTimes(2);
  });

  it("paints vision translation text when copying an image without OCR boxes", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig,directImageInput:true});
    const wrapper = await completedCopyResult();
    const context = document.createElement("canvas").getContext("2d")!;
    vi.mocked(context.fillText).mockClear();
    drawImageMock.mockClear();
    await wrapper.get("button[aria-label='Copy translated screenshot']").trigger("click");
    await flushPromises();
    expect(context.fillText).toHaveBeenCalledWith("测试译文", expect.any(Number), expect.any(Number));
    expect(drawImageMock).not.toHaveBeenCalled();
  });

  it("preserves dates, decimals, spacing and list numbers in vision output and copied text", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig,directImageInput:true});
    const wrapper = await completedCopyResult({complete:false});
    const body = "\n2026-12-16\n\n1. 第一项\n2. 第二项\n1.25 USD";
    backendMocks.emit("translation-token", {generation:1,token:body});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    expect(wrapper.get('[data-testid="translation-result"]').text()).toBe("测试译文" + body);
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    window.dispatchEvent(new KeyboardEvent("keydown", {key:"Escape"}));
    await flushPromises();
    expect(wrapper.find('[data-testid="full-translation"]').exists()).toBe(false);
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    await wrapper.get('[data-testid="copy-full-text"]').trigger("click");
    expect(backendMocks.copyText).toHaveBeenCalledWith("测试译文" + body);
  });

  it("copies the full translated paragraph as a separate card even when the overlay is truncated", async () => {
    const wrapper = await completedCopyResult({complete:false,withBlocks:true});
    backendMocks.emit("translation-token",{generation:1,token:"很长的译文".repeat(100)+"结束标记"});
    backendMocks.emit("translation-done",{generation:1});
    await flushPromises();
    const context = document.createElement("canvas").getContext("2d")!;
    vi.mocked(context.fillText).mockClear();
    drawImageMock.mockClear();
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    await wrapper.get('[data-testid="copy-full-image"]').trigger("click");
    await flushPromises();
    expect(vi.mocked(context.fillText).mock.calls.map(call => call[0]).join("")).toContain("结束标记");
    expect(drawImageMock).not.toHaveBeenCalled();
    expect(backendMocks.copyImageDataUrl).toHaveBeenCalledOnce();
  });

  it("keeps the full text available when a card is too tall for the clipboard", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({ ...backendMocks.defaultConfig, directImageInput: true });
    const wrapper = await completedCopyResult({ complete: false });
    const extra = "\n1.25 USD".repeat(700);
    backendMocks.emit("translation-token", { generation: 1, token: extra });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    await wrapper.get('[data-testid="copy-full-image"]').trigger("click");
    await flushPromises();
    expect(backendMocks.copyImageDataUrl).not.toHaveBeenCalled();
    expect(wrapper.get('[data-testid="full-translation"] [role="status"]').text()).toContain("请复制文字");
    await wrapper.get('[data-testid="full-translation-backdrop"]').trigger("click");
    expect(wrapper.find('[data-testid="full-translation"]').exists()).toBe(false);
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    await wrapper.get('[aria-label="Show full translation"]').trigger("click");
    await wrapper.get('[data-testid="copy-full-text"]').trigger("click");
    expect(backendMocks.copyText).toHaveBeenCalledWith("测试译文" + extra);
  });

  it("keeps vision paragraphs readable and scrollable when the selection is too short", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({...backendMocks.defaultConfig,directImageInput:true});
    const wrapper = await completedCopyResult({ complete: false });
    backendMocks.emit("translation-token", {generation:1,token:"\n" + "这是需要完整显示的长段落。\n".repeat(30)});
    backendMocks.emit("translation-done", {generation:1}); await flushPromises();
    expect(stylePx(wrapper.get('[data-testid="result-panel"]').attributes("style"), "height")).toBeGreaterThan(100);
    expect(stylePx(wrapper.get('[data-testid="translation-result"]').attributes("style"), "font-size")).toBeGreaterThanOrEqual(14);
    expect(wrapper.get('[data-testid="translation-result"]').classes()).toContain("overflow-y-auto");
    expect(wrapper.get('[data-testid="result-panel"]').classes()).toContain("bg-white");
  });

  it.each(["text", "screenshot"] as const)("closes only after manual %s copying succeeds", async kind => {
    const wrapper = await completedCopyResult();
    const copy = kind === "text" ? backendMocks.copyText : backendMocks.copyImageDataUrl;
    let finish!: () => void;
    copy.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve; }));
    const button = wrapper.get("button[aria-label='Copy translated " + kind + "']");
    await button.trigger("click");
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(true);
    expect(button.attributes("disabled")).toBeDefined();
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    finish();
    await flushPromises();
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(false);
  });

  it.each(["text", "screenshot"] as const)("keeps the result and permits retry after %s clipboard failure", async kind => {
    const wrapper = await completedCopyResult();
    const copy = kind === "text" ? backendMocks.copyText : backendMocks.copyImageDataUrl;
    copy.mockRejectedValueOnce(new Error("Clipboard busy"));
    await wrapper.get("button[aria-label='Copy translated " + kind + "']").trigger("click");
    await flushPromises();
    expect(wrapper.get("[data-testid='result-panel']").text()).toContain("复制失败");
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    await wrapper.get("button[aria-label='Copy translated " + kind + "']").trigger("click");
    await flushPromises();
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it.each(["text", "screenshot"] as const)("does not close a new capture when an older %s copy finishes", async kind => {
    const wrapper = await completedCopyResult();
    const copy = kind === "text" ? backendMocks.copyText : backendMocks.copyImageDataUrl;
    let finish!: () => void;
    copy.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve; }));
    await wrapper.get("button[aria-label='Copy translated " + kind + "']").trigger("click");
    await backendMocks.triggerCapture();
    await flushPromises();
    finish();
    await flushPromises();
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
  });

  it("copies a translated screenshot from the selected region", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 148, clientY: 26 });
    await captureLayer.trigger("mousemove", { clientX: 600, clientY: 78 });
    await captureLayer.trigger("mouseup", { clientX: 600, clientY: 78 });
    await flushPromises();

    backendMocks.emit("ocr-result", { generation: 1,
      blocks: [{ text: "Positive", x: 0.62, y: 0.2, width: 0.18, height: 0.36 }]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "\u6b63\u9762" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    await wrapper.find("button[aria-label='Copy translated screenshot']").trigger("click");
    await flushPromises();

    expect(backendMocks.copyImageDataUrl).toHaveBeenCalledWith("data:image/png;base64,c2VsZWN0aW9u");
  });

  it("reprocesses the current selection in English when reversing translation direction", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 148, clientY: 26 });
    await captureLayer.trigger("mousemove", { clientX: 600, clientY: 78 });
    await captureLayer.trigger("mouseup", { clientX: 600, clientY: 78 });
    await flushPromises();

    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({ x: 148, y: 26, width: 452, height: 52 }, "to-zh", 1);

    backendMocks.emit("translation-token", { generation: 1, token: "\u6d4b\u8bd5" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    await wrapper.find("button[aria-label='Reverse translation direction']").trigger("click");
    await flushPromises();

    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({ x: 148, y: 26, width: 452, height: 52 }, "to-en", 2);
    expect(wrapper.text()).toContain("翻译中...");
  });

  it("drops stale workflow events from an earlier generation", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    backendMocks.emit("ocr-result", {
      generation: 1,
      blocks: [{ text: "Positive", x: 0.62, y: 0.2, width: 0.3, height: 0.36 }]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] \u6b63\u9762" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    expect(wrapper.text()).toContain("\u6b63\u9762");

    backendMocks.emit("ocr-result", { generation: 7, blocks: [{ text: "Ghost", x: 0.1, y: 0.1, width: 0.2, height: 0.1 }] });
    backendMocks.emit("translation-token", { generation: 7, token: "\u5e7d\u7075" });
    backendMocks.emit("translation-done", { generation: 7 });
    await flushPromises();

    expect(wrapper.text()).not.toContain("\u5e7d\u7075");
    const labels = wrapper.findAll("[data-testid='ocr-block']");
    expect(labels.length).toBeGreaterThan(0);
    expect(labels.every((label) => label.text() !== "\u5e7d\u7075")).toBe(true);
  });

  it("keeps the OCR language independent of the translation target and switches back to auto", async () => {
    backendMocks.isDesktop = true;
    const wrapper = mount(App);
    await flushPromises();
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    await wrapper.get('[data-testid="settings-tab-translation"]').trigger("click");
    await wrapper.get('[data-testid="target-language"]').setValue("to-en");
    await wrapper.get('[data-testid="ocr-language"]').setValue("th");
    expect(wrapper.text()).toContain("ModelScope");
    await wrapper.get("form").trigger("submit");
    await flushPromises();
    expect(backendMocks.saveConfig).toHaveBeenCalledWith(expect.objectContaining({
      autoDirection: false, targetLanguage: "to-en", ocrLanguage: "th"
    }), expect.any(Boolean));
    await wrapper.get("button[aria-label='Settings']").trigger("click");
    await flushPromises();
    await wrapper.get('[data-testid="target-language"]').setValue("auto");
    await wrapper.get("form").trigger("submit");
    await flushPromises();
    expect(backendMocks.saveConfig).toHaveBeenLastCalledWith(expect.objectContaining({
      autoDirection: true, ocrLanguage: "th"
    }), expect.any(Boolean));
  });

  it("requests automatic OCR on a single selection without updating preferences", async () => {
    const wrapper = await completedScreenshot();
    await wrapper.get('[data-testid="retranslate"]').trigger("click");
    await wrapper.get('[data-testid="ocr-auto"]').trigger("click");
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(expect.objectContaining({ocrLanguage:"auto"}), "to-zh", 2, "ocr");
    expect(backendMocks.saveConfig).not.toHaveBeenCalled();
  });

  it("submits Thai on release, shows the overlay and resets a temporary reversal on the next capture", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({ ...backendMocks.defaultConfig, targetLanguage: "to-th" });
    const wrapper = mount(App);
    await flushPromises();
    const capture = async () => {
      await wrapper.get("button[aria-label='Capture']").trigger("click");
      await flushPromises();
      const layer = wrapper.get("section.cursor-crosshair");
      await layer.trigger("mousedown", { clientX: 20, clientY: 20 });
      await layer.trigger("mouseup", { clientX: 300, clientY: 100 });
      await flushPromises();
    };
    await capture();
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(expect.anything(), "to-th", 1);
    backendMocks.emit("translation-direction", { generation: 1, direction: "to-th" });
    backendMocks.emit("ocr-result", { generation: 1, blocks: [{ text: "Cancel", x: 0.1, y: 0.1, width: 0.7, height: 0.5 }] });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] ยกเลิก" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();
    expect(wrapper.get('[data-testid="ocr-block"]').text()).toContain("ยกเลิก");
    await wrapper.get("button[aria-label='Reverse translation direction']").trigger("click");
    await flushPromises();
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(expect.anything(), "to-zh", 2);
    backendMocks.emit("translation-done", { generation: 2 });
    await flushPromises();
    await wrapper.get("button[aria-label='Close']").trigger("click");
    await flushPromises();
    await capture();
    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith(expect.anything(), "to-th", expect.any(Number));
  });

  it("uses the backend-resolved direction when auto direction is enabled", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({
      ...backendMocks.defaultConfig,
      autoDirection: true
    });
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({ x: 20, y: 20, width: 160, height: 60 }, "auto", 1);

    backendMocks.emit("translation-direction", { generation: 1, direction: "to-en" });
    backendMocks.emit("ocr-result", {
      generation: 1,
      blocks: [{ text: "\u8bbe\u7f6e", x: 0.1, y: 0.1, width: 0.2, height: 0.1 }]
    });
    backendMocks.emit("translation-token", { generation: 1, token: "[1] Settings" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    const labels = wrapper.findAll("[data-testid='ocr-block']");
    expect(labels.length).toBeGreaterThan(0);
    await wrapper.get("button[aria-label='Show full translation']").trigger("click");
    expect(wrapper.text()).toContain("Settings");
    expect(labels.some((label) => label.text().includes("设置"))).toBe(false);
  });

  it("keeps the manually reversed direction until the next capture", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "\u6d4b\u8bd5" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    await wrapper.find("button[aria-label='Reverse translation direction']").trigger("click");
    await flushPromises();

    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({ x: 20, y: 20, width: 160, height: 60 }, "to-en", 2);

    backendMocks.emit("translation-direction", { generation: 2, direction: "to-zh" });
    backendMocks.emit("translation-token", { generation: 2, token: "test" });
    backendMocks.emit("translation-done", { generation: 2 });
    await flushPromises();

    await wrapper.find("button[aria-label='Reverse translation direction']").trigger("click");
    await flushPromises();

    expect(backendMocks.translateRegion).toHaveBeenLastCalledWith({ x: 20, y: 20, width: 160, height: 60 }, "to-zh", 3);
  });

  it("auto-copies the translation result when enabled", async () => {
    backendMocks.loadConfig.mockResolvedValueOnce({
      ...backendMocks.defaultConfig,
      autoCopy: true
    });
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "\u6d4b\u8bd5" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    expect(backendMocks.copyText).toHaveBeenCalledWith("\u6d4b\u8bd5");
    expect(backendMocks.hideWindow).not.toHaveBeenCalled();
    expect(wrapper.find("[data-testid='result-panel']").exists()).toBe(true);
  });

  it("closes the result panel when clicking outside it", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "测试" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    expect(wrapper.text()).toContain("测试");

    await wrapper.find("main").trigger("mousedown", { button: 0 });
    await flushPromises();

    expect(wrapper.text()).not.toContain("测试");
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });

  it("closes the result panel with right click", async () => {
    const wrapper = mount(App);
    await flushPromises();

    await wrapper.find("button[aria-label='Capture']").trigger("click");
    await flushPromises();
    const captureLayer = wrapper.find("section.cursor-crosshair");
    await captureLayer.trigger("mousedown", { clientX: 20, clientY: 20 });
    await captureLayer.trigger("mousemove", { clientX: 180, clientY: 80 });
    await captureLayer.trigger("mouseup", { clientX: 180, clientY: 80 });
    await flushPromises();

    backendMocks.emit("translation-token", { generation: 1, token: "测试" });
    backendMocks.emit("translation-done", { generation: 1 });
    await flushPromises();

    await wrapper.find("main").trigger("contextmenu");
    await flushPromises();

    expect(wrapper.text()).not.toContain("测试");
    expect(backendMocks.hideWindow).toHaveBeenCalledTimes(1);
  });
});


describe("settings drafts and history", () => {
 beforeEach(() => {
  backendMocks.listeners.clear();
  backendMocks.hideWindow.mockClear();
  backendMocks.isDesktop = false;
  backendMocks.loadConfig.mockResolvedValue({ ...backendMocks.defaultConfig });
  backendMocks.getHistory.mockResolvedValue([]);
  backendMocks.testConnection.mockClear();
  backendMocks.saveConfig.mockClear();
  backendMocks.setAutoStart.mockClear();
  backendMocks.copyText.mockClear();
 });
 afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); });
 async function settings() {
  const wrapper = mount(App);
  await flushPromises();
  await wrapper.get("button[aria-label='Settings']").trigger("click");
  await flushPromises();
  return wrapper;
 }
 it("points to the affected settings for unavailable hotkeys and a missing Thai pack", async () => {
  backendMocks.getEnvironmentStatus.mockResolvedValueOnce({
    ocrStatus:"thai",ocrReady:false,ocrDetail:"OCR",apiKeyConfigured:true,shortcut:"Alt+Q",
    screenshotShortcut:"Alt+W",unavailableShortcuts:["Alt+Q"]
  });
  const wrapper = await settings();
  expect(wrapper.get('[data-testid="ocr-status"]').text()).toContain("泰语 + 英文");
  expect(wrapper.get('[data-testid="shortcut-warning"]').text()).toContain("Alt+Q");
  await wrapper.get('[data-testid="ocr-status"]').trigger("click");
  expect(wrapper.get('[data-testid="settings-tab-translation"]').attributes("aria-selected")).toBe("true");
  await wrapper.get('[data-testid="shortcut-warning"]').trigger("click");
  expect(wrapper.get('[data-testid="settings-tab-capture"]').attributes("aria-selected")).toBe("true");
 });
 it("saves the optional low memory renderer independently of OCR settings", async () => {
  const wrapper = await settings();
  await wrapper.get('[data-testid="settings-tab-capture"]').trigger("click");
  const mode = wrapper.get<HTMLInputElement>('[data-testid="low-memory-mode"]');
  expect(mode.element.checked).toBe(false);
  expect(mode.element.closest('label')?.textContent).toMatch(/托盘|tray/);
  await mode.setValue(true);
  await wrapper.get("form").trigger("submit");
  await flushPromises();
  expect(backendMocks.saveConfig).toHaveBeenLastCalledWith(expect.objectContaining({
    lowMemoryMode: true, persistentOCR: true, ocrIdleMinutes: 5
  }), expect.any(Boolean));
 });
 it("preserves the idle limit when prewarming is toggled and saves numeric minutes", async () => {
  const wrapper = await settings();
  await wrapper.get('[data-testid="settings-tab-capture"]').trigger("click");
  const limit = '[data-testid="ocr-idle-minutes"]';
  const toggle = wrapper.get('[data-testid="persistent-ocr-toggle"]');
  expect(wrapper.get<HTMLSelectElement>(limit).element.value).toBe("5");
  await wrapper.get(limit).setValue("0");
  await toggle.setValue(false);
  expect(wrapper.find(limit).exists()).toBe(false);
  await toggle.setValue(true);
  expect(wrapper.get<HTMLSelectElement>(limit).element.value).toBe("0");
  await wrapper.get("form").trigger("submit");
  await flushPromises();
  expect(backendMocks.saveConfig).toHaveBeenLastCalledWith(expect.objectContaining({persistentOCR:true, ocrIdleMinutes:0}),expect.any(Boolean));
 });
 it("loads history only on demand and renders it in small batches", async () => {
  backendMocks.getHistory.mockClear();
  backendMocks.getHistory.mockResolvedValueOnce(Array.from({length:90}, (_,index) => ({
   id:`history-${index}`,timestamp:"2026-11-06T10:00:00+08:00",source:`Source ${index}`,translation:`译文 ${index}`,direction:"to-zh" as const
  })));
  const wrapper = await settings();
  expect(backendMocks.getHistory).not.toHaveBeenCalled();
  expect(wrapper.findAll("time")).toHaveLength(0);
  await wrapper.get('[data-testid="settings-tab-library"]').trigger("click");
  await flushPromises();
  expect(wrapper.findAll("time")).toHaveLength(30);
  await wrapper.get('[data-testid="history-load-more"]').trigger("click");
  expect(wrapper.findAll("time")).toHaveLength(60);
  await wrapper.get('input[aria-label="搜索历史"]').setValue("Source 89");
  expect(wrapper.findAll("time")).toHaveLength(1);
  expect(wrapper.text()).toContain("Source 89");
  await wrapper.get('[data-testid="settings-tab-ai"]').trigger("click");
  expect(wrapper.findAll("time")).toHaveLength(0);
 });
 it("ignores history returned after its settings session has closed", async () => {
  let finishOld!: (entries: import("./services/backend").HistoryEntry[]) => void;
  backendMocks.getHistory.mockImplementationOnce(() => new Promise(resolve => {finishOld=resolve;}));
  const wrapper = await settings();
  await wrapper.get('[data-testid="settings-tab-library"]').trigger("click");
  await flushPromises();
  await wrapper.get('button[aria-label="Close"]').trigger("click");
  backendMocks.getHistory.mockResolvedValueOnce([{id:"new",timestamp:"",source:"Current history",translation:"新记录",direction:"to-zh"}]);
  await wrapper.get('button[aria-label="Settings"]').trigger("click");
  await flushPromises();
  finishOld([{id:"old",timestamp:"",source:"Obsolete history",translation:"旧记录",direction:"to-zh"}]);
  await flushPromises();
  expect(wrapper.text()).toContain("Current history");
  expect(wrapper.text()).not.toContain("Obsolete history");
 });
 it("keeps initial settings disabled until the saved configuration loads", async () => {
  let finish!: (config: typeof backendMocks.defaultConfig) => void;
  backendMocks.loadConfig.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
  const wrapper = mount(App);
  await flushPromises();
  backendMocks.emit("settings-open", {});
  await flushPromises();
  expect(wrapper.get("fieldset").attributes("disabled")).toBeDefined();
  await wrapper.get("form").trigger("submit");
  expect(backendMocks.saveConfig).not.toHaveBeenCalled();
  finish({ ...backendMocks.defaultConfig, apiKey: "loaded-key" });
  await flushPromises();
  expect(wrapper.get("fieldset").attributes("disabled")).toBeUndefined();
  expect(wrapper.get<HTMLInputElement>('[data-testid="api-key-input"]').element.value).toBe("loaded-key");
 });
 it.each(["success", "failure"] as const)("does not hide a newer capture when an earlier settings save returns %s", async outcome => {
  backendMocks.isDesktop = true;
  vi.stubGlobal("Image", MockImage);
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({ clearRect: vi.fn(), drawImage: vi.fn() } as unknown as CanvasRenderingContext2D);
  let finish!: () => void;
  let fail!: (error: Error) => void;
  backendMocks.saveConfig.mockImplementationOnce(() => new Promise<void>((resolve, reject) => { finish = resolve; fail = reject; }));
  const wrapper = await settings();
  await wrapper.get('[data-testid="api-key-input"]').setValue("pending-save");
  await wrapper.get("form").trigger("submit");
  backendMocks.emit("capture-start", { image: "data:image/png;base64,new", width: 800, height: 600 });
  await flushPromises();
  expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
  if (outcome === "success") finish(); else fail(new Error("OLD_SAVE_FAILURE"));
  await flushPromises();
  expect(backendMocks.hideWindow).not.toHaveBeenCalled();
  expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
  backendMocks.emit("settings-open", {});
  await flushPromises();
  expect(wrapper.text()).not.toContain("OLD_SAVE_FAILURE");
  expect(wrapper.get<HTMLInputElement>('[data-testid="api-key-input"]').element.value).toBe(outcome === "success" ? "pending-save" : "");
 });
 it("does not show an obsolete settings window after capture has already started", async () => {
  vi.stubGlobal("Image", MockImage);
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({ clearRect: vi.fn(), drawImage: vi.fn() } as unknown as CanvasRenderingContext2D);
  backendMocks.showSettingsWindow.mockClear();
  const wrapper = mount(App);
  await flushPromises();
  backendMocks.emit("settings-open", {});
  backendMocks.emit("capture-start", { image: "data:image/png;base64,new", width: 800, height: 600 });
  await flushPromises();
  expect(backendMocks.showSettingsWindow).not.toHaveBeenCalled();
  expect(wrapper.find("section.cursor-crosshair").exists()).toBe(true);
 });
 it("refreshes a reopened settings draft after its pending save succeeds and ignores its earlier OS read", async () => {
  let finishSave!: () => void;
  let finishRead!: (enabled: boolean) => void;
  backendMocks.saveConfig.mockImplementationOnce(() => new Promise<void>(resolve => { finishSave = resolve; }));
  const wrapper = await settings();
  await wrapper.get('[data-testid="api-key-input"]').setValue("new-saved-key");
  await wrapper.get('[data-testid="autostart-toggle"]').setValue(true);
  await wrapper.get("form").trigger("submit");
  // A capture leaves the old settings session before its save returns.
  backendMocks.emit("capture-start", { image: "data:image/png;base64,new", width: 800, height: 600 });
  backendMocks.isAutoStartEnabled.mockImplementationOnce(() => new Promise<boolean>(resolve => { finishRead = resolve; }));
  backendMocks.emit("settings-open", {});
  await flushPromises();
  expect(wrapper.get("fieldset").attributes("disabled")).toBeDefined();
  finishSave();
  await flushPromises();
  expect(wrapper.get<HTMLInputElement>('[data-testid="api-key-input"]').element.value).toBe("new-saved-key");
  expect(wrapper.get<HTMLInputElement>('[data-testid="autostart-toggle"]').element.checked).toBe(true);
  expect(wrapper.get<HTMLInputElement>('[data-testid="autostart-toggle"]').element.disabled).toBe(false);
  finishRead(false);
  await flushPromises();
  expect(wrapper.get<HTMLInputElement>('[data-testid="autostart-toggle"]').element.checked).toBe(true);
  await wrapper.get("form").trigger("submit");
  await flushPromises();
  expect(backendMocks.saveConfig).toHaveBeenLastCalledWith(expect.objectContaining({apiKey:"new-saved-key"}),true);
 });
 it("ignores autostart reads from a settings session that was closed", async () => {
  let finishOld!: (enabled: boolean) => void;
  let finishCurrent!: (enabled: boolean) => void;
  backendMocks.isAutoStartEnabled
    .mockImplementationOnce(() => new Promise<boolean>(resolve => { finishOld = resolve; }))
    .mockImplementationOnce(() => new Promise<boolean>(resolve => { finishCurrent = resolve; }));
  const wrapper = await settings();
  await wrapper.findAll("button").find(button => button.text() === "取消")!.trigger("click");
  await wrapper.get("button[aria-label='Settings']").trigger("click");
  await flushPromises();
  finishOld(true);
  await flushPromises();
  expect(wrapper.get<HTMLInputElement>('[data-testid="autostart-toggle"]').element.disabled).toBe(true);
  finishCurrent(false);
  await flushPromises();
  await wrapper.get('[data-testid="autostart-toggle"]').setValue(true);
  expect(wrapper.get<HTMLInputElement>('[data-testid="autostart-toggle"]').element.checked).toBe(true);
 });
 it("retains edits across categories, discards on cancel and remembers the category", async () => {
  const wrapper = await settings();
  await wrapper.get('[data-testid="api-key-input"]').setValue('navigation-draft');
  await wrapper.get('[data-testid="settings-tab-capture"]').trigger('click');
  await wrapper.get('[data-testid="autostart-toggle"]').setValue(true);
  await wrapper.get('[data-testid="settings-tab-experiments"]').trigger('click');
  await wrapper.get('[data-testid="feature-shareCards"]').setValue(true);
  await wrapper.get('[data-testid="settings-tab-ai"]').trigger('click');
  expect((wrapper.get('[data-testid="api-key-input"]').element as HTMLInputElement).value).toBe('navigation-draft');
  await wrapper.get('[data-testid="settings-tab-experiments"]').trigger('click');
  expect((wrapper.get('[data-testid="feature-shareCards"]').element as HTMLInputElement).checked).toBe(true);
  await wrapper.findAll('button').find(button => button.text() === '取消')!.trigger('click');
  await wrapper.get("button[aria-label='Settings']").trigger('click');
  await flushPromises();
  expect(wrapper.get('#settings-panel-experiments').isVisible()).toBe(true);
  expect((wrapper.get('[data-testid="feature-shareCards"]').element as HTMLInputElement).checked).toBe(false);
  expect((wrapper.get('[data-testid="api-key-input"]').element as HTMLInputElement).value).toBe('');
  expect((wrapper.get('[data-testid="autostart-toggle"]').element as HTMLInputElement).checked).toBe(false);
  expect(backendMocks.saveConfig).not.toHaveBeenCalled();
 });
 it("saves edits from multiple categories together", async () => {
  const wrapper = await settings();
  await wrapper.get('[data-testid="api-key-input"]').setValue('multi-category-draft');
  await wrapper.get('[data-testid="settings-tab-experiments"]').trigger('click');
  await wrapper.get('[data-testid="feature-shareCards"]').setValue(true);
  await wrapper.get('[data-testid="settings-tab-capture"]').trigger('click');
  await wrapper.get('[data-testid="autostart-toggle"]').setValue(true);
  await wrapper.get('form').trigger('submit');
  await flushPromises();
  expect(backendMocks.saveConfig).toHaveBeenCalledWith(expect.objectContaining({apiKey:'multi-category-draft',features:expect.objectContaining({shareCards:true})}),true);
 });
 it("tests the unsaved connection without saving it", async () => {
  const wrapper = await settings();
  await wrapper.get("[data-testid='api-key-input']").setValue("draft-test-key");
  const testButton = wrapper.findAll("button").find(button => button.text() === "测试连接")!;
  await testButton.trigger("click");
  await flushPromises();
  expect(backendMocks.testConnection).toHaveBeenCalledWith(expect.objectContaining({ apiKey: "draft-test-key" }));
  expect(backendMocks.saveConfig).not.toHaveBeenCalled();
 });
 it("tests and saves the Codex draft while retaining API settings", async () => {
  const wrapper = await settings();
  await wrapper.get('[data-testid="api-key-input"]').setValue('retained-api-key');
  await wrapper.get('[data-testid="model-provider"]').setValue('codex');
  await flushPromises();
  await wrapper.get('[data-testid="codex-model"]').setValue('subscription-model');
  const testButton = wrapper.findAll('button').find(button => button.text() === '测试连接')!;
  await testButton.trigger('click');
  await flushPromises();
  expect(backendMocks.testConnection).toHaveBeenCalledWith(expect.objectContaining({provider:'codex',codexModel:'subscription-model',apiKey:'retained-api-key'}));
  await wrapper.get('form').trigger('submit');
  await flushPromises();
  expect(backendMocks.saveConfig).toHaveBeenCalledWith(expect.objectContaining({provider:'codex',codexModel:'subscription-model',apiKey:'retained-api-key'}),false);
 });
 it("discards settings on cancel, including theme and autostart", async () => {
  const wrapper = await settings();
  await wrapper.get("[data-testid='api-key-input']").setValue("discard-me");
  await wrapper.get("[data-testid='theme-toggle']").trigger("click");
  await wrapper.get("input[data-testid='autostart-toggle']").setValue(true);
  expect(backendMocks.setAutoStart).not.toHaveBeenCalled();
  await wrapper.findAll("button").find(button => button.text() === "取消")!.trigger("click");
  await wrapper.get("button[aria-label='Settings']").trigger("click");
  await flushPromises();
  expect((wrapper.get("[data-testid='api-key-input']").element as HTMLInputElement).value).toBe("");
  expect((wrapper.get("[data-testid='autostart-toggle']").element as HTMLInputElement).checked).toBe(false);
  expect(wrapper.get("[data-testid='theme-toggle']").attributes("aria-label")).toBe("切换为暗色主题");
 });
 it("saves the draft and OS toggle together", async () => {
  const wrapper = await settings();
  await wrapper.get("[data-testid='api-key-input']").setValue("saved-test-key");
  await wrapper.get("[data-testid='autostart-toggle']").setValue(true);
  await wrapper.get("form").trigger("submit");
  await flushPromises();
  expect(backendMocks.saveConfig).toHaveBeenCalledWith(expect.objectContaining({apiKey:"saved-test-key"}), true);
  await wrapper.get("button[aria-label='Settings']").trigger("click");
  await flushPromises();
  expect((wrapper.get("[data-testid='api-key-input']").element as HTMLInputElement).value).toBe("saved-test-key");
 });
 it("shows local date/time and copies both complete texts in source order", async () => {
  backendMocks.getHistory.mockResolvedValueOnce([{
   id:"history-1", timestamp:"2026-08-31T10:20:30+08:00", source:"Hello\nWorld",
   translation:"[2] 世界\n[1] 你好", direction:"to-zh"
  }]);
  const wrapper = await settings();
  await wrapper.get('[data-testid="settings-tab-library"]').trigger('click');
  await flushPromises();
  expect(wrapper.get("time").attributes("datetime")).toBe("2026-08-31T10:20:30+08:00");
  expect(wrapper.get("time").text()).toContain("2026");
  expect(wrapper.get("details").text()).not.toContain("[1]");
  await wrapper.get("button[aria-label='Copy history entry']").trigger("click");
  await flushPromises();
  expect(backendMocks.copyText).toHaveBeenCalledWith("原文：\nHello\nWorld\n\n译文：\n你好\n世界");
  expect(wrapper.get("button[aria-label='Copy history entry']").attributes("title")).toBe("已复制");
 });
 it("keeps history and displays feedback when copying fails", async () => {
  backendMocks.getHistory.mockResolvedValueOnce([{ id:"failure", timestamp:"", source:"Hello", translation:"你好", direction:"to-zh" }]);
  backendMocks.copyText.mockRejectedValueOnce(new Error("clipboard busy"));
  const wrapper = await settings();
  await wrapper.get('[data-testid="settings-tab-library"]').trigger('click');
  await flushPromises();
  await wrapper.get("button[aria-label='Copy history entry']").trigger("click");
  await flushPromises();
  expect(wrapper.text()).toContain("复制失败");
  expect(wrapper.find("details").exists()).toBe(true);
 });
});
