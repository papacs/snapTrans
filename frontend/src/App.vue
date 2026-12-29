<script setup lang="ts">
import {
  Bot,
  Camera,
  Check,
  ChevronDown,
  Copy,
  Cpu,
  Eye,
  FolderOpen,
  History,
  Image as ImageIcon,
  Keyboard,
  Languages,
  MessageSquare,
  Minus,
  Moon,
  RefreshCw,
  Settings,
  Sparkles,
  Sun,
  Star,
  X
} from "lucide-vue-next";
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from "vue";
import { useResultTiming } from "./utils/result-timing";
import FullTranslation from "./components/FullTranslation.vue";
import RetranslateMenu from "./components/RetranslateMenu.vue";
import EnvironmentChecks from "./components/EnvironmentChecks.vue";
import SettingsNavigation from "./components/SettingsNavigation.vue";
import ModelSettings from "./components/ModelSettings.vue";
import ReplyPanel from "./components/ReplyPanel.vue";
import { settingsSections, type SettingsSection } from "./utils/settings-navigation";
import PinControls from "./components/PinControls.vue";
import ExtensionSettings from "./components/ExtensionSettings.vue";
import { normalizeFeatures } from "./utils/features";
import { clearComparisonBaseline, filterLibrary, libraryMarkdown } from "./utils/extensions";
import { rememberedReplyScene } from "./utils/reply";
import {
  clearHistory,
  setHistoryFavorite,
  exportMarkdown,
  triggerScreenshot,
  triggerReply,
  copyImageDataUrl,
  copyText,
  defaultConfig,
  frontendReady,
  getEnvironmentStatus,
  getHistory,
  getVersion,
  hasWailsBackend,
  hideWindow,
  isAutoStartEnabled,
  loadConfig,
  minimizeWindow,
  onBackendEvent,
  openLogFolder,
  requestSettings,
  saveConfig,
  saveScreenshot,
  showCaptureWindow,
  showSettingsWindow,
  testConnection,
  translateRegion,
  translateSelection,
  triggerCapture,
  warmReply,
  type AppConfig,
  type CapturePayload,
  type EnvironmentStatus,
  type GenerationEvent,
  type HistoryEntry,
  type TextBlockPayload,
  type TextRegionsEvent,
  type OCRResultEvent,
  type SelectionRegion,
  type TranslationDirection,
  type TranslationDirectionEvent,
  type TranslationPreviewEvent,
  type TranslationTokenEvent,
  type WorkflowErrorPayload
} from "./services/backend";
import {
  clampPointToBounds,
  fitTranslationFontSize,
  isUsableSelection,
  mapCssRectToImageRect,
  mapImageRectToCssRect,
  normalizeResultBox,
  normalizeRect,
  blankSpaceAfter,
  overlayPalette,
  selectedTextPalette,
  sampleCanvasColors,
  sampleCanvasLuminance,
  selectionBadgePosition,
  wrapTranslationText,
  type Point,
  type Size,
  type Rect,
  type SampledColor
} from "./utils/selection";
import {
  parseRegionTranslation
} from "./utils/translation";
import { buildSourceRegions, layoutTranslations, OVERLAY_FONT_FAMILY, type SourceRegion, type OverlayBlock } from "./utils/overlay-layout";
import { canvasTextMeasurer, leadingMarkerInset, paintTranslationOverlay } from "./utils/overlay-painter";
import { nativeSelectionBackdrop } from "./utils/selection-backdrop";
import { anchorVision, compactVisionText, visionRow, visionDocument, type VisionLayout } from "./utils/vision-row";
import { loadCaptureImage } from "./utils/capture-image";
import { encodeTemporaryPNG, releaseCanvas } from "./utils/canvas";
import { createPlainLayout, layoutPlainTranslation, renderPlainTranslationImage, TranslationImageTooLarge } from "./utils/plain-translation";
import { shortcutKeyFromKeyboardEvent } from "./utils/shortcut";
import { toolbarPosition } from "./utils/annotations";
import {
  normalizeSettingsLocale,
  settingsMessages,
  type SettingsLocale
} from "./i18n/settings";

import { bilingualHistoryText, historyTimestamp, readableTranslation } from "./utils/history";

// These tools are not needed for selection or in-place translation.
const ScreenshotEditor = defineAsyncComponent(() => import("./components/ScreenshotEditor.vue"));
const ExtensionWorkbench = defineAsyncComponent(() => import("./components/ExtensionWorkbench.vue"));
const LearningLibrary = defineAsyncComponent(() => import("./components/LearningLibrary.vue"));

type Phase = "idle" | "loading" | "ready" | "drawing" | "editing" | "processing" | "streaming" | "done" | "partial" | "error";
const canvasRef = ref<HTMLCanvasElement | null>(null);
const captureLayerRef = ref<HTMLElement | null>(null);
const resultPanelRef = ref<HTMLElement | null>(null);
const resultActionsRef = ref<HTMLElement | null>(null);
const phase = ref<Phase>("idle");
const capture = ref<CapturePayload | null>(null);
const dragStart = ref<{ point: Point; bounds: Size } | null>(null);
const selection = ref<Rect | null>(null);
const resultRect = ref<Rect | null>(null);
const textBlocks = ref<TextBlockPayload[]>([]);
const viewport = reactive({ width: window.innerWidth, height: window.innerHeight });
const resultActionsSize = reactive({ width: 320, height: 40 });
let resultActionsResizeObserver: ResizeObserver | null = null;
const translationText = ref("");
const localPreview = ref("");
const draftRows = ref<string[]>([]);
const draftLayout = shallowRef<VisionLayout | null>(null);
const visionBoxes = ref<TextBlockPayload[]>([]);
const visionSplit = ref(0);
const displayedTranslation = computed(() => localPreview.value || translationText.value);
const translationDirection = ref<AppConfig["targetLanguage"]>("to-zh");
const manualDirection = ref(false);
const lastImageRegion = ref<SelectionRegion | null>(null);
const translationInputOverride = ref<"ocr" | "image">();
const ocrOverride = ref<AppConfig["ocrLanguage"]>();
const previousResult = ref<ReturnType<typeof snapshotResult> | null>(null);
watch(capture, () => { previousResult.value = null; }, {flush:"sync"});
const hasResultSource = computed(() => Boolean(capture.value?.selectedText || lastImageRegion.value));
const workflowGeneration = ref(0);
let captureLoadSequence = 0;
let captureImageAbort: AbortController | null = null;
const closingCaptureSequence = ref<number | null>(null);
const errorMessage = ref("");
const settingsOpen = ref(false);
const settingsSection = ref<SettingsSection>("ai");
const settingsScrollRef = ref<HTMLElement | null>(null);
function selectSettingsSection(section: SettingsSection): void {
  settingsSection.value = section;
  shortcutRecording.value = null;
  if (settingsScrollRef.value) settingsScrollRef.value.scrollTop = 0;
}
async function submitSettings(event: Event): Promise<void> {
  const form = event.currentTarget as HTMLFormElement;
  const invalid = form.querySelector<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>(":invalid:not(fieldset)");
  if (invalid) {
    const panelID = invalid.closest('[role="tabpanel"]')?.id;
    const section = settingsSections.find(item => `settings-panel-${item.id}` === panelID);
    if (section) selectSettingsSection(section.id);
    await nextTick();
    invalid.focus();
    invalid.reportValidity();
    return;
  }
  await saveSettings();
}
const settingsError = ref("");
const configLoading = ref(true);
const settingsSaving = ref(false);
let settingsSession = 0;
const sourceText = ref("");
const extensionOpen = ref(false);
const replyOpen = ref(false);
const replySource = ref("");
const replyRegion = ref<SelectionRegion | undefined>();
const replyAnchor = ref<Rect>({x:16,y:16,width:0,height:0});
const replySequence = ref(0);
const extensionImage = ref("");
const extensionTranslatedImage = ref("");
const extensionOrigin = ref({x:0,y:0});
const historyQuery = ref("");
const favoritesOnly = ref(false);
const favoritePending = ref("");
const historyEntries = ref<HistoryEntry[]>([]);
const historyLoaded = ref(false);
const historyVisibleCount = ref(30);
let historyLoadSequence = 0;
let historyCopyTimer: number | null = null;
const testStatus = ref<"idle" | "testing" | "ok" | "error">("idle");
const testMessage = ref("");
const shortcutRecording = ref<"translate" | "screenshot" | "reply" | null>(null);
const screenshotNotice = ref("");
const envStatus = ref<EnvironmentStatus | null>(null);
const autoStartEnabled = ref(false);
const autoStartLoading = ref(false);
const savedAutoStart = ref(false);
let connectionTestSequence = 0;
const copiedHistoryID = ref("");
const appVersion = ref("");
const copied = ref(false);
const copiedImage = ref(false);
const copyingGeneration = ref<number | null>(null);
const savingScreenshotGeneration = ref<number | null>(null);
const expandedTranslation = ref(false);
const fullTranslationButton = ref<HTMLButtonElement>();
function closeFullTranslation() {
  expandedTranslation.value = false;
  void nextTick(() => fullTranslationButton.value?.focus({ preventScroll: true }));
}
const originalPreviewHeld = ref(false);
const originalPointer = ref<number | null>(null);
const isDesktop = hasWailsBackend();
const config = reactive<AppConfig>({ ...defaultConfig });
const savedConfig = reactive<AppConfig>({ ...defaultConfig });
const targetPreference = computed<TranslationDirection>({
  get: () => config.autoDirection ? "auto" : config.targetLanguage,
  set: value => {
    config.autoDirection = value === "auto";
    if (value !== "auto") config.targetLanguage = value;
  }
});
watch(() => [config.provider, config.apiKey, config.baseURL, config.model, config.codexPath, config.codexModel, config.codexReasoningEffort, config.directImageInput], () => {
  connectionTestSequence += 1;
  testStatus.value = "idle";
  testMessage.value = "";
});
const featureFlags = computed(() => normalizeFeatures(savedConfig.features));
const hasResultTools = computed(() => Object.entries(featureFlags.value).some(([key,value]) => value && !["historyTools","redaction","textExtraction","tableExtraction"].includes(key)));
const visibleHistory = computed(() => filterLibrary(historyEntries.value.filter(e=>e.kind!=="learning"),featureFlags.value.historyTools?historyQuery.value:"",featureFlags.value.historyTools&&favoritesOnly.value?"favorites":"all"));
const renderedHistory = computed(() => visibleHistory.value.slice(0, historyVisibleCount.value));
watch([historyQuery, favoritesOnly], () => { historyVisibleCount.value = 30; });
watch(() => settingsOpen.value && settingsSection.value === "library", visible => {
  if (visible) void loadHistory();
  else {
    historyLoadSequence += 1;
    historyEntries.value = [];
    historyLoaded.value = false;
    historyVisibleCount.value = 30;
    copiedHistoryID.value = "";
    if (historyCopyTimer !== null) window.clearTimeout(historyCopyTimer);
    historyCopyTimer = null;
  }
});
watch(() => featureFlags.value.imageCompare, enabled => {if(!enabled)clearComparisonBaseline();});
const settingsLocale = computed(() => normalizeSettingsLocale(config.uiLanguage));
const settingsText = computed(() => settingsMessages[settingsLocale.value]);
const captureHint = computed(() => {
  if (settingsLocale.value === "en") {
    if (capture.value?.mode === "screenshot") return "Drag to select an area. Release to edit.";
    if (capture.value?.mode === "reply") return "Drag to select an area. Release to draft a reply.";
    return "Drag to select an area. Release to translate.";
  }
  if (capture.value?.mode === "screenshot") return "拖动选择区域，松手即编辑";
  if (capture.value?.mode === "reply") return "拖动选择区域，松手即生成回复";
  return "拖动选择区域，松手即翻译";
});

watch(
  settingsLocale,
  (locale) => {
    document.documentElement.lang = locale;
  },
  { immediate: true }
);

function setSettingsLocale(locale: SettingsLocale): void {
  config.uiLanguage = locale;
}

function toggleTheme(): void {
  config.theme = config.theme === "dark" ? "light" : "dark";
}

let pendingTranslationText = "";
let translationFrame: number | null = null;
let translationFrameUsesTimeout = false;

function commitPendingTranslationText(): void {
  if (!pendingTranslationText) {
    return;
  }
  translationText.value += pendingTranslationText;
  pendingTranslationText = "";
}

function queueTranslationText(token: string): void {
  pendingTranslationText += token;
  if (translationFrame !== null) {
    return;
  }

  // Commit through the first readable text, including a split OCR row ID.
  // Vue can paint it on the next frame. Batch subsequent deltas as before.
  if (!cleanTranslationText.value) {
    commitPendingTranslationText();
    return;
  }

  if (typeof globalThis.requestAnimationFrame === "function") {
    translationFrameUsesTimeout = false;
    translationFrame = globalThis.requestAnimationFrame(() => {
      translationFrame = null;
      commitPendingTranslationText();
    });
    return;
  }

  translationFrameUsesTimeout = true;
  translationFrame = window.setTimeout(() => {
    translationFrame = null;
    commitPendingTranslationText();
  }, 16);
}

function flushTranslationText(): void {
  if (translationFrame !== null) {
    if (translationFrameUsesTimeout) {
      window.clearTimeout(translationFrame);
    } else if (typeof globalThis.cancelAnimationFrame === "function") {
      globalThis.cancelAnimationFrame(translationFrame);
    }
    translationFrame = null;
  }
  commitPendingTranslationText();
}

let layoutStream = createPlainLayout();
function resetTranslationText(sameSelection = false): void {
  layoutStream = createPlainLayout();
  if (translationFrame !== null) {
    if (translationFrameUsesTimeout) {
      window.clearTimeout(translationFrame);
    } else if (typeof globalThis.cancelAnimationFrame === "function") {
      globalThis.cancelAnimationFrame(translationFrame);
    }
  }
  translationFrame = null;
  pendingTranslationText = "";
  translationText.value = "";
  localPreview.value = "";
  draftRows.value = [];
  draftLayout.value = null;
  if (!sameSelection) {
    visionBoxes.value = [];
    visionSplit.value = 0;
  }
}

const parsedTranslation = computed(() => parseRegionTranslation(displayedTranslation.value, textBlocks.value));
const retainedFields = computed(() => isResultBusy.value ? 0 : parsedTranslation.value.retained?.size ?? 0);

