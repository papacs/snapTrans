import type {
  AppConfig,
  CapturePayload,
  EnvironmentStatus,
  GenerationEvent,
  HistoryEntry,
  ManualScrollStatus,
  OCRResultEvent,
  OCRResultPayload,
  ScrollCaptureRegion,
  ScrollCaptureStepResult,
  SelectionRegion,
  TranslationRegion,
  TranslationDirection,
  TranslationDirectionEvent,
  TranslationTokenEvent,
  TextRegionsEvent,
  WorkflowErrorPayload
} from "../services/backend";

declare global {
  interface Window {
    go?: {
      desktop?: {
        App?: {
          StartTextAction: (request: import("../services/backend").TextActionRequest) => Promise<void>;
          CancelTextAction: (id: string) => Promise<void>;
          SetHistoryFavorite: (id: string, favorite: boolean) => Promise<void>;
          SaveLearningCard: (source: string, meaning: string, example: string) => Promise<void>;
          DeleteSavedEntry: (id: string) => Promise<void>;
          ActivePinCount: () => Promise<number>;
          RestorePins: () => Promise<void>;
          ClosePins: () => Promise<void>;
          PinImage: (request: {image: string; x: number; y: number}) => Promise<void>;
          ExportMarkdown: (text: string) => Promise<string>;
          LoadConfig: () => Promise<AppConfig>;
          FrontendReady: () => Promise<void>;
          SaveConfig: (config: AppConfig) => Promise<void>;
          SaveSettings: (config: AppConfig, autoStart: boolean) => Promise<void>;
          TriggerTranslation: () => Promise<void>;
          TranslateSelection: (id: string, direction: TranslationDirection, generation: number) => Promise<void>;
          RefreshSelection: (id: string, direction: TranslationDirection, generation: number) => Promise<void>;
          ReportTranslationTiming: (generation: number, mode: string, origin: string, milestone: string, elapsedMS: number) => Promise<void>;
          TriggerCapture: () => Promise<void>;
          TriggerScreenshot: () => Promise<void>;
          TriggerReply: () => Promise<void>;
          WarmReply: (scene: import("../utils/reply").ReplyScene, inputMode: "ocr" | "image") => Promise<void>;
          ShowCaptureWindow: () => Promise<void>;
          ShowCaptureWindowForCapture: (captureId: number) => Promise<boolean>;
          BeginScrollingScreenshot: (region: ScrollCaptureRegion) => Promise<ManualScrollStatus>;
          StepScrollingScreenshot: () => Promise<ScrollCaptureStepResult>;
          FinishScrollingScreenshot: () => Promise<CapturePayload>;
          CancelScrollingScreenshot: () => Promise<void>;
          ProcessImage: (base64Crop: string, direction: TranslationDirection, generation?: number) => Promise<void>;
          TranslateRegion: (region: TranslationRegion, direction: TranslationDirection, generation?: number) => Promise<void>;
          ExtractText: (base64Image: string) => Promise<OCRResultPayload>;
          HideWindow: () => Promise<void>;
          QuitApp: () => Promise<void>;
          ShowSettings: () => Promise<void>;
          ShowSettingsWindow: () => Promise<void>;
          GetHistory: () => Promise<HistoryEntry[]>;
          ClearHistory: () => Promise<void>;
          TestConnection: (config: AppConfig) => Promise<void>;
          GetCodexStatus: (path: string) => Promise<import("../services/backend").CodexStatus>;
          LoginCodex: (path: string) => Promise<void>;
          CancelCodexLogin: () => Promise<void>;
          GetEnvironmentStatus: () => Promise<EnvironmentStatus>;
          SetAutoStart: (enabled: boolean) => Promise<void>;
          IsAutoStartEnabled: () => Promise<boolean>;
          GetVersion: () => Promise<string>;
          OpenLogFolder: () => Promise<void>;
          SaveScreenshot: (dataUrl: string) => Promise<string>;
        };
      };
    };
    runtime?: {
      EventsOn: <T = unknown>(eventName: string, callback: (payload: T) => void) => (() => void) | void;
      EventsOff?: (eventName: string) => void;
      WindowMinimise?: () => void;
      ClipboardSetText?: (text: string) => Promise<void | boolean>;
    };
  }
}

export interface BackendEvents {
  "capture-start": CapturePayload;
  "ocr-start": GenerationEvent;
  "ocr-result": OCRResultEvent;
  "text-regions": TextRegionsEvent;
  "translation-direction": TranslationDirectionEvent;
  "translation-start": GenerationEvent;
  "translation-token": TranslationTokenEvent;
  "translation-done": GenerationEvent;
  "workflow-error": WorkflowErrorPayload;
  "settings-open": Record<string, never>;
}
