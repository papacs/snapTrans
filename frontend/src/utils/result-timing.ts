import { onBeforeUnmount, watch } from "vue";
import { hasWailsBackend, reportTranslationTiming, type TranslationTiming } from "../services/backend";

type Measurement = Pick<TranslationTiming, "generation" | "mode" | "origin"> & {
  started: number; visible: boolean; anchors?: Map<Element,string>;
};

// Compare existing rendered nodes, ignoring newly added rows. Neither
// coordinates, text nor style values leave the renderer.
function snapshot(panel: HTMLElement) {
  const marks = new Map<Element,string>();
  for (const element of panel.querySelectorAll<HTMLElement>("[data-translation-anchor]")) {
    const {x,y,width,height} = element.getBoundingClientRect();
    marks.set(element,[x,y,width,height,element.style.fontSize,element.style.lineHeight].join("/"));
  }
  return marks;
}

// Use a post-render watcher and the next animation frame as a proxy for
// display time. The provider may emit row IDs before the first usable word.
export function useResultTiming(generation: () => number, phase: () => string, readable: () => boolean,
                                layout?: () => Extract<TranslationTiming["milestone"], `layout_${string}`>,
                                panel?: () => HTMLElement | null) {
  let current: Measurement | undefined;
  let frame: number | undefined;
  function report(event: TranslationTiming["milestone"]) {
    if (!current) return;
    const {started, generation, mode, origin} = current;
    const elapsedMS = Math.round(performance.now() - started);
    void reportTranslationTiming({generation, mode, origin, milestone: event, elapsedMS}).catch(() => {});
    if (layout && mode === "image" && (event === "first_visible" || event === "done")) {
      const milestone = layout();
      void reportTranslationTiming({generation, mode, origin, milestone, elapsedMS}).catch(() => {});
      const root = panel?.();
      if (!root) return;
      if (event === "first_visible" && milestone === "layout_original" && phase() === "streaming") {
        current.anchors = snapshot(root);
      } else if (event === "done" && current.anchors?.size) {
        const final = snapshot(root);
        const stable = [...current.anchors].every(([node,mark]) => final.get(node) === mark);
        void reportTranslationTiming({generation,mode,origin,elapsedMS,
          milestone: stable ? "anchors_stable" : "anchors_changed"}).catch(() => {});
      }
    }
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