const cleanTranslationText = computed(() => {
  // Vision has no numbered OCR protocol. Dates, quantities, list markers
  // and blank lines belong to the document.
  if (usesImageInput.value && !textBlocks.value.length) return displayedTranslation.value.replace(/\r\n?/g, "\n").trim();
  const parsed = parsedTranslation.value;
  // Repairs can arrive after later regions, or replace an earlier ID. Match
  // the overlay's latest values and source order when copying region results.
  const lines = textBlocks.value.length && parsed.hasIndexedEntries
    ? Object.keys(parsed.indexed).map(Number).sort((left, right) => left - right).map(index => parsed.indexed[index]!)
    : parsed.lines;
  return lines.join("\n").trim();
});

function layoutVisionText(text: string, streaming: boolean) {
  const rect = resultRect.value;
  if (!rect || !usesImageInput.value || textBlocks.value.length || !visionBoxes.value.length) return null;
  if (!text) return null;
  const anchoredRow = draftLayout.value?.blocks[0]?.key.startsWith("vision-") ?? false;
  const row = visionRow(visionBoxes.value, rect, text, textMeasurer(), anchoredRow);
  if (row) return {blocks: row, partial: false, usedDraft: false};
  if (anchoredRow) return null;
  return visionDocument(visionBoxes.value, visionRegions.value, text, translationDirection.value,
    streaming, textMeasurer(), draftRows.value);
}
const visionLayout = computed(() => {
  if (localPreview.value) return draftLayout.value;
  const next = layoutVisionText(cleanTranslationText.value, isResultBusy.value);
  return draftLayout.value ? anchorVision(draftLayout.value,next,textMeasurer()) : next;
});
const alignedVision = computed(() => visionLayout.value?.blocks);
const compactVision = computed(() => {
  const rect = resultRect.value;
  if (!rect || !usesImageInput.value || textBlocks.value.length || alignedVision.value) return null;
  return compactVisionText(cleanTranslationText.value, rect, textMeasurer());
});
const resultDark = computed(() => {
  const rect = resultRect.value;
  if (rect && !settingsOpen.value && !replyOpen.value && !extensionOpen.value) {
    // Limit readback even when the user selects an entire monitor.
    const width = Math.min(144, rect.width), height = Math.min(36, rect.height);
    const light = sampleCanvasLuminance(canvasRef.value, {
      x: rect.x + (rect.width - width) / 2, y: rect.y + (rect.height - height) / 2, width, height
    });
    if (light !== null) return light < .48;
  }
  return config.theme === "dark";
});

const plainTranslationCard = computed(() => {
  const rect = resultRect.value;
  if (!rect || textBlocks.value.length || !cleanTranslationText.value) return null;
  const width = Math.min(Math.max(rect.width, 180), Math.max(48, viewport.width - 16));
  return layoutStream(cleanTranslationText.value, width, textMeasurer());
});

const plainResultBox = computed(() => {
  const rect = resultRect.value;
  if (!rect) return null;
  const box = normalizeResultBox(rect, viewport);
  let height = box.height;
  let width = box.width;
  if (compactVision.value && phase.value !== "error") {
    height = Math.max(rect.height, 36);
    width = rect.width;
  } else if (plainTranslationCard.value && phase.value !== "error") {
    width = plainTranslationCard.value.width;
    height = Math.max(height, plainTranslationCard.value.height);
  }

  if (phase.value === "error") {
    const errorLines = wrapTranslationText(errorMessage.value, 14, Math.max(80, box.width - 24));
    height = Math.max(height, Math.min(196, Math.max(112, errorLines.length * 21 + 58)));
  }

  height = Math.min(height, Math.max(48, viewport.height - 16));
  const top = Math.max(8, Math.min(box.y, viewport.height - height - 8));
  const left = Math.max(8, Math.min(box.x, viewport.width - width - 8));
  return {x:left,y:top,width,height};
});

const usesSelectionBounds = computed(() => phase.value !== "error" &&
  (hasTextBlockLayout.value || (usesImageInput.value && showsResultProgress.value)));
const resultStyle = computed(() => {
  const rect = resultRect.value;
  if (!rect) return {};
  if (usesSelectionBounds.value) {
    return { left: rect.x+"px", top:rect.y+"px", width:rect.width+"px", height:rect.height+"px" };
  }
  const box = plainResultBox.value!;
  return {
    left: `${box.x}px`,
    top: `${box.y}px`,
    width: `${box.width}px`,
    height: `${box.height}px`,
    minHeight: `${box.height}px`
  };
});

const resultTextStyle = computed(() => {
  if (compactVision.value) return {fontSize: "14px", lineHeight: "20px", fontFamily: OVERLAY_FONT_FAMILY};
  if (plainTranslationCard.value) {
    return {fontSize: plainTranslationCard.value.fontSize + "px", lineHeight: plainTranslationCard.value.lineHeight + "px"};
  }
  const rect = resultRect.value;
  if (!rect) {
    return {};
  }

  const box = normalizeResultBox(rect, viewport);
  const preferredFontSize = Math.max(14, Math.min(22, Math.round(box.height * 0.36)));
  const availableRect = {
    x: 0,
    y: 0,
    width: Math.max(1, box.width - 20),
    height: Math.max(1, box.height - 16)
  };
  const fontSize = cleanTranslationText.value
    ? fitTranslationFontSize(cleanTranslationText.value, availableRect, preferredFontSize, 1.3)
    : preferredFontSize;
  return {
    fontSize: `${fontSize}px`,
    lineHeight: `${Math.round(fontSize * 1.3)}px`
  };
});

const resultActionsStyle = computed(() => {
  const rect = resultRect.value;
  if (!rect) {
    return {};
  }

  const panel = usesSelectionBounds.value ? rect : plainResultBox.value!;
  const point = toolbarPosition(
    panel,
    viewport,
    {
      width: Math.min(resultActionsSize.width, Math.max(1, viewport.width - 16)),
      height: resultActionsSize.height
    },
    8
  );

  return {
    left: `${point.x - panel.x}px`,
    top: `${point.y - panel.y}px`,
    maxWidth: `${Math.max(1, viewport.width - 16)}px`
  };
});

function measureResultActions(): void {
  const bounds = resultActionsRef.value?.getBoundingClientRect();
  if (bounds && bounds.width > 0 && bounds.height > 0) {
    resultActionsSize.width = bounds.width;
    resultActionsSize.height = bounds.height;
  }
}

watch(resultActionsRef, (element, previous) => {
  if (previous) resultActionsResizeObserver?.unobserve(previous);
  if (element) resultActionsResizeObserver?.observe(element);
  void nextTick(measureResultActions);
});

const isResultBusy = computed(() => phase.value === "processing" || phase.value === "streaming");
const hasReadableResult = computed(() => Boolean(resultRect.value && cleanTranslationText.value &&
  (phase.value === "streaming" || phase.value === "done" || phase.value === "partial") &&
  !settingsOpen.value && !replyOpen.value && !extensionOpen.value));
const canViewOriginal = computed(() => hasReadableResult.value && Boolean(capture.value));
const showsOriginal = computed(() => canViewOriginal.value && (originalPreviewHeld.value || originalPointer.value !== null));
watch([workflowGeneration, canViewOriginal, expandedTranslation], releaseOriginalPreview);
const showsResultProgress = computed(
  () => phase.value === "processing" || (phase.value === "streaming" && !cleanTranslationText.value)
);
const resultMode = computed(() => capture.value?.selectedText ? "selection" :
  translationInputOverride.value ?? (savedConfig.directImageInput ? "image" : "ocr"));
const usesImageInput = computed(() => resultMode.value === "image");
const transferHint = computed(() => {
  if (capture.value?.mode === "screenshot" || capture.value?.selectedText) return "";
  if (settingsLocale.value === "en") return usesImageInput.value ? "Sends selected image" : "Text only";
  return usesImageInput.value ? "发送选区图片" : "只发送文字";
});
const canRetryWithOCR = computed(() => usesImageInput.value && lastImageRegion.value && (phase.value === "error" || phase.value === "partial"));
const resultProgressLabel = computed(() => {
  if (settingsLocale.value === "en") return phase.value === "processing" ? usesImageInput.value ? "Preparing image..." : "OCR..." : "Translating...";
  return phase.value === "processing" ? usesImageInput.value ? "准备图片中..." : "识别文字中..." : "翻译中...";
});

const alternateTarget = computed<AppConfig["targetLanguage"]>(() => {
  if (translationDirection.value !== "to-zh") return "to-zh";
  return !savedConfig.autoDirection && savedConfig.targetLanguage === "to-th" ? "to-th" : "to-en";
});
const reverseDirectionTitle = computed(() => {
  const en = settingsLocale.value === "en";
  switch (alternateTarget.value) {
    case "to-th": return en ? "Translate into Thai" : "翻译成泰语";
    case "to-en": return en ? "Translate into English" : "翻译成英文";
    case "to-zh": return en ? "Translate into Chinese" : "翻译成中文";
  }
});

// Pixel colors do not change while text streams over the frozen capture.
const sampledPaletteCache = new Map<string, {
  palette: ReturnType<typeof overlayPalette>;
  foreground: SampledColor | null;
  background: SampledColor | null;
  insets: ReturnType<typeof sampleCanvasColors>["insets"];
}>();
function sampleFrozenPalette(rect: Rect) {
  const canvas = canvasRef.value;
  const key = [captureLoadSequence, canvas?.width, canvas?.height, viewport.width, viewport.height, rect.x, rect.y, rect.width, rect.height].join(":");
  const cached = sampledPaletteCache.get(key);
  if (cached) return cached;
  const { background, foreground, insets } = sampleCanvasColors(canvas, rect);
  const result = { palette: overlayPalette(background, foreground), background, foreground, insets };
  if (canvas) {
    if (sampledPaletteCache.size >= 256) sampledPaletteCache.clear();
    sampledPaletteCache.set(key, result);
  }
  return result;
}

let measureOverlayText: ReturnType<typeof canvasTextMeasurer> | undefined;
function textMeasurer() {
  if (!measureOverlayText) {
    const context = document.createElement("canvas").getContext("2d");
    if (context && typeof context.measureText === "function") measureOverlayText = canvasTextMeasurer(context);
  }
  return measureOverlayText;
}
function regionsFor(blocks: TextBlockPayload[], splitBefore = 0) {
  const rect = resultRect.value;
  if (!rect || !blocks.length) return [];
  const insets = capture.value?.selectedText ? [] : blocks.map(block => leadingMarkerInset(canvasRef.value, {
    x: rect.x + block.x * rect.width, y: rect.y + block.y * rect.height,
    width: block.width * rect.width, height: block.height * rect.height
  }));
  const absolute = (bounds: Rect) => ({ ...bounds, x: rect.x + bounds.x, y: rect.y + bounds.y });
  return buildSourceRegions(blocks, rect, insets, Boolean(capture.value?.selectedText), (bounds, limit, direction) => {
    const source = absolute(bounds);
    return blankSpaceAfter(canvasRef.value, source, limit, sampleFrozenPalette(source).background, direction);
  }, bounds => sampleFrozenPalette(absolute(bounds)).insets, splitBefore);
}
const sourceRegions = computed(() => regionsFor(textBlocks.value));
const visionRegions = computed(() => {
  const rect = resultRect.value;
  if (!rect) return [];
  return regionsFor(visionBoxes.value, visionSplit.value).map(region => {
    const b = region.bounds;
    const bg = sampleFrozenPalette({ ...b, x: rect.x + b.x, y: rect.y + b.y }).background;
    // A centered call-to-action can contain enough words to resemble prose.
    // Keep it centered on its colored button and preserve the rounded outline.
    if (bg && region.indices.length === 1 && b.width < rect.width * .62 &&
        Math.max(bg.red, bg.green, bg.blue) - Math.min(bg.red, bg.green, bg.blue) > 80) {
      return { ...region, kind: "label" as const, emphasized: true,
        fontSize: Math.min(20, Math.round(b.height * .8)), availableWidth: b.width, availableHeight: b.height };
    }
    // Adding the lower band must not change the upper band's font size.
    // Estimate it from the original line, not a new document-wide median.
    const first = visionBoxes.value[region.indices[0]!]!;
    const estimated = Math.round(first.height * rect.height * .74);
    return { ...region, fontSize: estimated >= 13 && estimated <= 16 ? 14 : Math.max(11, Math.min(26, estimated)) };
  });
});
const overlayLayoutCache = new WeakMap<SourceRegion, OverlayBlock>();
const overlayLayout = computed(() => !textBlocks.value.length ? {blocks: [], truncated: false} :
  layoutTranslations(sourceRegions.value, textBlocks.value, parsedTranslation.value, translationDirection.value, textMeasurer(), overlayLayoutCache));
const nativeBackdrops = computed(() => {
  const rect=resultRect.value;
  if(!rect || !capture.value?.selectedText) return [];
  return textBlocks.value.flatMap((block,index)=>{
    const mask=nativeSelectionBackdrop(canvasRef.value,{x:rect.x+block.x*rect.width,y:rect.y+block.y*rect.height,width:block.width*rect.width,height:block.height*rect.height},block.background);
    return mask?[{index,background:block.background!,rect:{...mask,x:mask.x-rect.x,y:mask.y-rect.y}}]:[];
  });
});
const visibleNativeBackdrops = computed(() => {
 const indices=new Set(overlayLayout.value.blocks.flatMap(block=>block.indices));
 return nativeBackdrops.value.filter(mask=>indices.has(mask.index));
});
function styleOverlayBlock(block: OverlayBlock, rect: Rect) {
  const source = block.sourceBounds;
  const sampled = sampleFrozenPalette({
    x: rect.x + source.x, y: rect.y + source.y,
    width: source.width, height: source.height
  });
  const nativeStyle = capture.value?.selectedText ? textBlocks.value[block.indices[0]!] : undefined;
  const colors = nativeStyle ? selectedTextPalette(nativeStyle, sampled) : sampled.palette;
  const palette = { ...colors, textShadow: "none" };
  const foreground = palette.color;
  const style = {
    left: block.bounds.x + "px", top: block.bounds.y + "px",
    width: block.bounds.width + "px", height: block.height + "px",
    fontFamily: OVERLAY_FONT_FAMILY, fontSize: block.fontSize + "px", fontWeight: block.emphasized ? "600" : "400",
    lineHeight: block.lineHeight + "px", textAlign: block.align ?? (block.kind === "label" ? "center" as const : "left" as const),
    display: "flex", flexDirection: "column" as const, justifyContent: block.kind === "label" ? "center" : "flex-start",
    whiteSpace: "pre" as const, overflow: "hidden", boxSizing: "border-box" as const,
    paddingLeft: block.kind === "prose" ? "1px" : "0", paddingRight: block.kind === "prose" ? "1px" : "0",
    ...palette, color: foreground
  };
  return { ...block, palette, foreground, style };
}

