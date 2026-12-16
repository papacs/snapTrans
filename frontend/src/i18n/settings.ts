export type SettingsLocale = "zh-CN" | "en";

export interface SettingsMessages {
  title: string;
  subtitle: string;
  close: string;
  minimize: string;
  chinese: string;
  english: string;
  useLightTheme: string;
  useDarkTheme: string;
  aiService: string;
  aiServiceDescription: string;
  ocr: string;
  ready: string;
  notFound: string;
  apiKey: string;
  configured: string;
  missingAPIKey: string;
  apiKeyPlaceholder: string;
  baseURL: string;
  baseURLHelp: string;
  model: string;
  modelHelp: string;
  testConnection: string;
  testing: string;
  connectionSuccessful: string;
  connectionFailed: string;
  captureOCR: string;
  captureOCRDescription: string;
  captureShortcut: string;
  screenshotShortcut: string;
  screenshotShortcutHelp: string;
  record: string;
  recording: string;
  pressShortcut: string;
  shortcutHelp: string;
  rapidOCRPath: string;
  rapidOCRPathHelp: string;
  startWithWindows: string;
  startWithWindowsDescription: string;
  keepOCRReady: string;
  keepOCRReadyDescription: string;
  ocrIdle: string;
  ocrAlwaysReady: string;
  ocrIdleHelp: string;
  lowMemoryMode: string;
  lowMemoryHelp: string;
  translation: string;
  translationDescription: string;
  targetLanguage: string;
  ocrLanguage: string;
  ocrDefault: string;
  ocrThai: string;
  ocrAuto: string;
  ocrAutoHelp: string;
  ocrLanguageHelp: string;
  ocrDownload: string;
  detectDirection: string;
  detectDirectionDescription: string;
  copyAutomatically: string;
  copyAutomaticallyDescription: string;
  translationTimeout: string;
  translationTimeoutHelp: string;
  customInstructions: string;
  customInstructionsPlaceholder: string;
  glossary: string;
  glossaryPlaceholder: string;
  glossaryHelp: string;
  recentTranslations: string;
  recentTranslationsDescription: string;
  clear: string;
  clearHistory: string;
  noRecentTranslations: string;
  loadingHistory: string;
  copyHistoryEntry: string;
  copied: string;
  partialTranslation: string;
  retry: string;
  copyFailed: string;
  openLogs: string;
  unsavedHint: string;
  cancel: string;
  saveChanges: string;
  saving: string;
}

export const defaultSettingsLocale: SettingsLocale = "zh-CN";

export function normalizeSettingsLocale(value: string | null | undefined): SettingsLocale {
  return value === "en" ? "en" : defaultSettingsLocale;
}

const english: SettingsMessages = {
  title: "Settings",
  subtitle: "Configure capture, OCR, and translation behavior",
  close: "Close settings",
  minimize: "Minimize to taskbar",
  chinese: "\u4e2d\u6587",
  english: "EN",
  useLightTheme: "Switch to light theme",
  useDarkTheme: "Switch to dark theme",
  aiService: "AI service",
  aiServiceDescription: "Configure an API model or connect your local Codex / ChatGPT subscription.",
  ocr: "OCR",
  ready: "ready",
  notFound: "not found",
  apiKey: "API key",
  configured: "configured",
  missingAPIKey: "missing - set it below",
  apiKeyPlaceholder: "Enter your API key",
  baseURL: "Base URL",
  baseURLHelp: "OpenAI-compatible endpoints usually end with /v1.",
  model: "Model",
  modelHelp: "Use the exact model ID exposed by your provider.",
  testConnection: "Test connection",
  testing: "Testing...",
  connectionSuccessful: "Connection successful",
  connectionFailed: "Connection failed",
  captureOCR: "Capture & OCR",
  captureOCRDescription: "Choose how captures start and how local OCR runs.",
  captureShortcut: "Translation shortcut",
  screenshotShortcut: "Screenshot shortcut",
  screenshotShortcutHelp: "Global shortcut for capture, annotation, copy, and save.",
  record: "Record",
  recording: "Listening...",
  pressShortcut: "Press a combination, or Esc to cancel.",
  shortcutHelp: "Translate selected text in place; otherwise drag an area to translate.",
  rapidOCRPath: "RapidOCR path",
  rapidOCRPathHelp: "Folder or full path to rapidocr_json.exe.",
  startWithWindows: "Start with Windows",
  startWithWindowsDescription: "Save to start this copy at sign-in.",
  keepOCRReady: "Keep OCR ready",
  keepOCRReadyDescription: "Reuse the local engine between captures.",
  ocrIdle: "Release OCR memory after",
  ocrAlwaysReady: "Never release",
  lowMemoryMode: "Low memory mode",
  lowMemoryHelp: "Use software rendering to reduce memory use. Dragging may be less smooth. Save, quit from the tray and reopen to apply.",
  ocrIdleHelp: "OCR restarts when you begin a new selection. The first recognition may take a little longer.",
  translation: "Translation",
  translationDescription: "Tune automatic behavior and terminology.",
  targetLanguage: "Translate to",
  ocrLanguage: "Local OCR language",
  ocrDefault: "Default (Chinese + English)",
  ocrThai: "Thai + English",
  ocrAuto: "Auto · Chinese, English and Thai",
  ocrAutoHelp: "Runs two local OCR engines and selects text by line. Uses more CPU and memory. The first save downloads the Thai pack from ModelScope (7.6 MiB).",
  ocrLanguageHelp: "Direct image and selected text skip local OCR.",
  ocrDownload: "First save downloads the Thai model from ModelScope (7.6 MiB). Requires bundled RapidOCR. Direct image skips OCR.",
  detectDirection: "Automatic",
  detectDirectionDescription: "Chinese to English, Thai and other languages to Simplified Chinese.",
  copyAutomatically: "Copy automatically",
  copyAutomaticallyDescription: "Copy each completed translation.",
  translationTimeout: "Translation timeout (s)",
  translationTimeoutHelp: "Cancel a stalled translation after this many seconds.",
  customInstructions: "Custom instructions",
  customInstructionsPlaceholder: "Optional tone, formatting, or domain instructions",
  glossary: "Glossary",
  glossaryPlaceholder: "API -> interface\ncommit -> submit",
  glossaryHelp: "One source -> target term per line.",
  recentTranslations: "Recent translations",
  recentTranslationsDescription: "Expand a record to read it. Copy includes original and translation.",
  clear: "Clear",
  clearHistory: "Clear translation history",
  noRecentTranslations: "No recent translations yet.",
  loadingHistory: "Loading history...",
  copyHistoryEntry: "Copy original and translation",
  copied: "Copied",
  partialTranslation: "Translation interrupted. The text below is incomplete.",
  retry: "Retry",
  copyFailed: "Copy failed. Please retry.",
  openLogs: "Open logs",
  unsavedHint: "Changes apply after saving.",
  cancel: "Cancel",
  saveChanges: "Save changes",
  saving: "Saving..."
};

