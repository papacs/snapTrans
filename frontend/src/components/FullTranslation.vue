<script setup lang="ts">
import { onMounted, ref } from "vue";
import { Copy, Image as ImageIcon, X } from "lucide-vue-next";

defineProps<{ text: string; english: boolean; busy: boolean; notice: string }>();
const emit = defineEmits<{ close: []; image: []; copy: [] }>();
const body = ref<HTMLElement>();
onMounted(() => body.value?.focus({ preventScroll: true }));
</script>

<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/40 p-4"
    data-testid="full-translation-backdrop" @click.self="emit('close')">
    <aside role="dialog" aria-labelledby="full-translation-title" data-testid="full-translation"
      class="flex max-h-full w-full max-w-2xl flex-col rounded-xl border border-slate-200 bg-white p-4 text-slate-900 shadow-xl dark:border-zinc-700 dark:bg-zinc-900 dark:text-white">
      <div class="mb-3 flex items-center justify-between gap-4">
        <strong id="full-translation-title" class="text-sm">{{ english ? "Full translation" : "完整译文" }}</strong>
        <button type="button" aria-label="Close full translation" class="rounded-md p-1 hover:bg-slate-100 dark:hover:bg-zinc-800"
          @click="emit('close')"><X class="h-4 w-4" /></button>
      </div>
      <div ref="body" tabindex="0" class="settings-scrollbar min-h-0 select-text overflow-auto whitespace-pre-wrap break-words pr-2 text-base leading-7 outline-none">{{ text }}</div>
      <div v-if="notice" role="status" class="mt-2 text-xs">{{ notice }}</div>
      <div class="mt-3 flex flex-wrap justify-end gap-2 border-t border-slate-200 pt-3 dark:border-zinc-700">
        <button type="button" data-testid="copy-full-image" class="settings-secondary-button" :disabled="busy" @click="emit('image')">
          <ImageIcon class="h-4 w-4" />{{ english ? 'Copy full text as image' : '复制完整译文图片' }}
        </button>
        <button type="button" data-testid="copy-full-text" class="settings-primary-button" :disabled="busy" @click="emit('copy')">
          <Copy class="h-4 w-4" />{{ english ? 'Copy full text' : '复制全文' }}
        </button>
      </div>
    </aside>
  </div>
</template>