// Layout returns the same immutable block for a completed row. A new
// translation, selection or geometry produces new blocks automatically.
const styledRows = new WeakMap<OverlayBlock, ReturnType<typeof styleOverlayBlock>>();
const visibleOverlayBlocks = computed(() => {
  const rect = resultRect.value;
  if (!rect) return [];
  return (alignedVision.value ?? overlayLayout.value.blocks).map(block => {
    let styled = styledRows.get(block);
    if (!styled) {
      styled = styleOverlayBlock(block, rect);
      styledRows.set(block, styled);
    }
    return styled;
  });
});
const hasTextBlockLayout = computed(() => textBlocks.value.length > 0 || Boolean(alignedVision.value));
const startTiming = useResultTiming(() => workflowGeneration.value, () => phase.value, () =>
  hasReadableResult.value && !showsOriginal.value && (!hasTextBlockLayout.value || visibleOverlayBlocks.value.length > 0),
  () => visionLayout.value ? (visionLayout.value.partial && !localPreview.value ? "layout_partial" : "layout_original") :
    compactVision.value ? "layout_compact" : "layout_card", () => resultPanelRef.value);

const hasTranslatedOverlay = computed(
  () => hasTextBlockLayout.value
);

const showsTranslatedOverlay = computed(
  () => hasTranslatedOverlay.value && phase.value !== "error"
);

const preservesSourcePreview = computed(
  () =>
    showsTranslatedOverlay.value ||
    phase.value === "processing" ||
    (phase.value === "streaming" && !displayedTranslation.value)
);

// The frozen frame is painted as one object-fill canvas. Use exactly the
// same pixel rectangle for the badge, OCR/vision, editor, retries and copies.
function canvasRegion(rect: Rect): Rect | null {
  const canvas = canvasRef.value;
  if (!canvas) return null;
  return mapCssRectToImageRect(rect, canvas.getBoundingClientRect(), canvas);
}

const selectionPixels = computed(() => selection.value && canvasRegion(selection.value));

const selectionStyle = computed(() => {
  const rect = selection.value;
  if (!rect) {
    return {};
  }

  return {
    left: `${rect.x}px`,
    top: `${rect.y}px`,
    width: `${rect.width}px`,
    height: `${rect.height}px`
  };
});

const selectionBadgeStyle = computed(() => {
  const rect = selection.value;
  if (!rect) {
    return {};
  }

  const point = selectionBadgePosition(rect, viewport, transferHint.value ? {width: 260, height: 24} : undefined);
  return {
    left: `${point.x}px`,
    top: `${point.y}px`
  };
});

const unsubs: Array<() => void> = [];

onMounted(async () => {
  window.addEventListener("resize", updateViewport);
  window.addEventListener("keydown", onKeyDown);
  window.addEventListener("keyup", onKeyUp);
  window.addEventListener("blur", releaseOriginalPreview);
  if (typeof globalThis.ResizeObserver === "function") {
    resultActionsResizeObserver = new ResizeObserver(measureResultActions);
  }

  unsubs.push(
    onBackendEvent<CapturePayload>("capture-start", async (payload) => {
      await startCapture(payload);
    }),
    onBackendEvent<GenerationEvent>("ocr-start", (payload) => {
      if (!isActiveWorkflow(payload) || phase.value === "streaming") {
        return;
      }
      phase.value = "processing";
    }),
    onBackendEvent<TextRegionsEvent>("text-regions", payload => {
      if (!isActiveWorkflow(payload)) return;
      if (payload.source === "image") {
        if (usesImageInput.value && payload.blocks?.length) {
          // The next band has its own translation. Never merge its first
          // line back into the last paragraph already visible above it.
          visionSplit.value = draftLayout.value && payload.blocks.length > visionBoxes.value.length
            ? visionBoxes.value.length : 0;
          visionBoxes.value = payload.blocks;
        }
        return;
      }
      textBlocks.value = payload.blocks ?? [];
      sourceText.value = payload.text ?? "";
    }),
    onBackendEvent<OCRResultEvent>("ocr-result", (payload) => {
      if (!isActiveWorkflow(payload)) {
        return;
      }
      textBlocks.value = payload.blocks ?? [];
      sourceText.value = payload.text ?? "";
    }),
    onBackendEvent<TranslationDirectionEvent>("translation-direction", (payload) => {
      if (!isActiveWorkflow(payload) || manualDirection.value) {
        return;
      }
      if (payload.direction !== "auto") translationDirection.value = payload.direction;
    }),
    onBackendEvent<GenerationEvent>("translation-start", (payload) => {
      if (!isActiveWorkflow(payload)) {
        return;
      }
      phase.value = "streaming";
    }),
    onBackendEvent<TranslationPreviewEvent>("translation-preview", (payload) => {
      if (!isActiveWorkflow(payload) || (!localPreview.value && cleanTranslationText.value)) return;
      // Keep the complete draft visible while the final stream accumulates separately.
      if ("rows" in payload) {
        if (!usesImageInput.value || payload.rows.length !== visionBoxes.value.length) return;
        if (!manualDirection.value && payload.direction !== "auto") translationDirection.value = payload.direction;
        const next = anchorVision(draftLayout.value, visionDocument(visionBoxes.value, visionRegions.value, "", translationDirection.value,
          false, textMeasurer(), payload.rows, true), textMeasurer());
        if (!next) return;
        draftLayout.value = next;
        draftRows.value = payload.rows;
        localPreview.value = next.blocks.map(block => block.text).join("\n");
      } else {
        if (localPreview.value || !payload.token.trim()) return;
        draftLayout.value = layoutVisionText(payload.token, false);
        localPreview.value = payload.token;
      }
      phase.value = "streaming";
    }),
    onBackendEvent<TranslationTokenEvent>("translation-token", (payload) => {
      if (!isActiveWorkflow(payload)) {
        return;
      }
      queueTranslationText(payload.token);
      phase.value = "streaming";
    }),
    onBackendEvent<GenerationEvent>("translation-done", (payload) => {
      if (!isActiveWorkflow(payload)) {
        return;
      }
      flushTranslationText();
      if (localPreview.value && !translationText.value.trim()) {
        phase.value = "partial";
        return;
      }
      localPreview.value = "";
      phase.value = "done";
      if (cleanTranslationText.value) previousResult.value = null;
      if (savedConfig.autoCopy && cleanTranslationText.value) void copyResult(false);
    }),
    onBackendEvent<WorkflowErrorPayload>("workflow-error", (payload) => {
      if (!isCurrentGeneration(payload)) {
        return;
      }
      if ((payload.stage === "ocr" || payload.stage === "translation") && !isResultBusy.value) return;
      flushTranslationText();
      if (payload.stage === "translation" && displayedTranslation.value.trim()) {
        errorMessage.value = payload.message;
        phase.value = "partial";
        return;
      }
      errorMessage.value = payload.message.includes("Thai OCR unavailable") && settingsLocale.value !== "en"
        ? "泰语识别包不可用。请使用随附的 RapidOCR，在设置 → 翻译设置中选择“泰语 + 英文”或“自动”并保存下载。"
        : payload.message;
      phase.value = "error";
    }),
    onBackendEvent("settings-open", async () => {
      replyOpen.value = false;
      extensionOpen.value = false;
      sourceText.value = "";
      invalidatePendingCaptureLoad();
      releaseCaptureResources();
      capture.value = null;
      resultRect.value = null;
      selection.value = null;
      textBlocks.value = [];
      resetTranslationText();
      errorMessage.value = "";
      copied.value = false;
      copiedImage.value = false;
  expandedTranslation.value = false;
      screenshotNotice.value = "";
      lastImageRegion.value = null;
      workflowGeneration.value += 1;
      phase.value = "idle";
      const wasOpen = settingsOpen.value;
      if (!wasOpen) {
        discardSettingsDraft();
        settingsError.value = "";
      }
      settingsOpen.value = true;
      const session = settingsSession;
      await nextTick();
      if (!settingsOpen.value || session !== settingsSession) return;
      await showSettingsWindow();
      if (!settingsOpen.value || session !== settingsSession) return;
      void loadEnvironmentStatus();
      if (!wasOpen) void loadAutoStart();
      void loadVersion();
    })
  );

  try {
    await frontendReady();
    Object.assign(savedConfig, await loadConfig());
    Object.assign(config, savedConfig);
  } catch (error) {
    settingsError.value = error instanceof Error ? error.message : "Failed to load settings";
  } finally {
    configLoading.value = false;
  }
});

onBeforeUnmount(() => {
  invalidatePendingCaptureLoad();
  releaseCaptureResources();
  historyLoadSequence += 1;
  if (historyCopyTimer !== null) window.clearTimeout(historyCopyTimer);
  resetTranslationText();
  window.removeEventListener("resize", updateViewport);
  window.removeEventListener("keydown", onKeyDown);
  window.removeEventListener("keyup", onKeyUp);
  window.removeEventListener("blur", releaseOriginalPreview);
  releaseOriginalPreview();
  resultActionsResizeObserver?.disconnect();
  resultActionsResizeObserver = null;
  detachCaptureDragListeners();
  for (const unsub of unsubs) {
    unsub();
  }
});

function updateViewport(): void {
  viewport.width = window.innerWidth;
  viewport.height = window.innerHeight;
  void nextTick(measureResultActions);
  const canvas = canvasRef.value;
  if (!canvas) return;
  const region = lastImageRegion.value;
  const rect = capture.value?.selectedText ? nativeSelectionRect()
    : region && mapImageRectToCssRect(region, canvas, canvas.getBoundingClientRect());
  if (!rect) return;
  if (phase.value === "editing") selection.value = rect;
  if (resultRect.value) resultRect.value = rect;
  if (replyOpen.value) replyAnchor.value = rect;
}

function isCurrentGeneration(payload: { generation?: number }): boolean {
  return closingCaptureSequence.value !== captureLoadSequence &&
    (typeof payload.generation !== "number" || payload.generation === workflowGeneration.value);
}

function isActiveWorkflow(payload: { generation?: number }): boolean {
  // A terminal result also closes its generation to delayed metadata/tokens.
  return isCurrentGeneration(payload) && isResultBusy.value;
}

function holdOriginalWithPointer(event: PointerEvent): void {
  if (event.button !== 0 || event.isPrimary === false || !canViewOriginal.value) return;
  event.preventDefault();
  originalPointer.value = event.pointerId;
}

function releaseOriginalPointer(event: PointerEvent): void {
  if (event.pointerId === originalPointer.value) originalPointer.value = null;
}

function releaseOriginalPreview(): void {
  originalPointer.value = null;
  originalPreviewHeld.value = false;
}

function onKeyUp(event: KeyboardEvent): void {
  if (event.code === "Space" || event.key === " ") originalPreviewHeld.value = false;
}

function onKeyDown(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229) return;
  if (settingsOpen.value && !shortcutRecording.value && (event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    if (!settingsSaving.value) settingsScrollRef.value?.closest("form")?.requestSubmit();
    return;
  }
  if (replyOpen.value) {
    if (event.key === "Escape") {event.preventDefault();closeReply();}
    return;
  }
  if (extensionOpen.value || document.querySelector("[data-extension-workbench]")) {
    if(event.key === "Escape") {event.preventDefault(); closeResultTools();}
    return;
  }
  if (settingsOpen.value) {
    if (event.key === "Escape") {
      event.preventDefault();
      void closeSettings();
    }
    return;
  }
  const target = event.target instanceof Element ? event.target : null;
  if (target?.closest('input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="textbox"]')) return;
  if ((event.code === "Space" || event.key === " ") && canViewOriginal.value &&
      !event.ctrlKey && !event.metaKey && !event.altKey && !event.shiftKey && !target?.closest("button, a[href]")) {
    event.preventDefault();
    if (!event.repeat) originalPreviewHeld.value = true;
    return;
  }
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey &&
      !event.repeat && hasReadableResult.value && !isResultBusy.value) {
    event.preventDefault();
    void copyResult();
    return;
  }
  if (event.key === "Escape" && (isCaptureActive() || resultRect.value)) {
    event.preventDefault();
    if (expandedTranslation.value) {
      closeFullTranslation();
      return;
    }
    void cancelCapture();
  }
}

async function startCapture(payload: CapturePayload): Promise<void> {
  if (payload.mode === "reply" && !configLoading.value) {
    void warmReply(rememberedReplyScene(), savedConfig.directImageInput ? "image" : "ocr").catch(() => {});
  }
  translationInputOverride.value = undefined;
  ocrOverride.value = undefined;
  replyOpen.value = false;
  extensionOpen.value=false;sourceText.value="";
  invalidatePendingCaptureLoad();
  const sequence = captureLoadSequence;
  closingCaptureSequence.value = null;
  releaseCaptureResources();
  discardSettingsDraft();
  settingsOpen.value = false;
  // The canvas owns the frozen pixels after decoding; avoid retaining the PNG
  // string/asset URL for the entire translation or editor session.
  capture.value = { ...payload, image: "" };
  dragStart.value = null;
  selection.value = null;
  resultRect.value = null;
  textBlocks.value = [];
  resetTranslationText();
  errorMessage.value = "";
  copied.value = false;
  copiedImage.value = false;
  expandedTranslation.value = false;
  screenshotNotice.value = "";
  manualDirection.value = false;
  translationDirection.value = savedConfig.autoDirection ? "to-zh" : savedConfig.targetLanguage;
  lastImageRegion.value = null;
  workflowGeneration.value += 1;
  phase.value = "loading";

  try {
    await nextTick();
    if (sequence !== captureLoadSequence) {
      return;
    }

    const drawn = await drawCapture(payload, sequence);
    if (!drawn || sequence !== captureLoadSequence) {
      return;
    }

    phase.value = payload.selectedText ? "processing" : "ready";
    await nextTick();
    if (sequence !== captureLoadSequence) return;
    if (!await showCaptureWindow(payload.captureId)) return;
    if (sequence !== captureLoadSequence) return;
    if (payload.selectedText) {
      await nextTick();
      await submitNativeSelection(sequence);
    }
  } catch (error) {
    if (sequence !== captureLoadSequence) return;
    capture.value = null;
    errorMessage.value = error instanceof Error ? error.message : "Failed to display captured image";
    const width = Math.min(360, Math.max(48, viewport.width - 32));
    resultRect.value = { x: (viewport.width - width) / 2, y: Math.max(16, (viewport.height - 160) / 2), width, height: 160 };
    phase.value = "error";
    await nextTick();
    if (sequence !== captureLoadSequence) return;
    await showCaptureWindow(payload.captureId).catch(() => {});
  }
}

