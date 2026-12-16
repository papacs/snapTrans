<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { Check, Image as ImageIcon, RefreshCw, ScanText } from "lucide-vue-next";
import type { AppConfig } from "../services/backend";
import { toolbarPosition } from "../utils/annotations";

type Language = AppConfig["targetLanguage"];
const props = defineProps<{
  locale: string;
  mode: "image" | "ocr" | "selection";
  language: AppConfig["ocrLanguage"];
  target: Language;
  viewport: { width: number; height: number };
}>();
const emit = defineEmits<{
  target: [language: Language];
  input: [mode: "image" | AppConfig["ocrLanguage"]];
  refresh: [];
}>();
const en = computed(() => props.locale === "en");
const title = computed(() => en.value ? "Retranslate" : "重新翻译");
const targets = ["to-zh", "to-en", "to-th"] as const;
const ocrLanguages = ["default", "th", "auto"] as const;
const labels = computed(() => en.value
  ? { "to-zh": "Chinese", "to-en": "English", "to-th": "Thai", default: "Chinese + English", th: "Thai + English", auto: "Auto · Chinese, English, Thai" }
  : { "to-zh": "中文", "to-en": "英语", "to-th": "泰语", default: "中文 + 英文", th: "泰语 + 英文", auto: "自动 · 中文、英文、泰语" });
const anchor = ref<HTMLButtonElement>();
const panel = ref<HTMLElement>();
const open = ref(false);
const position = ref({ left: "0px", top: "0px" });

function place() {
  if (!anchor.value || !panel.value) return;
  const point = toolbarPosition(anchor.value.getBoundingClientRect(), props.viewport, panel.value.getBoundingClientRect(), 6);
  position.value = { left: point.x + "px", top: point.y + "px" };
}
watch(() => [props.viewport.width, props.viewport.height], place, { flush: "post" });
function dismiss() {
  open.value = false;
  window.removeEventListener("keydown", escape, true);
  document.removeEventListener("mousedown", outside, true);
}
function escape(event: KeyboardEvent) {
  if (event.key !== "Escape") return;
  event.stopPropagation();
  event.preventDefault();
  dismiss();
  anchor.value?.focus();
}
function outside(event: MouseEvent) {
  if (event.target instanceof Node && !panel.value?.contains(event.target) && !anchor.value?.contains(event.target)) dismiss();
}
async function toggle() {
  if (open.value) return dismiss();
  open.value = true;
  window.addEventListener("keydown", escape, true);
  document.addEventListener("mousedown", outside, true);
  await nextTick();
  place();
  panel.value?.focus({preventScroll:true});
}
onBeforeUnmount(dismiss);
</script>

<template>
  <button ref="anchor" type="button" data-testid="retranslate" :title="title" :aria-label="title"
    aria-haspopup="dialog" :aria-expanded="open" @click="toggle"
    class="inline-flex h-8 w-8 items-center justify-center rounded-md border border-slate-300 bg-white text-slate-800 hover:bg-slate-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-slate-100 dark:hover:bg-zinc-800">
    <RefreshCw class="h-4 w-4" />
  </button>
  <aside v-if="open" ref="panel" role="dialog" tabindex="-1" :aria-label="title" data-testid="retranslate-menu"
    :style="position" class="fixed z-[60] max-h-[calc(100vh-16px)] w-[min(250px,calc(100vw-16px))] overflow-auto rounded-xl border border-slate-200 bg-white p-2 text-xs text-slate-800 shadow-xl outline-none dark:border-zinc-700 dark:bg-zinc-950 dark:text-zinc-100">
    <div class="mb-2 flex items-center justify-between px-2 pt-1">
      <strong>{{ title }}</strong>
      <span class="text-[11px] text-slate-500 dark:text-zinc-400">{{ en ? "This selection only" : "仅本次选区" }}</span>
    </div>
    <div class="grid grid-cols-3 gap-1 rounded-lg bg-slate-100 p-1 dark:bg-zinc-800">
      <button v-for="value in targets" :key="value" type="button" :data-testid="'target-'+value" :aria-pressed="target === value"
        class="rounded-md py-1.5 hover:bg-white/70 dark:hover:bg-zinc-700"
        :class="target === value && 'bg-white font-semibold text-emerald-700 shadow-sm dark:bg-zinc-700 dark:text-emerald-300'"
        @click="dismiss(); if (target !== value) emit('target', value)">{{ labels[value] }}</button>
    </div>
    <template v-if="mode !== 'selection'">
      <div class="mb-1 mt-3 px-2 text-[11px] text-slate-500 dark:text-zinc-400">{{ en ? 'Local OCR · Send text only' : '本地 OCR · 只发送文字' }}</div>
      <button v-for="value in ocrLanguages" :key="value" type="button" :data-testid="'ocr-'+value" class="choice"
        :disabled="mode === 'ocr' && language === value" @click="dismiss(); emit('input',value)">
        <ScanText class="h-4 w-4" />{{ labels[value] }}
        <Check v-if="mode === 'ocr' && language === value" class="ml-auto h-4 w-4 text-emerald-600" />
      </button>
      <button type="button" class="choice" data-testid="use-image" :disabled="mode === 'image'" @click="dismiss(); emit('input','image')">
        <ImageIcon class="h-4 w-4" />{{ en ? 'Vision · Send selected image' : '直接看图 · 发送选区图片' }}
        <Check v-if="mode === 'image'" class="ml-auto h-4 w-4 text-emerald-600" />
      </button>
    </template>
    <div class="mt-1 border-t border-slate-200 pt-1 dark:border-zinc-800">
      <button type="button" class="choice font-medium text-emerald-700 dark:text-emerald-300" data-testid="regenerate" @click="dismiss(); emit('refresh')">
        <RefreshCw class="h-4 w-4" />{{ en ? "Generate again" : "重新生成译文" }}
      </button>
      <div class="px-2 pb-1 text-[11px] text-slate-500 dark:text-zinc-400">
        {{ mode === 'image' ? (en ? 'Uses selected image' : '当前发送选区图片') : (en ? 'Text only' : '当前只发送文字') }} · {{ en ? 'May incur charges' : '可能产生费用' }}
      </div>
    </div>
  </aside>
</template>

<style scoped>
.choice {display:flex; width:100%; gap:0.5rem; padding:0.5rem; align-items:center; text-align:left; border-radius:0.4rem;}
.choice:hover:enabled {background:rgb(16 185 129 / 0.1);}
</style>