const chinese: SettingsMessages = {
  title: "\u8bbe\u7f6e",
  subtitle: "\u914d\u7f6e\u622a\u56fe\u3001OCR \u4e0e\u7ffb\u8bd1\u4f53\u9a8c",
  close: "\u5173\u95ed\u8bbe\u7f6e",
  minimize: "\u6700\u5c0f\u5316\u5230\u4efb\u52a1\u680f",
  chinese: "\u4e2d\u6587",
  english: "EN",
  useLightTheme: "\u5207\u6362\u4e3a\u6d45\u8272\u4e3b\u9898",
  useDarkTheme: "\u5207\u6362\u4e3a\u6697\u8272\u4e3b\u9898",
  aiService: "AI \u670d\u52a1",
  aiServiceDescription: "配置 API 模型，或接入本地 Codex / ChatGPT 订阅。",
  ocr: "OCR",
  ready: "\u5df2\u5c31\u7eea",
  notFound: "\u672a\u627e\u5230",
  apiKey: "API \u5bc6\u94a5",
  configured: "\u5df2\u914d\u7f6e",
  missingAPIKey: "\u672a\u914d\u7f6e\uff0c\u8bf7\u5728\u4e0b\u65b9\u586b\u5199",
  apiKeyPlaceholder: "\u8bf7\u8f93\u5165 API \u5bc6\u94a5",
  baseURL: "\u63a5\u53e3\u5730\u5740",
  baseURLHelp: "OpenAI \u517c\u5bb9\u63a5\u53e3\u901a\u5e38\u4ee5 /v1 \u7ed3\u5c3e\u3002",
  model: "\u6a21\u578b",
  modelHelp: "\u586b\u5199\u670d\u52a1\u5546\u63d0\u4f9b\u7684\u5b8c\u6574\u6a21\u578b ID\u3002",
  testConnection: "\u6d4b\u8bd5\u8fde\u63a5",
  testing: "\u6d4b\u8bd5\u4e2d...",
  connectionSuccessful: "\u8fde\u63a5\u6210\u529f",
  connectionFailed: "\u8fde\u63a5\u5931\u8d25",
  captureOCR: "\u622a\u56fe\u4e0e OCR",
  captureOCRDescription: "\u8bbe\u7f6e\u622a\u56fe\u65b9\u5f0f\u548c\u672c\u5730\u6587\u5b57\u8bc6\u522b\u3002",
  captureShortcut: "\u622a\u56fe\u7ffb\u8bd1\u5feb\u6377\u952e",
  screenshotShortcut: "\u622a\u56fe\u6d82\u9e26\u5feb\u6377\u952e",
  screenshotShortcutHelp: "\u5168\u5c40\u5feb\u6377\u952e\uff0c\u9009\u533a\u540e\u53ef\u6d82\u9e26\u3001\u590d\u5236\u6216\u4fdd\u5b58\u56fe\u7247\u3002",
  record: "\u5f55\u5165",
  recording: "\u6b63\u5728\u5f55\u5165...",
  pressShortcut: "\u8bf7\u6309\u4e0b\u65b0\u7684\u5feb\u6377\u952e\u7ec4\u5408...",
  shortcutHelp: "选中文字后按快捷键原位翻译；未选中或不支持时，框选翻译。",
  rapidOCRPath: "RapidOCR \u8def\u5f84",
  rapidOCRPathHelp: "\u53ef\u586b\u5199\u6587\u4ef6\u5939\u6216 rapidocr_json.exe \u5b8c\u6574\u8def\u5f84\u3002",
  startWithWindows: "\u5f00\u673a\u81ea\u542f",
  startWithWindowsDescription: "保存后，登录 Windows 时启动当前版本。",
  keepOCRReady: "\u4fdd\u6301 OCR \u9884\u70ed",
  keepOCRReadyDescription: "连续截图时复用本地识别引擎。",
  ocrIdle: "空闲多久后释放 OCR 内存",
  ocrAlwaysReady: "始终保留",
  lowMemoryMode: "低内存模式",
  lowMemoryHelp: "使用软件渲染，减少截图时的内存占用。拖动可能略有延迟。保存后从托盘退出并重新打开生效。",
  ocrIdleHelp: "下次框选翻译时自动唤醒引擎，首次识别可能稍慢。",
  translation: "\u7ffb\u8bd1",
  translationDescription: "\u8c03\u6574\u81ea\u52a8\u7ffb\u8bd1\u884c\u4e3a\u548c\u4e13\u7528\u672f\u8bed\u3002",
  targetLanguage: "翻译目标语言",
  ocrLanguage: "本地 OCR 识别语言",
  ocrDefault: "默认（中文 + 英文）",
  ocrThai: "泰语 + 英文",
  ocrAuto: "自动 · 中文、英文、泰语",
  ocrAutoHelp: "两个本地模型并行识别，按行选取结果。会占用更多 CPU 和内存。首次保存将从 ModelScope 下载约 7.6 MiB 的泰语包。",
  ocrLanguageHelp: "直接看图和选词翻译会跳过本地 OCR。",
  ocrDownload: "首次保存将从 ModelScope 下载泰语模型（约 7.6 MiB），需使用随包 RapidOCR。直接看图无需下载。",
  detectDirection: "自动识别",
  detectDirectionDescription: "中文译成英文，泰语等其他语言译成简体中文。",
  copyAutomatically: "\u81ea\u52a8\u590d\u5236",
  copyAutomaticallyDescription: "\u7ffb\u8bd1\u5b8c\u6210\u540e\u81ea\u52a8\u590d\u5236\u5230\u526a\u8d34\u677f\u3002",
  translationTimeout: "\u7ffb\u8bd1\u8d85\u65f6\uff08\u79d2\uff09",
  translationTimeoutHelp: "\u7ffb\u8bd1\u957f\u65f6\u95f4\u65e0\u54cd\u5e94\u65f6\u81ea\u52a8\u53d6\u6d88\u3002",
  customInstructions: "\u81ea\u5b9a\u4e49\u6307\u4ee4",
  customInstructionsPlaceholder: "\u53ef\u9009\uff1a\u8bed\u6c14\u3001\u683c\u5f0f\u6216\u9886\u57df\u8981\u6c42",
  glossary: "\u672f\u8bed\u8868",
  glossaryPlaceholder: "API -> \u63a5\u53e3\ncommit -> \u63d0\u4ea4",
  glossaryHelp: "\u6bcf\u884c\u4e00\u7ec4\uff1a\u539f\u6587 -> \u8bd1\u6587\u3002",
  recentTranslations: "\u6700\u8fd1\u7ffb\u8bd1",
  recentTranslationsDescription: "点击记录展开全文，复制时包含原文和译文。",
  clear: "\u6e05\u7a7a",
  clearHistory: "\u6e05\u7a7a\u7ffb\u8bd1\u5386\u53f2",
  noRecentTranslations: "\u6682\u65e0\u7ffb\u8bd1\u8bb0\u5f55\u3002",
  loadingHistory: "\u6b63\u5728\u52a0\u8f7d\u5386\u53f2\u8bb0\u5f55...",
  copyHistoryEntry: "复制原文和译文",
  copied: "已复制",
  partialTranslation: "翻译中断，以下内容尚未完成。",
  retry: "重新翻译",
  copyFailed: "复制失败，请重试。",
  openLogs: "\u6253\u5f00\u65e5\u5fd7",
  unsavedHint: "\u4fdd\u5b58\u540e\u5e94\u7528\u66f4\u6539\u3002",
  cancel: "\u53d6\u6d88",
  saveChanges: "\u4fdd\u5b58\u66f4\u6539",
  saving: "\u6b63\u5728\u4fdd\u5b58..."
};

export const settingsMessages: Record<SettingsLocale, SettingsMessages> = {
  "zh-CN": chinese,
  en: english
};