async function drawCapture(payload: CapturePayload, sequence: number): Promise<boolean> {
  const controller = new AbortController();
  captureImageAbort = controller;
  let image: HTMLImageElement | null = null;
  try {
    image = await loadCaptureImage(payload.image, controller.signal);
    if (!image || sequence !== captureLoadSequence) return false;
    const canvas = canvasRef.value;
    if (!canvas) return false;
    canvas.width = image.naturalWidth || payload.width;
    canvas.height = image.naturalHeight || payload.height;
    const context = canvas.getContext("2d", { willReadFrequently: true });
    if (!context) throw new Error("Canvas 2D context is unavailable");
    context.drawImage(image, 0, 0, canvas.width, canvas.height);
    return true;
  } finally {
    image?.removeAttribute("src");
    if (captureImageAbort === controller) captureImageAbort = null;
  }
}

function nativeSelectionRect(): Rect | null {
  const native = capture.value?.selectedText;
  const bounds = canvasRef.value?.getBoundingClientRect();
  if (!native || !bounds || bounds.width <= 0 || bounds.height <= 0) return null;
  return { x: native.x * bounds.width, y: native.y * bounds.height, width: native.width * bounds.width, height: native.height * bounds.height };
}

async function submitNativeSelection(sequence: number): Promise<void> {
  const native = capture.value?.selectedText;
  const rect = nativeSelectionRect();
  if (!native || !rect || sequence !== captureLoadSequence) return;
  startTiming("selection", "selection");
  resultRect.value = rect;
  textBlocks.value = native.blocks;
  phase.value = "streaming";
  const generation = workflowGeneration.value;
  try {
    await translateSelection(native.id, directionForRequest(), generation);
  } catch (error) {
    if (generation !== workflowGeneration.value) return;
    errorMessage.value = error instanceof Error ? error.message : "Unable to translate selected text";
    phase.value = "error";
  }
}

function invalidatePendingCaptureLoad(): void {
  captureLoadSequence += 1;
  captureImageAbort?.abort();
  captureImageAbort = null;
}

function releaseCaptureResources(): void {
  releaseCanvas(canvasRef.value);
  sampledPaletteCache.clear();
  measureOverlayText = undefined;
  closeResultTools();
}

function closeResultTools(): void {
  extensionOpen.value = false;
  extensionImage.value = "";
  extensionTranslatedImage.value = "";
}

function pointerPosition(event: MouseEvent) {
  const target = captureLayerRef.value ?? (event.currentTarget as HTMLElement);
  const rect = target.getBoundingClientRect();
  const bounds = { width: rect.width, height: rect.height };
  const point = clampPointToBounds({ x: event.clientX - rect.left, y: event.clientY - rect.top }, bounds);
  return { point, bounds };
}

function dragRect(event: MouseEvent): Rect {
  const start = dragStart.value!;
  const { point, bounds } = pointerPosition(event);
  // A DPI change can resize the window between mouse-down and release.
  return normalizeRect({
    x: start.point.x * bounds.width / start.bounds.width,
    y: start.point.y * bounds.height / start.bounds.height
  }, point);
}

function onMouseDown(event: MouseEvent): void {
  if (event.button !== 0 || phase.value !== "ready") {
    return;
  }

  const start = pointerPosition(event);
  if (start.bounds.width <= 0 || start.bounds.height <= 0) return;
  attachCaptureDragListeners();
  dragStart.value = start;
  selection.value = normalizeRect(start.point, start.point);
  phase.value = "drawing";
}

function onMouseMove(event: MouseEvent): void {
  if (phase.value !== "drawing" || !dragStart.value) {
    return;
  }

  selection.value = dragRect(event);
}

async function onMouseUp(event: MouseEvent): Promise<void> {
  if (phase.value !== "drawing" || !dragStart.value) {
    return;
  }

  detachCaptureDragListeners();
  const rect = dragRect(event);
  selection.value = rect;
  dragStart.value = null;

  const pixels = selectionPixels.value;
  if (!isUsableSelection(rect) || !pixels || pixels.width <= 0 || pixels.height <= 0) {
    selection.value = null;
    phase.value = "ready";
    return;
  }

  const captureId = capture.value?.captureId;
  const imageRect: SelectionRegion = captureId === undefined ? pixels : { ...pixels, captureId };
  lastImageRegion.value = imageRect;
  if (capture.value?.mode === "screenshot") {
    phase.value = "editing";
    return;
  }

  if (capture.value?.mode !== "reply") startTiming(resultMode.value, "release");
  await submitSelection(rect, imageRect);
}

function attachCaptureDragListeners(): void {
  window.addEventListener("mousemove", onMouseMove);
  window.addEventListener("mouseup", onMouseUp);
}

function detachCaptureDragListeners(): void {
  window.removeEventListener("mousemove", onMouseMove);
  window.removeEventListener("mouseup", onMouseUp);
}

async function submitSelection(rect: Rect, imageRect: SelectionRegion): Promise<void> {
  const generation = workflowGeneration.value;
  if (capture.value?.mode === "reply") {
    selection.value = null;
    phase.value = "done";
    replySource.value = "";
    replyRegion.value = imageRect;
    replyAnchor.value = rect;
    replySequence.value++;
    replyOpen.value = true;
    return;
  }

  resultRect.value = rect;
  selection.value = null;
  textBlocks.value = [];
  resetTranslationText();
  errorMessage.value = "";
  copied.value = false;
  copiedImage.value = false;
  expandedTranslation.value = false;
  phase.value = "processing";

  try {
    // Let Vue paint the OCR indicator before the backend crop runs, keeping
    // the interaction task free. The backend crops the captured frame with
    // the same DPI mapping, so no PNG crosses the Wails bridge.
    await nextTick();
    if (generation !== workflowGeneration.value) return;
    await translateRegion(imageRect, directionForRequest(), generation);
  } catch (error) {
    if (generation !== workflowGeneration.value) return;
    errorMessage.value = error instanceof Error ? error.message : String(error || "Failed to process selection");
    phase.value = "error";
  }
}

function onContextMenu(event: MouseEvent): void {
  if (!isCaptureActive()) {
    return;
  }

  event.preventDefault();
  void cancelCapture();
}

function onMainMouseDown(event: MouseEvent): void {
  if (replyOpen.value) return;
  if (event.button !== 0 || !resultRect.value || settingsOpen.value || isCaptureActive()) {
    return;
  }

  const target = event.target;
  if (target instanceof Node && resultPanelRef.value?.contains(target)) {
    return;
  }

  void restore();
}

function onMainContextMenu(event: MouseEvent): void {
  if (replyOpen.value) return;
  if (!resultRect.value || settingsOpen.value || isCaptureActive()) {
    return;
  }

  event.preventDefault();
  void restore();
}

function isCaptureActive(): boolean {
  return phase.value === "loading" || phase.value === "ready" || phase.value === "drawing" || phase.value === "editing";
}

async function cancelCapture(): Promise<void> {
  if (closingCaptureSequence.value === captureLoadSequence) return;
  invalidatePendingCaptureLoad();
  const sequence = captureLoadSequence;
  closingCaptureSequence.value = sequence;
  workflowGeneration.value += 1;
  flushTranslationText();
  detachCaptureDragListeners();
  dragStart.value = null;
  // Keep the frozen pixels in place until the native window is hidden. A slow
  // bridge must not briefly expose an empty fullscreen WebView on close.
  try { await hideWindow(); }
  catch (error) {
    if (sequence === captureLoadSequence) screenshotNotice.value = error instanceof Error ? error.message : "Unable to close capture";
    return;
  } finally {
    if (closingCaptureSequence.value === sequence) closingCaptureSequence.value = null;
  }
  if (sequence !== captureLoadSequence) return;
  releaseCaptureResources();
  replyOpen.value = false;
  sourceText.value = "";
  selection.value = null;
  capture.value = null;
  resultRect.value = null;
  textBlocks.value = [];
  resetTranslationText();
  errorMessage.value = "";
  copied.value = false;
  copiedImage.value = false;
  expandedTranslation.value = false;
  lastImageRegion.value = null;
  screenshotNotice.value = "";
  phase.value = "idle";
}

async function completeScreenshot(dataUrl: string): Promise<void> {
  const generation = workflowGeneration.value;
  if (copyingGeneration.value === generation) return;
  copyingGeneration.value = generation;
  screenshotNotice.value = "正在复制...";
  try {
    await copyImageDataUrl(dataUrl);
    if (generation !== workflowGeneration.value) return;
    await cancelCapture();
  } catch (error) {
    if (generation !== workflowGeneration.value) return;
    screenshotNotice.value = error instanceof Error ? error.message : "复制截图失败";
  } finally {
    if (copyingGeneration.value === generation) copyingGeneration.value = null;
  }
}

async function saveEditedScreenshot(dataUrl: string): Promise<void> {
  const generation = workflowGeneration.value;
  if (savingScreenshotGeneration.value === generation) return;
  savingScreenshotGeneration.value = generation;
  screenshotNotice.value = "正在保存...";
  try {
    const path = await saveScreenshot(dataUrl);
    if (generation !== workflowGeneration.value) return;
    screenshotNotice.value = path ? "截图已保存" : "";
  } catch (error) {
    if (generation !== workflowGeneration.value) return;
    screenshotNotice.value = error instanceof Error ? error.message : "保存截图失败";
  } finally {
    if (savingScreenshotGeneration.value === generation) savingScreenshotGeneration.value = null;
  }
}

// A completed copy may belong to a selection the user has already left.
async function performResultCopy(copy: () => Promise<void>, closeOnSuccess: boolean): Promise<void> {
  const generation = workflowGeneration.value;
  if (copyingGeneration.value === generation) return;
  copyingGeneration.value = generation;
  try {
    await copy();
  } catch (error) {
    if (generation === workflowGeneration.value) {
      screenshotNotice.value = error instanceof TranslationImageTooLarge
        ? (settingsLocale.value === "en" ? error.message : "译文过长，无法生成单张图片。请复制文字。")
        : settingsText.value.copyFailed;
    }
    return;
  } finally {
    if (copyingGeneration.value === generation) copyingGeneration.value = null;
  }
  if (generation !== workflowGeneration.value) return;
  screenshotNotice.value = "";
  if (closeOnSuccess) {
    await restore();
    return;
  }
  // Automatic copying must not dismiss a result before it can be read.
  copied.value = true;
  window.setTimeout(() => {
    if (generation === workflowGeneration.value) copied.value = false;
  }, 1100);
}

async function copyResult(closeOnSuccess = true): Promise<void> {
  const text = cleanTranslationText.value;
  if (!text) return;
  await performResultCopy(() => copyText(text), closeOnSuccess);
}

async function copyOcrText(): Promise<void> {
  const text = sourceText.value || textBlocks.value.map((block) => block.text).join("\n").trim();
  if (!text) {
    return;
  }
  const generation = workflowGeneration.value;
  try {
    await copyText(text);
    if (generation === workflowGeneration.value) screenshotNotice.value = settingsText.value.copied;
  } catch {
    if (generation === workflowGeneration.value) screenshotNotice.value = settingsText.value.copyFailed;
  }
}

async function copyTranslatedImage(): Promise<void> {
  return copyResultImage(false);
}

async function copyResultImage(fullText: boolean): Promise<void> {
  await performResultCopy(async () => {
    const dataUrl = renderTranslatedSelectionImage(fullText);
    if (!dataUrl) throw new Error("No translated image is available");
    await copyImageDataUrl(dataUrl);
  }, true);
}

type ResultAction = { target?: AppConfig["targetLanguage"]; input?: "image" | AppConfig["ocrLanguage"]; refresh?: boolean };

function snapshotResult() {
  return {
    raw: translationText.value, blocks: textBlocks.value, source: sourceText.value,
    direction: translationDirection.value, manual: manualDirection.value,
    mode: translationInputOverride.value, language: ocrOverride.value
  };
}

function restorePreviousResult(): void {
  const saved = previousResult.value;
  if (!saved || isResultBusy.value) return;
  workflowGeneration.value++;
  resetTranslationText(true);
  translationText.value = saved.raw;
  textBlocks.value = saved.blocks;
  sourceText.value = saved.source;
  translationDirection.value = saved.direction;
  manualDirection.value = saved.manual;
  translationInputOverride.value = saved.mode;
  ocrOverride.value = saved.language;
  errorMessage.value = "";
  screenshotNotice.value = "";
  copied.value = copiedImage.value = expandedTranslation.value = false;
  phase.value = "done";
  previousResult.value = null;
}

function reverseTranslationDirection(): Promise<void> {
  return rerunTranslation({target: alternateTarget.value});
}

function retryProcessing(): Promise<void> {
  return rerunTranslation({});
}

function retryWithOCR(): void {
  if (canRetryWithOCR.value) void rerunTranslation({input: savedConfig.ocrLanguage});
}

async function rerunTranslation(action: ResultAction): Promise<void> {
  if (!hasResultSource.value || isResultBusy.value || (action.input && !lastImageRegion.value)) return;
  if (phase.value === "done" && cleanTranslationText.value) previousResult.value = snapshotResult();
  if (action.target) {
    manualDirection.value = true;
    translationDirection.value = action.target;
  }
  if (action.input) {
    translationInputOverride.value = action.input === "image" ? "image" : "ocr";
    ocrOverride.value = action.input === "image" || action.input === savedConfig.ocrLanguage ? undefined : action.input;
  }
  const generation = ++workflowGeneration.value;
  startTiming(resultMode.value, "retry");
  textBlocks.value = [];
  sourceText.value = "";
  resetTranslationText(true);
  errorMessage.value = screenshotNotice.value = "";
  copied.value = copiedImage.value = expandedTranslation.value = false;
  phase.value = action.target ? "streaming" : "processing";
  try {
    await runProcessing(directionForRequest(), generation, action.refresh);
  } catch (error) {
    if (generation !== workflowGeneration.value) return;
    errorMessage.value = error instanceof Error ? error.message : String(error || "Failed to retry");
    phase.value = "error";
  }
}

async function runProcessing(direction: TranslationDirection, generation: number, refresh = false): Promise<void> {
  if (capture.value?.selectedText) {
    phase.value = "streaming";
    textBlocks.value = capture.value.selectedText.blocks;
    const id = capture.value.selectedText.id;
    if (refresh) await translateSelection(id, direction, generation, true);
    else await translateSelection(id, direction, generation);
    return;
  }
  if (lastImageRegion.value) {
    const region = { ...lastImageRegion.value, ...(refresh && { refresh }), ...(ocrOverride.value && { ocrLanguage: ocrOverride.value }) };
    if (translationInputOverride.value) await translateRegion(region, direction, generation, translationInputOverride.value);
    else await translateRegion(region, direction, generation);
    return;
  }
  throw new Error("No selection source is available");
}

function directionForRequest(): TranslationDirection {
  if (savedConfig.autoDirection && !manualDirection.value) {
    return "auto";
  }
  return translationDirection.value;
}

