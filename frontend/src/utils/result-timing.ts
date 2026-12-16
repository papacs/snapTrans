import { onBeforeUnmount, watch } from "vue";
import { hasWailsBackend, reportTranslationTiming, type TranslationTiming } from "../services/backend";

type Measurement = Pick<TranslationTiming, "generation" | "mode" | "origin"> & { started: number; visible: boolean };

// Use a post-render watcher and the next animation frame as a proxy for
// display time. The provider may emit row IDs before the first usable word.
export function useResultTiming(generation: () => number, phase: () => string, readable: () => boolean) {
  let current: Measurement | undefined;
  let frame: number | undefined;
  function report(event: TranslationTiming["milestone"]) {
    if (!current) return;
    const {started, generation, mode, origin} = current;
    void reportTranslationTiming({generation, mode, origin, milestone: event, elapsedMS: Math.round(performance.now() - started)}).catch(() => {});
  }
  function stop(reason: "done" | "partial" | "error" | "cancel" = "cancel") {
    if (frame !== undefined) window.cancelAnimationFrame(frame);
    frame = undefined;
    report(reason);
    current = undefined;
  }
  watch(generation, () => stop(), { flush: "sync" });
  watch([phase, readable], () => {
    if (!current || frame !== undefined) return;
    if (!readable() && !["done", "partial", "error"].includes(phase())) return;
    const pending = current;
    frame = window.requestAnimationFrame(() => {
      frame = undefined;
      if (pending !== current) return;
      if (!current.visible && readable()) {
        report("first_visible");
        current.visible = true;
      }
      const state = phase();
      if (state === "done" || state === "partial" || state === "error") stop(state);
    });
  }, {flush: "post"});
  onBeforeUnmount(() => stop());
  return (mode: Measurement["mode"], origin: Measurement["origin"]) => {
    if (!hasWailsBackend() || typeof window.requestAnimationFrame !== "function") return;
    stop();
    current = {generation: generation(), mode, origin, started: performance.now(), visible: false};
  };
}
