import { mount } from "@vue/test-utils";
import { defineComponent, h, nextTick, ref } from "vue";
import { afterEach, expect, it, vi } from "vitest";
import { reportTranslationTiming } from "../services/backend";
import { useResultTiming } from "./result-timing";

vi.mock("../services/backend", () => ({
  hasWailsBackend: () => true,
  reportTranslationTiming: vi.fn(async () => {})
}));

afterEach(() => { vi.unstubAllGlobals(); vi.clearAllMocks(); });

it("times only visible results and cancels stale frames without logging source content", async () => {
  const frames = new Map<number, FrameRequestCallback>();
  let index = 0;
  vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => { frames.set(++index, cb); return index; });
  vi.stubGlobal("cancelAnimationFrame", (id: number) => { frames.delete(id); });
  const draw = async () => {
    await nextTick();
    for (const [id, cb] of frames) { frames.delete(id); cb(0); }
  };
  const generation = ref(1);
  const phase = ref("processing");
  const visible = ref(false);
  const panel = document.createElement("div");
  const line = document.createElement("span");
  line.dataset.translationAnchor = "";
  panel.appendChild(line);
  let start!: ReturnType<typeof useResultTiming>;
  const wrapper = mount(defineComponent({
    setup() {
      start = useResultTiming(() => generation.value, () => phase.value, () => visible.value,
        () => phase.value === "done" ? "layout_partial" : "layout_original", () => panel);
      return () => h("div");
    }
  }));
  start("ocr", "release");
  phase.value = "streaming";
  await draw();
  expect(reportTranslationTiming).not.toHaveBeenCalled();
  visible.value = true;
  await draw();
  phase.value = "done";
  await draw();
  expect(reportTranslationTiming).toHaveBeenCalledWith({
    generation: 1, mode: "ocr", origin: "release", milestone: "first_visible", elapsedMS: expect.any(Number)
  });
  generation.value++;
  start("image", "retry");
  phase.value = "streaming";
  await nextTick();
  generation.value++;
  await draw();
  start("selection", "selection");
  phase.value = "error";
  visible.value = false;
  await draw();
  start("image", "release");
  phase.value = "streaming";
  visible.value = true;
  await draw();
  panel.appendChild(line.cloneNode());
  phase.value = "done";
  await draw();
  start("image", "release");
  phase.value = "streaming";
  await draw();
  line.style.fontSize = "12px";
  phase.value = "done";
  await draw();
  wrapper.unmount();
  expect(vi.mocked(reportTranslationTiming).mock.calls.map(([event]) => event.milestone))
    .toEqual(["first_visible", "done", "cancel", "error",
      "first_visible", "layout_original", "done", "layout_partial", "anchors_stable",
      "first_visible", "layout_original", "done", "layout_partial", "anchors_changed"]);
});