function renderTranslatedSelectionImage(fullText = false): string | null {
  const sourceCanvas = canvasRef.value;
  const rect = resultRect.value;
  if (!sourceCanvas || !rect) {
    return null;
  }

  const imageRect = lastImageRegion.value ?? canvasRegion(rect);
  if (!imageRect || imageRect.width <= 0 || imageRect.height <= 0) {
    return null;
  }

  const card = fullText
    ? layoutPlainTranslation(cleanTranslationText.value, Math.max(420, Math.min(880, rect.width)), textMeasurer())
    : alignedVision.value ? null : plainTranslationCard.value;
  if (card) {
    return renderPlainTranslationImage(card, Math.min(imageRect.width / rect.width, imageRect.height / rect.height));
  }
  const target = document.createElement("canvas");
  target.width = imageRect.width;
  target.height = imageRect.height;
  const context = target.getContext("2d");
  if (!context) return null;
  context.drawImage(sourceCanvas, imageRect.x, imageRect.y, imageRect.width, imageRect.height, 0, 0, target.width, target.height);
  context.save();
  context.scale(imageRect.width / rect.width, imageRect.height / rect.height);
  for(const mask of visibleNativeBackdrops.value) {
    context.fillStyle=mask.background;
    context.fillRect(mask.rect.x,mask.rect.y,mask.rect.width,mask.rect.height);
  }
  context.restore();
  paintTranslationOverlay(context, visibleOverlayBlocks.value, imageRect.width / rect.width, imageRect.height / rect.height);
  return encodeTemporaryPNG(target);
}

function openResultTools(): void {
 const canvas=canvasRef.value, rect=resultRect.value;if(!canvas || !rect)return;
 try {
 const imageRect = lastImageRegion.value ?? canvasRegion(rect);
 if (!imageRect || !imageRect.width || !imageRect.height) return;
 const cropped=document.createElement("canvas");cropped.width=imageRect.width;cropped.height=imageRect.height;
 const ctx=cropped.getContext("2d");if(!ctx)return;
 ctx.drawImage(canvas,imageRect.x,imageRect.y,imageRect.width,imageRect.height,0,0,cropped.width,cropped.height);
 extensionImage.value=encodeTemporaryPNG(cropped);
 extensionTranslatedImage.value=cleanTranslationText.value?renderTranslatedSelectionImage()??"":"";
 extensionOrigin.value={x:(capture.value?.originX??0)+imageRect.x,y:(capture.value?.originY??0)+imageRect.y};
 extensionOpen.value=true;
 }catch(error){screenshotNotice.value=String(error);}
}
async function favoriteHistory(entry:HistoryEntry):Promise<void>{
 if(favoritePending.value)return;favoritePending.value=entry.id;
 try{await setHistoryFavorite(entry.id,!entry.favorite);await loadHistory();}catch(error){settingsError.value=String(error);}finally{favoritePending.value="";}
}
async function exportFavorites():Promise<void>{
 try{await exportMarkdown(libraryMarkdown(historyEntries.value.filter(e=>e.favorite && e.kind!=="learning")));}catch(error){settingsError.value=String(error);}
}
async function restore(): Promise<void> {
  await cancelCapture();
}

function discardSettingsDraft(): void {
  settingsSession += 1;
  Object.assign(config, savedConfig);
  autoStartEnabled.value = savedAutoStart.value;
  autoStartLoading.value = false;
  connectionTestSequence += 1;
  testStatus.value = "idle";
  testMessage.value = "";
}

async function closeSettings(): Promise<void> {
  if (settingsSaving.value) return;
  discardSettingsDraft();
  settingsOpen.value = false;
  shortcutRecording.value = null;
  testStatus.value = "idle";
  testMessage.value = "";
  if (isDesktop) {
    await hideWindow();
  }
}

function openSettings(): void {
  discardSettingsDraft();
  settingsError.value = "";
  settingsOpen.value = true;
  void loadEnvironmentStatus();
  void loadAutoStart();
  void loadVersion();
}

async function loadVersion(): Promise<void> {
  try {
    appVersion.value = await getVersion();
  } catch {
    appVersion.value = "";
  }
}

async function loadAutoStart(): Promise<void> {
  const session = settingsSession;
  autoStartLoading.value = true;
  try {
    const enabled = await isAutoStartEnabled();
    if (session !== settingsSession || !settingsOpen.value) return;
    savedAutoStart.value = enabled;
    autoStartEnabled.value = savedAutoStart.value;
  } catch (error) {
    if (session !== settingsSession || !settingsOpen.value) return;
    settingsError.value = error instanceof Error ? error.message : "Failed to read autostart";
  } finally {
    if (session === settingsSession) autoStartLoading.value = false;
  }
}

async function copyHistoryEntry(entry: HistoryEntry): Promise<void> {
  const sequence = historyLoadSequence;
  try {
    await copyText(bilingualHistoryText(entry, settingsLocale.value));
    if (sequence !== historyLoadSequence || !settingsOpen.value) return;
    copiedHistoryID.value = entry.id;
    if (historyCopyTimer !== null) window.clearTimeout(historyCopyTimer);
    historyCopyTimer = window.setTimeout(() => {
      if (sequence === historyLoadSequence) copiedHistoryID.value = "";
      historyCopyTimer = null;
    }, 1500);
  } catch {
    if (sequence !== historyLoadSequence || !settingsOpen.value) return;
    settingsError.value = settingsText.value.copyFailed;
  }
}

async function loadEnvironmentStatus(): Promise<void> {
  const session = settingsSession;
  envStatus.value = null;
  const status = await getEnvironmentStatus().catch(() => null);
  if (session === settingsSession && settingsOpen.value) envStatus.value = status;
}

async function loadHistory(): Promise<void> {
  if (!settingsOpen.value || settingsSection.value !== "library") return;
  const sequence = ++historyLoadSequence;
  try {
    const entries = await getHistory();
    if (sequence !== historyLoadSequence || !settingsOpen.value || settingsSection.value !== "library") return;
    historyEntries.value = Array.isArray(entries) ? entries : [];
  } catch {
    if (sequence !== historyLoadSequence || !settingsOpen.value || settingsSection.value !== "library") return;
    historyEntries.value = [];
  }
  historyLoaded.value = true;
}

async function clearAllHistory(): Promise<void> {
  try {
    await clearHistory();
    await loadHistory();
  } catch (error) {
    settingsError.value = error instanceof Error ? error.message : "Failed to clear history";
  }
}

async function runConnectionTest(): Promise<void> {
  const sequence = ++connectionTestSequence;
  testStatus.value = "testing";
  testMessage.value = "";
  try {
    await testConnection({ ...config });
    if (sequence !== connectionTestSequence) return;
    testStatus.value = "ok";
    testMessage.value = config.directImageInput
      ? (settingsLocale.value === "en" ? "Streaming and image recognition verified" : "连接成功 · 已验证流式输出和图片识别")
      : (settingsLocale.value === "en" ? "Connected · streaming verified" : "连接成功 · 已验证流式输出");
  } catch (error) {
    if (sequence !== connectionTestSequence) return;
    testStatus.value = "error";
    testMessage.value = error instanceof Error ? error.message : String(error || settingsText.value.connectionFailed);
  }
}

function startShortcutRecording(kind: "translate" | "screenshot" | "reply" = "translate"): void {
  shortcutRecording.value = kind;
}

function cancelShortcutRecording(): void {
  shortcutRecording.value = null;
}

function onShortcutRecorderKeydown(event: KeyboardEvent): void {
  if (!shortcutRecording.value) {
    return;
  }

  event.preventDefault();
  event.stopPropagation();

  if (event.key === "Escape") {
    cancelShortcutRecording();
    return;
  }

  const shortcut = shortcutKeyFromKeyboardEvent(event);
  if (shortcut) {
    if (shortcutRecording.value === "screenshot") {
      config.screenshotShortcutKey = shortcut;
    } else if (shortcutRecording.value === "reply") {
      config.replyShortcutKey = shortcut;
    } else {
      config.shortcutKey = shortcut;
    }
    shortcutRecording.value = null;
  }
}

async function saveSettings(): Promise<void> {
  if (configLoading.value || settingsSaving.value || autoStartLoading.value) return;
  const session = settingsSession;
  settingsError.value = "";
  settingsSaving.value = true;
  try {
    const draft = { ...config };
    const autoStart = autoStartEnabled.value;
    await saveConfig(draft, autoStart);
    Object.assign(savedConfig, draft);
    savedAutoStart.value = autoStart;
    settingsSaving.value = false;
    if (session !== settingsSession || !settingsOpen.value) {
      // A reopened form stayed disabled while this save was pending. Refresh
      // its draft and invalidate OS reads started before the save completed.
      if (settingsOpen.value) discardSettingsDraft();
      return;
    }
    await closeSettings();
  } catch (error) {
    settingsSaving.value = false;
    if (session === settingsSession && settingsOpen.value) {
      settingsError.value = error instanceof Error ? error.message : String(error || "Failed to save settings");
    }
  }
}

function closeReply(): void {
  if (capture.value?.mode === "reply") void cancelCapture();
  else replyOpen.value = false;
}

function replyFromResult(): void {
  if (!resultRect.value || (!sourceText.value.trim() && !lastImageRegion.value)) return;
  replySource.value = sourceText.value;
  replyRegion.value = lastImageRegion.value ?? undefined;
  replyAnchor.value = resultRect.value;
  replySequence.value++;
  replyOpen.value = true;
}
</script>

