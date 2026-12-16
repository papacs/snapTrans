<script setup lang="ts">
import { computed } from "vue";
import { Check, AlertCircle, ChevronRight } from "lucide-vue-next";
import type { EnvironmentStatus } from "../services/backend";
import type { SettingsSection } from "../utils/settings-navigation";

const props = defineProps<{ status: EnvironmentStatus; locale: string; api: boolean }>();
defineEmits<{ navigate: [section: SettingsSection] }>();
const en = computed(() => props.locale === "en");
const health = computed(() => props.status.ocrStatus ?? (props.status.ocrReady ? "verified" : "missing"));
const ocrText = computed(() => ({
  preview: en.value ? "Browser preview" : "浏览器预览",
  verified: en.value ? "Model files verified" : "模型文件校验通过",
  missing: en.value ? "Check the executable path" : "请检查程序路径",
  models: en.value ? "Re-extract the complete OCR folder" : "模型或字典缺失或损坏，请重新解压完整包",
  custom: en.value ? "Custom installation · models unverified" : "自定义安装，模型未校验",
  unsupported: en.value ? "Thai requires bundled RapidOCR" : "泰语需要随附的 RapidOCR",
  thai: en.value ? "Save Thai + English or Auto to prepare the pack" : "请保存“泰语 + 英文”或“自动”以准备识别包"
})[health.value]);
</script>

<template>
  <p v-if="health === 'preview'" class="mb-4 text-xs text-slate-500 dark:text-zinc-400" data-testid="ocr-status">
    {{ en ? 'Browser preview · OCR and shortcut checks require the desktop app.' : '浏览器预览 · 请在桌面版中检查 OCR 和快捷键。' }}
  </p>
  <div v-else class="mb-4" data-testid="environment-checks">
    <p class="mb-1.5 text-[11px] text-slate-500 dark:text-zinc-400">{{ en ? 'Saved settings' : '已保存的配置' }}</p>
    <div class="grid gap-2" :class="api && 'sm:grid-cols-2'">
      <button type="button" class="settings-status text-left" data-testid="ocr-status"
        :class="status.ocrReady ? 'ok' : 'warning'" :title="status.ocrDetail"
        @click="$emit('navigate', health === 'thai' ? 'translation' : 'capture')">
        <component :is="status.ocrReady ? Check : AlertCircle" class="h-4 w-4 shrink-0" />
        <span>OCR · {{ ocrText }}</span><ChevronRight class="ml-auto h-3.5 w-3.5 shrink-0" />
      </button>
      <div v-if="api" class="settings-status" :class="status.apiKeyConfigured ? 'ok' : 'warning'">
        <component :is="status.apiKeyConfigured ? Check : AlertCircle" class="h-4 w-4 shrink-0" />
        <span>API Key · {{ status.apiKeyConfigured ? (en ? 'Configured' : '已配置') : (en ? 'Missing' : '未配置') }}</span>
      </div>
    </div>
    <button v-if="status.unavailableShortcuts?.length" type="button" class="settings-status warning mt-2 w-full text-left" data-testid="shortcut-warning" @click="$emit('navigate', 'capture')">
      <AlertCircle class="h-4 w-4 shrink-0" />
      {{ en ? 'Shortcut unavailable. Change or save again' : '快捷键未注册，请修改或重新保存' }} · {{ status.unavailableShortcuts.join(' / ') }}
      <ChevronRight class="ml-auto h-3.5 w-3.5 shrink-0" />
    </button>
  </div>
</template>

<style scoped>
.ok { @apply border-emerald-300 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-300; }
.warning { @apply border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300; }
</style>
