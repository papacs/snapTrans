<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { Pin } from "lucide-vue-next";
import { activePinCount, closePins, restorePins } from "../services/backend";

const props = defineProps<{ locale: string }>();
const en = computed(() => props.locale === "en");
const count = ref(0);
const busy = ref(false);
const confirming = ref(false);
const status = ref<"idle" | "restored" | "error">("idle");
let sequence = 0;

async function refresh() {
  if (busy.value) return;
  const id = ++sequence;
  confirming.value = false;
  status.value = "idle";
  try {
    const current = await activePinCount();
    if (id === sequence) count.value = current;
  } catch {
    if (id === sequence) status.value = "error";
  }
}

async function apply(action: "restore" | "close") {
  if (busy.value) return;
  ++sequence;
  busy.value = true;
  confirming.value = false;
  status.value = "idle";
  try {
    if (action === "restore") {
      await restorePins();
      status.value = "restored";
    } else {
      await closePins();
      count.value = 0;
    }
  } catch {
    status.value = "error";
  } finally {
    busy.value = false;
  }
}

onMounted(() => {
  void refresh();
  window.addEventListener("focus", refresh);
});
onBeforeUnmount(() => {
  ++sequence;
  window.removeEventListener("focus", refresh);
});
</script>

<template>
  <section v-if="count || status === 'error'" data-testid="pin-controls"
    class="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-200 bg-emerald-50/70 px-3.5 py-3 dark:border-emerald-800 dark:bg-emerald-950/40">
    <div class="flex items-center gap-2.5">
      <Pin class="h-4 w-4 shrink-0 text-emerald-700 dark:text-emerald-400" aria-hidden="true" />
      <div>
        <h2 class="settings-toggle-title">{{ en ? "Desktop pins" : "桌面贴钉" }}<span v-if="count" class="ml-2 tabular-nums text-emerald-700 dark:text-emerald-400">{{ count }}</span></h2>
        <p class="settings-toggle-description" role="status">
          <template v-if="status === 'error'">{{ en ? "Could not manage pins. Try again." : "操作失败，请重试。" }}</template>
          <template v-else-if="confirming">{{ en ? "Close all pinned images?" : "要关闭所有贴钉吗？" }}</template>
          <template v-else-if="status === 'restored'">{{ en ? "Pins are interactive again." : "已恢复交互和不透明度" }}</template>
          <template v-else>{{ en ? "Restore mouse input and opacity." : "关闭鼠标穿透，恢复不透明度" }}</template>
        </p>
      </div>
    </div>
    <div class="ml-auto flex flex-wrap items-center gap-1">
      <button v-if="!count" type="button" class="settings-secondary-button" @click="refresh">{{ en ? "Retry" : "重试" }}</button>
      <template v-else-if="confirming">
        <button type="button" class="settings-tertiary-button" @click="confirming = false">{{ en ? "Cancel" : "取消" }}</button>
        <button type="button" data-testid="confirm-close-pins" class="h-9 rounded-lg bg-rose-600 px-3 text-xs font-semibold text-white hover:bg-rose-700"
          @click="apply('close')">{{ en ? "Confirm close" : "确认关闭" }}</button>
      </template>
      <template v-else>
        <button type="button" class="settings-secondary-button" data-testid="restore-pins" :disabled="busy" @click="apply('restore')">{{ en ? "Unlock pins" : "恢复交互" }}</button>
        <button type="button" class="settings-tertiary-button hover:text-rose-600 dark:hover:text-rose-400" data-testid="close-pins" :disabled="busy"
          @click="status = 'idle'; confirming = true">{{ en ? "Close all" : "关闭全部" }}</button>
      </template>
    </div>
  </section>
</template>