<template>
  <main
    class="relative h-full w-full overflow-hidden bg-transparent"
    :inert="closingCaptureSequence === captureLoadSequence"
    :class="resultDark ? 'dark text-slate-50' : 'text-slate-950'"
    @mousedown="onMainMouseDown"
    @contextmenu="onMainContextMenu"
  >
    <section
      v-if="!isDesktop && phase === 'idle'"
      class="absolute inset-0 flex items-center justify-center bg-[radial-gradient(circle_at_20%_20%,rgba(16,185,129,0.20),transparent_30%),radial-gradient(circle_at_80%_30%,rgba(37,99,235,0.18),transparent_34%),linear-gradient(135deg,#f8fafc,#eef2ff_45%,#ecfdf5)] p-5"
    >
      <div class="w-full max-w-sm rounded-lg border border-white/70 bg-white/85 p-5 shadow-floating backdrop-blur-md">
        <div class="mb-5 flex items-center justify-between">
          <div>
            <div class="text-xl font-semibold tracking-normal text-slate-950">snapTrans</div>
            <div class="mt-1 text-sm text-slate-500">Instant capture translation</div>
          </div>
          <button
            class="inline-flex h-11 w-11 items-center justify-center rounded-md bg-slate-950 text-white shadow-sm transition hover:bg-slate-800"
            type="button"
            title="Capture"
            aria-label="Capture"
            @click="triggerCapture"
          >
            <Camera class="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
        <button type="button" class="settings-secondary-button mb-4" @click="triggerScreenshot">{{settingsLocale==='en'?'Screenshot & annotate':'截图与涂鸦'}}</button>
        <button type="button" class="settings-secondary-button mb-4 ml-2" data-testid="trigger-reply" @click="triggerReply"><MessageSquare class="h-4 w-4" />{{ settingsLocale === 'en' ? 'Capture & reply' : '截图回复' }}</button>
        <div class="grid grid-cols-3 gap-2">
          <div class="h-12 rounded-md bg-emerald-500/15" />
          <div class="h-12 rounded-md bg-blue-500/15" />
          <div class="h-12 rounded-md bg-slate-900/10" />
        </div>
      </div>
    </section>

    <button
      v-if="!isDesktop && phase === 'idle'"
      class="absolute right-4 top-4 z-30 hidden h-10 w-10 items-center justify-center rounded-md border border-white/40 bg-white/90 text-slate-900 shadow-floating backdrop-blur transition hover:bg-white"
      type="button"
      title="Capture"
      aria-label="Capture"
      @click="triggerCapture"
    >
      <Camera class="h-5 w-5" aria-hidden="true" />
    </button>

    <button
      v-if="phase === 'idle' && !settingsOpen"
      class="absolute right-4 top-16 z-30 inline-flex h-10 w-10 items-center justify-center rounded-md border border-white/40 bg-white/80 text-slate-900 shadow-floating backdrop-blur transition hover:bg-white dark:border-slate-600/70 dark:bg-slate-900/80 dark:text-slate-100"
      type="button"
      title="Settings"
      aria-label="Settings"
      @click="openSettings"
    >
      <Settings class="h-5 w-5" aria-hidden="true" />
    </button>

    <section
      v-if="capture"
      ref="captureLayerRef"
      class="absolute inset-0 z-10 select-none"
      :class="[
        phase === 'ready' || phase === 'drawing' ? 'cursor-crosshair' : 'cursor-default',
        phase === 'loading' ? 'pointer-events-none opacity-0' : 'opacity-100'
      ]"
      @mousedown.left="onMouseDown"
      @mousemove="onMouseMove"
      @mouseup.left="onMouseUp"
      @contextmenu="onContextMenu"
    >
      <canvas ref="canvasRef" class="h-full w-full object-fill" />
      <div
        v-if="phase === 'ready'"
        data-testid="capture-hint"
        role="status"
        class="capture-hint pointer-events-none absolute bottom-8 left-1/2 z-20 flex max-w-[calc(100vw-32px)] -translate-x-1/2 items-center gap-3 rounded-xl border border-white/15 bg-slate-950/90 px-4 py-3 text-white shadow-lg"
      >
        <Camera class="h-4 w-4 shrink-0 text-emerald-300" aria-hidden="true" />
        <span class="text-xs font-medium leading-5">{{ captureHint }}</span>
        <span v-if="transferHint" class="shrink-0 text-xs text-emerald-300">{{ transferHint }}</span>
        <span class="h-4 w-px shrink-0 bg-white/20" aria-hidden="true" />
        <span class="flex shrink-0 items-center gap-1.5 text-[11px] text-slate-300"><kbd class="rounded border border-white/25 px-1.5 py-0.5 font-sans text-[10px]">Esc</kbd>{{ settingsLocale === 'en' ? 'Cancel' : '取消' }}</span>
      </div>
      <div v-if="capture.notice && phase === 'ready'" role="status" class="absolute left-1/2 top-5 max-w-[90vw] -translate-x-1/2 rounded-lg bg-slate-900/90 px-4 py-2 text-sm text-white">{{ capture.notice }}</div>
      <div
        v-if="selection && phase !== 'editing'"
        class="pointer-events-none absolute border-2 border-emerald-300 bg-emerald-200/5 shadow-[0_0_0_9999px_rgba(2,6,23,0.18)] outline outline-1 outline-white/90"
        :style="selectionStyle"
      />
      <div
        v-if="selection && phase === 'drawing' && selection.width > 0 && selection.height > 0"
        class="pointer-events-none absolute z-20 rounded-md bg-slate-950/80 px-2 py-1 font-mono text-xs font-medium tabular-nums text-white shadow-lg backdrop-blur-sm"
        :style="selectionBadgeStyle"
      >
        <span data-testid="selection-size">{{ selectionPixels?.width }} × {{ selectionPixels?.height }}</span>
        <span v-if="transferHint" data-testid="transfer-hint" class="ml-2 font-sans text-emerald-300">{{ transferHint }}</span>
      </div>
    </section>

    <ScreenshotEditor
      v-if="phase === 'editing' && capture && selection && canvasRef && lastImageRegion"
      :source-canvas="canvasRef"
      :image-rect="lastImageRegion"
      :capture="capture"
      :busy="copyingGeneration === workflowGeneration || savingScreenshotGeneration === workflowGeneration"
      :rect="selection"
      :features="featureFlags"
      :locale="settingsLocale"
      @cancel="cancelCapture"
      @complete="completeScreenshot"
      @save="saveEditedScreenshot"
    />

    <ExtensionWorkbench v-if="extensionOpen" :features="featureFlags" :locale="settingsLocale" :image="extensionImage" :translated-image="extensionTranslatedImage" :source="sourceText" :translation="cleanTranslationText" :origin="extensionOrigin" @close="closeResultTools" @pinned="restore" />
    <ReplyPanel v-if="replyOpen" :key="replySequence" :source="replySource" :region="replyRegion" :anchor="replyAnchor" :viewport="viewport" :locale="settingsLocale" :direct-image-input="savedConfig.directImageInput && usesImageInput" @close="closeReply" @copied="restore" />
    <div v-if="replyOpen && capture?.mode === 'reply'" class="pointer-events-none absolute z-20 rounded-sm ring-2 ring-emerald-400/80" :style="{left:replyAnchor.x+'px',top:replyAnchor.y+'px',width:replyAnchor.width+'px',height:replyAnchor.height+'px'}" />

    <div
      v-if="phase === 'editing' && screenshotNotice"
      class="pointer-events-none absolute left-1/2 top-5 z-[70] -translate-x-1/2 rounded-lg bg-slate-950/88 px-3 py-2 text-sm font-medium text-white shadow-lg backdrop-blur"
      data-testid="screenshot-notice"
    >
      {{ screenshotNotice }}
    </div>

    <section
      v-if="resultRect"
      ref="resultPanelRef"
      data-testid="result-panel"
      :aria-busy="isResultBusy"
      class="absolute z-20 overflow-visible transition-[box-shadow,background-color] duration-100 ease-out"
      :class="
        showsOriginal || alignedVision || (usesImageInput && showsResultProgress) ? '' : preservesSourcePreview
          ? (capture?.selectedText ? 'rounded-sm' : 'rounded-sm ring-1 ring-emerald-400/70')
          : [compactVision ? 'px-3 py-1' : 'p-3', 'rounded-lg bg-white shadow-[0_3px_14px_rgba(15,23,42,0.10)] ring-1 ring-slate-900/10 dark:bg-[#20242b] dark:ring-white/15']
      "
      :style="[resultStyle, { transition: showsOriginal ? 'none' : undefined }]"
    >
      <div class="contents" :class="{ invisible: showsOriginal }" :aria-hidden="showsOriginal" data-testid="result-content">
      <div
        v-if="showsResultProgress && !usesImageInput"
        data-testid="translation-progress"
        role="status"
        aria-live="polite"
        class="pointer-events-none absolute inset-0 z-30 flex items-center justify-center"
      >
        <div
          data-testid="translation-progress-card"
          class="flex items-center gap-2.5 whitespace-nowrap rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-slate-700 shadow-sm dark:border-white/10 dark:bg-[#20242b] dark:text-slate-100"
        >
          <span class="h-4 w-4 shrink-0 animate-spin rounded-full border-2 border-emerald-400 border-t-transparent" aria-hidden="true" />
          <span class="text-xs font-medium">{{ resultProgressLabel }}</span>
        </div>
      </div>

      <div v-if="phase === 'partial'" data-testid="partial-translation" role="alert"
        class="absolute bottom-full left-0 z-40 mb-2 flex max-w-full flex-wrap items-center gap-3 rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-xs text-amber-900 shadow-sm">
        <span :title="errorMessage">{{ localPreview ? (settingsLocale === 'en' ? 'Local draft · Refinement failed' : '本地快译 · 精译失败') : settingsText.partialTranslation }}</span>
        <button type="button" class="shrink-0 font-semibold underline" aria-label="Retry translation" @click="retryProcessing">{{ settingsText.retry }}</button>
        <button v-if="canRetryWithOCR" type="button" data-testid="retry-with-ocr" class="shrink-0 font-semibold underline" @click="retryWithOCR">{{ settingsLocale === 'en' ? 'Retry with OCR' : '改用 OCR 重试' }}</button>
      </div>
      <div v-if="screenshotNotice && !expandedTranslation" role="status" class="absolute bottom-0 left-0 z-40 rounded bg-slate-900 px-3 py-2 text-xs text-white">{{ screenshotNotice }}</div>
      <template v-if="hasTextBlockLayout && phase !== 'error'">
        <div v-for="mask in visibleNativeBackdrops" :key="'backdrop-'+mask.index" class="pointer-events-none absolute" :style="{left:mask.rect.x+'px',top:mask.rect.y+'px',width:mask.rect.width+'px',height:mask.rect.height+'px',background:mask.background}" />
        <div v-for="block in visibleOverlayBlocks" :key="block.key" v-memo="[block]" class="absolute" data-translation-anchor
          :style="block.style" :title="block.truncated ? block.text : undefined"
          :data-testid="block.kind === 'prose' ? 'translation-line' : 'ocr-block'">
          <span v-for="(line, index) in block.lines" :key="index" class="block shrink-0" :style="{ paddingLeft: (index > 0 ? block.indent : 0) + 'px' }">{{ line }}</span>
        </div>
      </template>

      <template v-else>
        <div
          v-if="phase === 'error'"
          data-testid="result-error"
          class="flex h-full flex-col gap-2 overflow-y-auto overflow-x-hidden break-words whitespace-pre-wrap text-sm leading-6 text-rose-700 dark:text-rose-300"
        >
          <div class="min-h-0 flex-1 [overflow-wrap:anywhere]">{{ errorMessage }}</div>
          <div class="flex flex-wrap gap-2">
            <button type="button" class="inline-flex h-8 items-center gap-1 rounded-md border px-2 text-xs text-slate-700 dark:text-slate-200"
              data-testid="fix-settings" @click="requestSettings">
              <Settings class="h-3.5 w-3.5" />{{ settingsLocale === 'en' ? 'Open settings' : '打开设置' }}
            </button>
            <button v-if="canRetryWithOCR" type="button" data-testid="retry-with-ocr" class="inline-flex h-8 shrink-0 items-center rounded-md bg-emerald-600 px-3 text-xs font-medium text-white hover:bg-emerald-700" @click="retryWithOCR">{{ settingsLocale === 'en' ? 'Retry with OCR' : '改用 OCR 重试' }}</button>
            <button
              class="inline-flex h-8 items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-zinc-900 dark:text-slate-200 dark:hover:bg-zinc-800"
              type="button"
              title="Retry translation"
              aria-label="Retry translation"
              :disabled="!hasResultSource"
              @click="retryProcessing"
            >
              <RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
              Retry
            </button>
            <button
              class="inline-flex h-8 items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-zinc-900 dark:text-slate-200 dark:hover:bg-zinc-800"
              type="button"
              title="Copy original text"
              aria-label="Copy original text"
              :disabled="!textBlocks.length"
              @click="copyOcrText"
            >
              <Copy class="h-3.5 w-3.5" aria-hidden="true" />
              {{ settingsLocale === 'en' ? 'Copy original' : '复制原文' }}
            </button>
          </div>
        </div>

        <div
          v-else
          data-testid="translation-result"
          class="h-full overflow-y-auto whitespace-pre-wrap break-words text-slate-800 dark:text-slate-100"
          :class="compactVision ? 'flex items-center justify-center' : 'pr-1'"
          :style="resultTextStyle"
        >{{ compactVision ?? cleanTranslationText }}</div>
      </template>

      <div v-if="capture?.selectedText && preservesSourcePreview" class="pointer-events-none absolute inset-0 z-20 rounded-sm ring-1 ring-emerald-400/70" />
      <FullTranslation v-if="expandedTranslation" :text="cleanTranslationText" :english="settingsLocale === 'en'"
        :busy="isResultBusy || copyingGeneration === workflowGeneration" :notice="screenshotNotice"
        @close="closeFullTranslation" @image="copyResultImage(true)" @copy="copyResult()" />
      </div>
      <div
        ref="resultActionsRef" :inert="expandedTranslation"
        role="group"
        :aria-label="settingsLocale === 'en' ? 'Translation actions' : '译文操作'"
        class="result-toolbar absolute flex w-max flex-wrap items-center gap-0.5 rounded-xl border border-slate-200 bg-white p-1 shadow-[0_2px_5px_rgba(15,23,42,0.05),0_6px_18px_rgba(15,23,42,0.10)] dark:border-white/15 dark:bg-[#20242b]"
        :style="resultActionsStyle"
        data-testid="result-actions" data-translation-anchor
      >
        <div v-if="usesImageInput || (localPreview && isResultBusy)" class="flex shrink-0 items-center justify-center whitespace-nowrap"
          :class="usesImageInput ? (settingsLocale === 'en' ? 'w-[168px]' : 'w-[124px]') : ''">
        <span v-if="localPreview && isResultBusy" role="status" data-testid="local-preview-status"
          class="mx-1 inline-flex h-6 items-center gap-1.5 whitespace-nowrap rounded-md bg-teal-50 px-2 text-xs font-medium text-teal-800 dark:bg-teal-400/10 dark:text-teal-200">
          <span class="h-1.5 w-1.5 rounded-full bg-teal-600 dark:bg-teal-300" aria-hidden="true" />
          {{ settingsLocale === 'en' ? 'Local draft · Refining…' : '本地快译 · 精译中' }}
        </span>
        <span v-else-if="phase === 'done' && visionLayout?.partial" role="status" data-testid="layout-partial"
          class="px-2 text-xs text-amber-800 dark:text-amber-300">
          {{ visionLayout.usedDraft ? (settingsLocale === 'en' ? 'Some drafts retained' : '部分保留快译') :
             (settingsLocale === 'en' ? 'Some text not placed' : '部分内容未对齐') }}
        </span>
        <span v-else-if="isResultBusy" role="status" data-testid="translation-progress"
          class="text-xs text-slate-600 dark:text-slate-300">{{ resultProgressLabel }}</span>
        <span v-else-if="phase === 'done'" role="status" class="text-xs font-medium text-teal-800 dark:text-teal-200">
          {{ settingsLocale === 'en' ? 'Translated' : '翻译完成' }}
        </span>
        </div>
        <button v-if="previousResult && !isResultBusy" type="button" data-testid="restore-result"
          class="h-8 rounded-md px-2 text-xs font-medium text-emerald-700 hover:bg-emerald-50 dark:text-emerald-300 dark:hover:bg-emerald-950" @click="restorePreviousResult">
          {{ settingsLocale === 'en' ? 'Previous result' : '恢复上次译文' }}
        </button>
        <span v-if="translationInputOverride && !isResultBusy" class="px-1 text-[11px] text-slate-500 dark:text-slate-400">{{ transferHint }}</span>
        <span v-if="retainedFields" role="status" data-testid="retained-fields"
          class="whitespace-nowrap px-2 text-[11px] text-amber-800 dark:text-amber-300">
          {{ settingsLocale === 'en' ? 'Numbers differ · Original kept (' + retainedFields + ')' : '数字不一致，已保留 ' + retainedFields + ' 行原文' }}
        </span>
        <button v-if="canViewOriginal || (usesImageInput && isResultBusy)" type="button" :disabled="!canViewOriginal"
          :data-testid="canViewOriginal ? 'original-preview-hint' : undefined"
          class="inline-flex h-8 shrink-0 select-none items-center gap-1.5 rounded-md px-2 text-xs font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-emerald-500"
          :class="showsOriginal ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200' : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-zinc-800'"
          :title="settingsLocale === 'en' ? 'Hold here or press Space to see the original' : '按住此处或空格键查看原文，松开恢复译文'"
          :aria-label="settingsLocale === 'en' ? 'Hold to view original' : '按住查看原文'" aria-keyshortcuts="Space"
          :aria-pressed="showsOriginal" @pointerdown="holdOriginalWithPointer" @pointerup="releaseOriginalPointer"
          @pointercancel="releaseOriginalPointer" @pointerleave="releaseOriginalPointer"
          @keydown.space.prevent="originalPreviewHeld = true" @keydown.enter.prevent="originalPreviewHeld = true"
          @keyup.enter="originalPreviewHeld = false" @blur="releaseOriginalPreview" @contextmenu.prevent>
          <Eye class="h-4 w-4" aria-hidden="true" />
          <template v-if="!retainedFields">
            {{ settingsLocale === 'en' ? 'Original' : '原文' }}
            <kbd aria-hidden="true" class="rounded border border-current/20 px-1 font-sans text-[10px] leading-4">Space</kbd>
          </template>
        </button>
        <button v-if="hasResultTools" type="button" class="result-tool w-8" :title="settingsLocale==='en'?'Extension tools':'扩展工具'" :aria-label="settingsLocale==='en'?'Extension tools':'扩展工具'" data-testid="result-extensions" :disabled="isResultBusy" @click="openResultTools"><Sparkles class="h-4 w-4"/></button>
        <button type="button" class="result-tool" data-testid="reply-from-result" :disabled="isResultBusy || (!sourceText.trim() && !lastImageRegion)" @click="replyFromResult"><MessageSquare class="h-3.5 w-3.5" />{{ settingsLocale === 'en' ? 'Reply' : '帮我回复' }}</button>
        <button v-if="retainedFields || overlayLayout.truncated || (usesImageInput && (isResultBusy || cleanTranslationText))" type="button" :disabled="!cleanTranslationText" class="result-tool whitespace-nowrap"
          ref="fullTranslationButton" aria-label="Show full translation" @click="expandedTranslation = true">{{ settingsLocale === "en" ? "Full text" : "完整译文" }}</button>
        <span class="result-divider" aria-hidden="true" />
        <button
          class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-teal-700 text-white transition hover:bg-teal-800 dark:bg-teal-300 dark:text-slate-950 dark:hover:bg-teal-200"
          type="button"
          :title="settingsLocale === 'en' ? 'Copy text and close (Ctrl+Enter)' : '复制译文并收起（Ctrl+Enter）'"
          aria-label="Copy translated text"
          aria-keyshortcuts="Control+Enter Meta+Enter"
          :disabled="!cleanTranslationText || copyingGeneration === workflowGeneration"
          @click="copyResult()"
        >
          <Check v-if="copied" class="h-4 w-4" aria-hidden="true" />
          <Copy v-else class="h-4 w-4" aria-hidden="true" />
        </button>
        <button
          class="result-tool w-8"
          type="button"
          :title="settingsLocale === 'en' ? 'Copy image and close' : '复制译后图片并收起'"
          aria-label="Copy translated screenshot"
          :disabled="isResultBusy || !cleanTranslationText || copyingGeneration === workflowGeneration"
          @click="copyTranslatedImage"
        >
          <Check v-if="copiedImage" class="h-4 w-4" aria-hidden="true" />
          <ImageIcon v-else class="h-4 w-4" aria-hidden="true" />
        </button>
        <button
          class="result-tool w-8"
          type="button"
          :title="reverseDirectionTitle"
          aria-label="Reverse translation direction"
          :disabled="!hasResultSource || isResultBusy"
          @click="reverseTranslationDirection"
        >
          <Languages class="h-4 w-4" aria-hidden="true" />
        </button>
        <RetranslateMenu v-if="hasResultSource && !isResultBusy && !replyOpen && !extensionOpen" :key="workflowGeneration"
          :mode="resultMode" :language="ocrOverride ?? savedConfig.ocrLanguage" :target="translationDirection"
          :locale="settingsLocale" :viewport="viewport"
          @target="rerunTranslation({target: $event})" @input="rerunTranslation({input: $event})" @refresh="rerunTranslation({refresh: true})" />
        <span v-else-if="usesImageInput && isResultBusy" aria-hidden="true" class="h-8 w-8 shrink-0" />
        <span class="result-divider" aria-hidden="true" />
        <button
          class="result-tool w-8"
          type="button"
          title="Close"
          aria-label="Close"
          @click="restore"
        >
          <X class="h-4 w-4" aria-hidden="true" />
        </button>
      </div>
    </section>

    <section
      v-if="settingsOpen"
      data-testid="settings-shell"
      class="absolute inset-0 z-40 overflow-hidden bg-[radial-gradient(circle_at_90%_0%,rgba(16,185,129,0.08),transparent_32%),linear-gradient(180deg,#f8fafc,#f1f5f9)] text-slate-900 dark:bg-[radial-gradient(circle_at_90%_0%,rgba(16,185,129,0.10),transparent_32%),linear-gradient(180deg,#09090b,#18181b)] dark:text-slate-100"
    >
      <form
        class="flex h-full w-full flex-col overflow-hidden"
        novalidate
        @submit.prevent="submitSettings"
        @keydown="onShortcutRecorderKeydown"
      >
        <fieldset class="contents" :disabled="configLoading || settingsSaving">
        <header
          data-testid="settings-drag-region"
          class="settings-header flex shrink-0 cursor-move select-none items-center justify-between gap-3 border-b border-slate-200/90 bg-white px-6 py-4 dark:border-zinc-800 dark:bg-zinc-950"
          style="--wails-draggable: drag"
        >
          <div class="flex min-w-0 items-center gap-3">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white shadow-[0_6px_18px_rgba(5,150,105,0.24)]">
              <Settings class="h-4 w-4" aria-hidden="true" />
            </div>
            <div class="min-w-0">
              <div class="flex items-baseline gap-2">
                <h1 class="text-base font-semibold tracking-tight">{{ settingsText.title }}</h1>
                <span v-if="appVersion" class="max-w-full truncate text-[11px] font-medium text-slate-400" :title="appVersion">v{{ appVersion }}</span>
              </div>
              <p class="truncate text-xs text-slate-500 dark:text-slate-400">{{ settingsText.subtitle }}</p>
            </div>
          </div>
          <div
            class="flex shrink-0 items-center gap-2"
            style="--wails-draggable: no-drag"
          >
            <button
              data-testid="theme-toggle"
              class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-slate-100 text-slate-500 ring-1 ring-slate-200/80 transition hover:text-slate-900 dark:bg-zinc-900 dark:text-slate-400 dark:ring-zinc-800 dark:hover:text-white"
              style="--wails-draggable: no-drag"
              type="button"
              :title="config.theme === 'dark' ? settingsText.useLightTheme : settingsText.useDarkTheme"
              :aria-label="config.theme === 'dark' ? settingsText.useLightTheme : settingsText.useDarkTheme"
              :aria-pressed="config.theme === 'dark'"
              @click="toggleTheme"
            >
              <Sun v-if="config.theme === 'dark'" class="h-4 w-4" aria-hidden="true" />
              <Moon v-else class="h-4 w-4" aria-hidden="true" />
            </button>
            <div class="flex h-8 items-center rounded-lg bg-slate-100 p-0.5 ring-1 ring-slate-200/80 dark:bg-zinc-900 dark:ring-zinc-800">
              <button
                data-testid="locale-zh"
                class="h-7 rounded-md px-2.5 text-[11px] font-semibold transition"
                :class="settingsLocale === 'zh-CN' ? 'bg-white text-emerald-700 shadow-sm dark:bg-zinc-800 dark:text-emerald-300' : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-100'"
                style="--wails-draggable: no-drag"
                type="button"
                @click="setSettingsLocale('zh-CN')"
              >
                {{ settingsText.chinese }}
              </button>
              <button
                data-testid="locale-en"
                class="h-7 rounded-md px-2.5 text-[11px] font-semibold transition"
                :class="settingsLocale === 'en' ? 'bg-white text-emerald-700 shadow-sm dark:bg-zinc-800 dark:text-emerald-300' : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-100'"
                style="--wails-draggable: no-drag"
                type="button"
                @click="setSettingsLocale('en')"
              >
                {{ settingsText.english }}
              </button>
            </div>
            <button
              data-testid="settings-minimize"
              class="inline-flex h-9 w-9 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-zinc-800 dark:hover:text-white"
              style="--wails-draggable: no-drag"
              type="button"
              :title="settingsText.minimize"
              :aria-label="settingsText.minimize"
              @click="minimizeWindow"
            >
              <Minus class="h-4 w-4" aria-hidden="true" />
            </button>
            <button
              class="inline-flex h-9 w-9 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-zinc-800 dark:hover:text-white"
              style="--wails-draggable: no-drag"
              type="button"
              :title="settingsText.close"
              aria-label="Close"
              @click="closeSettings"
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          </div>
        </header>

        <SettingsNavigation :model-value="settingsSection" :locale="settingsLocale" @update:model-value="selectSettingsSection" />
        <div ref="settingsScrollRef" data-testid="settings-scroll" class="settings-scrollbar min-h-0 flex-1 overflow-y-auto px-6 py-4">
          <div class="mx-auto max-w-3xl">

            <section v-show="settingsSection === 'ai'" id="settings-panel-ai" role="tabpanel" aria-labelledby="settings-tab-ai" tabindex="0" data-testid="settings-section" class="settings-card">
              <div class="settings-section-header">
                <div class="settings-section-icon bg-violet-50 text-violet-600 dark:bg-violet-950 dark:text-violet-300">
                  <Bot class="h-4 w-4" aria-hidden="true" />
                </div>
                <div>
                  <h2 class="settings-section-title">{{ settingsText.aiService }}</h2>
                  <p class="settings-section-description">{{ settingsText.aiServiceDescription }}</p>
                </div>
              </div>

        <EnvironmentChecks v-if="envStatus" :status="envStatus" :locale="settingsLocale"
          :api="config.provider !== 'codex'" @navigate="selectSettingsSection" />
        <p v-if="isDesktop && !savedConfig.apiKey && savedConfig.provider !== 'codex'" class="mb-3 text-xs leading-5 text-slate-600 dark:text-zinc-300">
          {{ settingsLocale === 'en' ? 'Enter an API key or sign in with Codex. Test, save, then press' : '填写 API Key 或登录 Codex。测试并保存后，按' }}
          <kbd class="rounded bg-slate-100 px-1.5 py-0.5 dark:bg-zinc-800">{{ config.shortcutKey }}</kbd>
          {{ settingsLocale === 'en' ? 'to translate a selection.' : '选词或框选翻译。' }}
        </p>

        <ModelSettings :config="config" :locale="settingsLocale" :active="settingsOpen && settingsSection === 'ai'" />

        <div class="mt-4 flex min-h-9 flex-wrap items-center gap-3 border-t border-slate-100 pt-4 dark:border-zinc-800">
          <button
            class="settings-secondary-button"
            type="button"
            :title="settingsLocale === 'en' ? 'Test the selected model connection' : '测试当前选择的模型接入'"
            :disabled="testStatus === 'testing'"
            @click="runConnectionTest"
          >
            <span v-if="testStatus === 'testing'" class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-emerald-500 border-t-transparent" />
            <Sparkles v-else class="h-3.5 w-3.5" aria-hidden="true" />
            {{ testStatus === "testing" ? settingsText.testing : settingsText.testConnection }}
          </button>
          <span
            v-if="testStatus !== 'idle'"
            class="min-w-0 flex-1 break-words text-xs font-medium"
            :class="testStatus === 'ok' ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'"
          >
            {{ testMessage }}
          </span>
          <span v-else class="text-[11px] text-slate-500 dark:text-zinc-400">
            {{ settingsLocale === 'en' ? 'Sends a built-in streaming sample. Provider charges may apply.' : '发送内置样例验证流式输出，可能产生少量费用。' }}
          </span>
        </div>
            </section>

            <section v-show="settingsSection === 'capture'" id="settings-panel-capture" role="tabpanel" aria-labelledby="settings-tab-capture" tabindex="0" data-testid="settings-section" class="settings-card">
              <div class="settings-section-header">
                <div class="settings-section-icon bg-blue-50 text-blue-600 dark:bg-blue-950 dark:text-blue-300">
                  <Cpu class="h-4 w-4" aria-hidden="true" />
                </div>
                <div>
                  <h2 class="settings-section-title">{{ settingsText.captureOCR }}</h2>
                  <p class="settings-section-description">{{ settingsText.captureOCRDescription }}</p>
                </div>
              </div>

        <div class="grid gap-4 sm:grid-cols-2">
        <label class="settings-field">
          <span class="settings-label">{{ settingsText.captureShortcut }}</span>
          <div class="flex gap-2">
            <span class="relative min-w-0 flex-1">
              <Keyboard class="pointer-events-none absolute left-3 top-3 h-4 w-4 text-slate-400" aria-hidden="true" />
              <input
                v-model="config.shortcutKey"
                class="settings-input pl-9"
                type="text"
                :placeholder="shortcutRecording === 'translate' ? settingsText.pressShortcut : 'Alt+Q'"
                :readonly="shortcutRecording === 'translate'"
              />
            </span>
            <button
              class="settings-secondary-button h-10 shrink-0"
              type="button"
              :title="shortcutRecording === 'translate' ? 'Press a key combination or Esc to cancel' : 'Record shortcut'"
              @click="startShortcutRecording('translate')"
            >
              {{ shortcutRecording === "translate" ? settingsText.recording : settingsText.record }}
            </button>
          </div>
          <span class="settings-help" :class="shortcutRecording === 'translate' ? 'text-emerald-600 dark:text-emerald-400' : ''">
            {{ shortcutRecording === "translate" ? settingsText.pressShortcut : settingsText.shortcutHelp }}
          </span>
        </label>

        <label class="settings-field">
          <span class="settings-label">{{ settingsText.screenshotShortcut }}</span>
          <div class="flex gap-2">
            <span class="relative min-w-0 flex-1">
              <Keyboard class="pointer-events-none absolute left-3 top-3 h-4 w-4 text-slate-400" aria-hidden="true" />
              <input
                v-model="config.screenshotShortcutKey"
                class="settings-input pl-9"
                type="text"
                :placeholder="shortcutRecording === 'screenshot' ? settingsText.pressShortcut : 'Alt+W'"
                :readonly="shortcutRecording === 'screenshot'"
              />
            </span>
            <button
              class="settings-secondary-button h-10 shrink-0"
              type="button"
              :title="shortcutRecording === 'screenshot' ? 'Press a key combination or Esc to cancel' : 'Record shortcut'"
              @click="startShortcutRecording('screenshot')"
            >
              {{ shortcutRecording === "screenshot" ? settingsText.recording : settingsText.record }}
            </button>
          </div>
          <span class="settings-help" :class="shortcutRecording === 'screenshot' ? 'text-emerald-600 dark:text-emerald-400' : ''">
            {{ shortcutRecording === "screenshot" ? settingsText.pressShortcut : settingsText.screenshotShortcutHelp }}
          </span>
        </label>

        <label class="settings-field">
          <span class="settings-label">{{ settingsText.rapidOCRPath }}</span>
          <input
            v-model="config.rapidOCRPath"
            class="settings-input"
            type="text"
            placeholder="RapidOCR-json_v0.2.0"
          />
          <span class="settings-help">{{ settingsText.rapidOCRPathHelp }}</span>
        </label>
        <label class="settings-field">
          <span class="settings-label">{{ settingsLocale === 'en' ? 'Capture & reply shortcut' : '截图回复快捷键' }}</span>
          <div class="flex gap-2">
            <input v-model="config.replyShortcutKey" data-testid="reply-shortcut" class="settings-input" type="text" :readonly="shortcutRecording === 'reply'" :placeholder="shortcutRecording === 'reply' ? settingsText.pressShortcut : 'Alt+R'" />
            <button type="button" class="settings-secondary-button h-10 shrink-0" @click="startShortcutRecording('reply')">{{ shortcutRecording === 'reply' ? settingsText.recording : settingsText.record }}</button>
          </div>
          <span class="settings-help">{{ settingsLocale === 'en' ? 'Freeze the screen, select a message, and draft a reply on release.' : '冻结屏幕，框选消息，松手即生成回复；独立于翻译快捷键。' }}</span>
        </label>
        </div>

        <div class="mt-4 grid gap-2 sm:grid-cols-2">
        <label class="settings-toggle">
          <span class="min-w-0 pr-3">
            <span class="settings-toggle-title">{{ settingsText.startWithWindows }}</span>
            <span class="settings-toggle-description">{{ settingsText.startWithWindowsDescription }}</span>
          </span>
          <input
            data-testid="autostart-toggle"
            v-model="autoStartEnabled"
            class="peer sr-only"
            type="checkbox"
            :disabled="autoStartLoading || settingsSaving"
          />
          <span class="settings-switch" aria-hidden="true" />
        </label>

        <label class="settings-toggle">
          <span class="min-w-0 pr-3">
            <span class="settings-toggle-title">{{ settingsText.keepOCRReady }}</span>
            <span class="settings-toggle-description">{{ settingsText.keepOCRReadyDescription }}</span>
          </span>
          <input
            v-model="config.persistentOCR"
            data-testid="persistent-ocr-toggle"
            class="peer sr-only"
            type="checkbox"
          />
          <span class="settings-switch" aria-hidden="true" />
        </label>
        </div>
        <label v-if="config.persistentOCR" class="settings-field mt-4">
          <span class="settings-label">{{ settingsText.ocrIdle }}</span>
          <select v-model.number="config.ocrIdleMinutes" data-testid="ocr-idle-minutes" class="settings-input">
            <option v-for="minutes in [1, 5, 15]" :key="minutes" :value="minutes">
              {{ settingsLocale === 'en' ? (minutes === 1 ? '1 minute' : minutes + ' minutes') : minutes + ' 分钟' }}
            </option>
            <option :value="0">{{ settingsText.ocrAlwaysReady }}</option>
          </select>
          <span class="settings-help">{{ settingsText.ocrIdleHelp }}</span>
        </label>
        <label class="settings-toggle mt-4">
          <span class="min-w-0 pr-3">
            <span class="settings-toggle-title">{{ settingsText.lowMemoryMode }}</span>
            <span class="settings-toggle-description">{{ settingsText.lowMemoryHelp }}</span>
          </span>
          <input v-model="config.lowMemoryMode" data-testid="low-memory-mode" class="peer sr-only" type="checkbox" />
          <span class="settings-switch" aria-hidden="true" />
        </label>
            </section>

            <section v-show="settingsSection === 'translation'" id="settings-panel-translation" role="tabpanel" aria-labelledby="settings-tab-translation" tabindex="0" data-testid="settings-section" class="settings-card">
              <div class="settings-section-header">
                <div class="settings-section-icon bg-emerald-50 text-emerald-600 dark:bg-emerald-950 dark:text-emerald-300">
                  <Languages class="h-4 w-4" aria-hidden="true" />
                </div>
                <div>
                  <h2 class="settings-section-title">{{ settingsText.translation }}</h2>
                  <p class="settings-section-description">{{ settingsText.translationDescription }}</p>
                </div>
              </div>

        <div class="mb-4 grid gap-3 sm:grid-cols-2">
          <label class="settings-field">
            <span class="settings-label">{{ settingsText.targetLanguage }}</span>
            <select v-model="targetPreference" class="settings-input" data-testid="target-language">
              <option value="auto">{{ settingsText.detectDirection }}</option>
              <option value="to-zh">简体中文</option>
              <option value="to-en">English</option>
              <option value="to-th">ไทย · {{ settingsLocale === "en" ? "Thai" : "泰语" }}</option>
            </select>
            <span v-if="config.autoDirection" class="settings-help">{{ settingsText.detectDirectionDescription }}</span>
          </label>
          <label class="settings-field">
            <span class="settings-label">{{ settingsText.ocrLanguage }}</span>
            <select v-model="config.ocrLanguage" class="settings-input" data-testid="ocr-language">
              <option value="default">{{ settingsText.ocrDefault }}</option>
              <option value="th">{{ settingsText.ocrThai }}</option>
              <option value="auto">{{ settingsText.ocrAuto }}</option>
            </select>
            <span v-if="config.ocrLanguage === 'auto' && isDesktop" class="settings-help">{{ settingsText.ocrAutoHelp }}</span>
            <span v-else class="settings-help">{{ config.ocrLanguage === "th" && isDesktop ? settingsText.ocrDownload : settingsText.ocrLanguageHelp }}</span>
          </label>
        </div>

        <div class="grid gap-2 sm:grid-cols-2">
        <label class="settings-toggle">
          <span class="min-w-0 pr-3">
            <span class="settings-toggle-title">{{ settingsText.copyAutomatically }}</span>
            <span class="settings-toggle-description">{{ settingsText.copyAutomaticallyDescription }}</span>
          </span>
          <input
            v-model="config.autoCopy"
            class="peer sr-only"
            type="checkbox"
          />
          <span class="settings-switch" aria-hidden="true" />
        </label>
        <label class="settings-toggle">
          <span class="min-w-0 pr-3">
            <span class="settings-toggle-title">{{ settingsLocale === 'en' ? 'Record translation history' : '记录翻译历史' }}</span>
            <span class="settings-toggle-description">{{ settingsLocale === 'en' ? 'Save successful translations on this device. Turning this off keeps existing history and prevents new records.' : '在本机保存成功译文。关闭后停止新增记录，已有历史仍保留，可在历史页清除。' }}</span>
          </span>
          <input v-model="config.recordHistory" data-testid="record-history" class="peer sr-only" type="checkbox" />
          <span class="settings-switch" aria-hidden="true" />
        </label>
        </div>

        <div class="mt-4 grid gap-4 sm:grid-cols-2">
        <label class="settings-field">
          <span class="settings-label">{{ settingsText.translationTimeout }}</span>
          <input
            v-model.number="config.translationTimeoutSeconds"
            class="settings-input"
            type="number"
            min="10"
            max="600"
            step="5"
            inputmode="numeric"
          />
          <span class="settings-help">{{ settingsText.translationTimeoutHelp }}</span>
        </label>
        </div>

        <div class="mt-4 grid gap-4 sm:grid-cols-2">
        <label class="settings-field">
          <span class="settings-label">{{ settingsText.customInstructions }}</span>
          <textarea
            v-model="config.systemPrompt"
            class="settings-textarea"
            :placeholder="settingsText.customInstructionsPlaceholder"
          />
        </label>

        <label class="settings-field">
          <span class="settings-label">{{ settingsText.glossary }}</span>
          <textarea
            v-model="config.glossary"
            class="settings-textarea"
            :placeholder="settingsText.glossaryPlaceholder"
          />
          <span class="settings-help">{{ settingsText.glossaryHelp }}</span>
        </label>
        </div>
            </section>

            <div v-show="settingsSection === 'productivity'" id="settings-panel-productivity" role="tabpanel" aria-labelledby="settings-tab-productivity" tabindex="0">
              <PinControls v-if="settingsSection === 'productivity'" :locale="settingsLocale" />
              <ExtensionSettings v-model="config.features" :locale="settingsLocale" group="productivity" />
            </div>
            <div v-show="settingsSection === 'experiments'" id="settings-panel-experiments" role="tabpanel" aria-labelledby="settings-tab-experiments" tabindex="0">
              <ExtensionSettings v-model="config.features" :locale="settingsLocale" group="experiments" />
            </div>
            <div v-if="settingsSection === 'library'" id="settings-panel-library" role="tabpanel" aria-labelledby="settings-tab-library" tabindex="0" class="space-y-4">
            <section data-testid="settings-section" class="settings-card">
        <div class="settings-section-header mb-3">
          <div class="settings-section-icon bg-amber-50 text-amber-600 dark:bg-amber-950 dark:text-amber-300">
            <History class="h-4 w-4" aria-hidden="true" />
          </div>
          <div class="min-w-0 flex-1">
            <h2 class="settings-section-title">{{ settingsText.recentTranslations }}</h2>
            <p class="settings-section-description">{{ settingsText.recentTranslationsDescription }}</p>
          </div>
          <button
            class="settings-tertiary-button shrink-0"
            type="button"
            :title="settingsText.clearHistory"
            aria-label="Clear history"
            :disabled="historyEntries.length === 0"
            @click="clearAllHistory"
          >
            {{ settingsLocale === "en" ? "Clear recent" : "清空最近" }}
          </button>
        </div>
        <div v-if="featureFlags.historyTools" class="mb-3 flex flex-wrap items-center gap-2">
          <input v-model="historyQuery" type="search" class="settings-input min-w-0 flex-1" :aria-label="settingsLocale==='en'?'Search history':'搜索历史'" :placeholder="settingsLocale==='en'?'Search original or translation':'搜索原文或译文'"/>
          <label class="flex items-center gap-1 text-xs"><input v-model="favoritesOnly" type="checkbox" class="accent-emerald-600"/>{{settingsLocale==='en'?'Favorites':'只看收藏'}}</label>
          <button type="button" class="settings-tertiary-button" :disabled="!historyEntries.some(e=>e.favorite && e.kind!=='learning')" @click="exportFavorites">{{settingsLocale==='en'?'Export favorites':'导出收藏'}}</button>
          <span class="w-full text-[11px] text-slate-500">{{settingsLocale==='en'?'Clearing recent history keeps favorites and learning cards.':'清空最近记录会保留收藏和学习卡片。'}}</span>
        </div>
        <div v-if="visibleHistory.length === 0" class="rounded-lg border border-dashed border-slate-200 bg-slate-50 px-4 py-5 text-center text-xs text-slate-500 dark:border-zinc-800 dark:bg-zinc-900/50 dark:text-slate-400">
          {{ historyLoaded ? settingsText.noRecentTranslations : settingsText.loadingHistory }}
        </div>
        <div v-else class="settings-scrollbar max-h-64 divide-y divide-slate-100 overflow-y-auto overscroll-contain rounded-lg border border-slate-200 dark:divide-zinc-800 dark:border-zinc-800">
          <div
            v-for="entry in renderedHistory"
            :key="entry.id"
            class="group flex items-center gap-3 px-3 py-2.5 transition hover:bg-slate-50 dark:hover:bg-zinc-900"
          >
            <details class="group/history min-w-0 flex-1 text-xs">
              <summary class="cursor-pointer list-none rounded focus-visible:outline-emerald-500">
                <div class="mb-1 flex items-center justify-between gap-2">
                  <time :datetime="entry.timestamp" class="text-[10px] tabular-nums text-slate-500">{{ historyTimestamp(entry.timestamp, settingsLocale) }}</time>
                  <ChevronDown class="h-3 w-3 text-slate-400 transition-transform group-open/history:rotate-180" aria-hidden="true" />
                </div>
                <div class="truncate text-slate-500 group-open/history:hidden dark:text-slate-400">{{ entry.source }}</div>
                <div class="mt-1 truncate font-medium text-slate-800 group-open/history:hidden dark:text-slate-100">{{ readableTranslation(entry.translation, entry.kind === 'learning' ? '' : entry.source) }}</div>
              </summary>
              <div class="mt-3 space-y-3 border-t border-slate-100 pt-3 leading-relaxed dark:border-zinc-800">
                <div><span class="mb-1 block text-[10px] font-medium text-slate-400">{{ settingsLocale === "en" ? "Original" : "原文" }}</span><p class="whitespace-pre-wrap break-words text-slate-500">{{ entry.source }}</p></div>
                <div><span class="mb-1 block text-[10px] font-medium text-slate-400">{{ settingsLocale === "en" ? "Translation" : "译文" }}</span><p class="whitespace-pre-wrap break-words text-slate-800 dark:text-slate-100">{{ readableTranslation(entry.translation, entry.kind === 'learning' ? '' : entry.source) }}</p></div>
              </div>
            </details>
            <button v-if="featureFlags.historyTools" type="button" class="inline-flex h-8 w-8 shrink-0 self-start items-center justify-center rounded-md text-amber-500 hover:bg-amber-50" :disabled="Boolean(favoritePending)" :aria-label="entry.favorite?'Unfavorite':'Favorite'" :title="entry.favorite?(settingsLocale==='en'?'Remove favorite':'取消收藏'):(settingsLocale==='en'?'Favorite':'收藏')" @click="favoriteHistory(entry)"><Star class="h-4 w-4" :fill="entry.favorite?'currentColor':'none'"/></button>
            <button
              class="inline-flex h-8 w-8 shrink-0 self-start items-center justify-center rounded-md text-slate-400 transition hover:bg-white hover:text-slate-700 hover:shadow-sm dark:hover:bg-zinc-800 dark:hover:text-slate-100"
              type="button"
              :title="copiedHistoryID === entry.id ? settingsText.copied : settingsText.copyHistoryEntry"
              aria-label="Copy history entry"
              @click="copyHistoryEntry(entry)"
            >
              <Check v-if="copiedHistoryID === entry.id" class="h-3.5 w-3.5 text-emerald-600" aria-hidden="true" />
              <Copy v-else class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
        </div>
        <button v-if="renderedHistory.length < visibleHistory.length" type="button" data-testid="history-load-more" class="settings-tertiary-button mt-3 w-full justify-center" @click="historyVisibleCount += 30">{{ settingsLocale === 'en' ? 'Show more' : '显示更多' }} · {{ renderedHistory.length }} / {{ visibleHistory.length }}</button>
            </section>
            <LearningLibrary v-if="featureFlags.learningCards" :entries="historyEntries" :locale="settingsLocale" @changed="loadHistory" />
            </div>
          </div>
        </div>

        <footer
          data-testid="settings-footer"
          class="shrink-0 border-t border-slate-200 bg-white px-6 py-3.5 dark:border-zinc-800 dark:bg-zinc-950"
        >
          <div v-if="settingsError" role="alert" class="mx-auto mb-3 max-w-3xl rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700 dark:border-rose-900 dark:bg-rose-950 dark:text-rose-300">
            {{ settingsError }}
          </div>
        <div class="mx-auto flex max-w-3xl items-center justify-between gap-3">
          <button
            v-if="isDesktop"
            class="settings-tertiary-button"
            type="button"
            title="Open the local log folder"
            aria-label="Open log folder"
            @click="openLogFolder"
          >
            <FolderOpen class="h-3.5 w-3.5" aria-hidden="true" />
            {{ settingsText.openLogs }}
          </button>
          <span v-else class="text-[11px] text-slate-400">{{ settingsText.unsavedHint }}</span>
          <div class="flex items-center gap-2">
            <button
              class="settings-secondary-button h-9"
              type="button"
              @click="closeSettings"
            >
              {{ settingsText.cancel }}
            </button>
            <button
              class="inline-flex h-9 min-w-24 items-center justify-center rounded-lg bg-emerald-600 px-4 text-sm font-semibold text-white shadow-sm transition hover:bg-emerald-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/30 disabled:cursor-not-allowed disabled:opacity-60"
              type="submit"
              :title="settingsLocale === 'en' ? 'Save changes (Ctrl+S)' : '保存设置（Ctrl+S）'"
              aria-keyshortcuts="Control+s Meta+s"
              :disabled="configLoading || settingsSaving || autoStartLoading"
            >
              {{ settingsSaving ? settingsText.saving : settingsText.saveChanges }}
            </button>
          </div>
        </div>
        </footer>
        </fieldset>
      </form>
    </section>
  </main>
</template>
