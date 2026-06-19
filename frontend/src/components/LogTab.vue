<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import type { LogEntry } from "../types/log";
import { LOG_PREFIX } from "../utils/logDisplay";

const logEntries = defineModel<LogEntry[]>({ required: true });

const logTabRef = ref<HTMLElement | null>(null);
const logScrollRef = ref<HTMLElement | null>(null);

let resizeObserver: ResizeObserver | undefined;

function scrollToBottom() {
  const el = logScrollRef.value;
  if (!el) return;
  el.scrollTop = el.scrollHeight;
}

watch(
  logEntries,
  () => {
    void nextTick(scrollToBottom);
  },
  { deep: true },
);

onMounted(() => {
  void nextTick(() => {
    resizeObserver = new ResizeObserver(() => scrollToBottom());
    if (logTabRef.value) {
      resizeObserver.observe(logTabRef.value);
    }
  });
});

onUnmounted(() => {
  resizeObserver?.disconnect();
});
</script>

<template>
  <div ref="logTabRef" class="log-tab">
    <div ref="logScrollRef" class="log-scroll">
      <div
        v-for="(entry, index) in logEntries"
        :key="index"
        class="log-line"
        :class="`log-line--${entry.kind}`"
      >
        <span class="log-time">[{{ entry.timestamp }}]</span>
        <span class="log-prefix">{{ LOG_PREFIX[entry.kind] }}</span>
        <span class="log-message">{{ entry.message }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.log-tab {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
}

.log-scroll {
  width: 100%;
  min-height: 0;
  flex: 1;
  overflow: auto;
  padding: 6px 8px;
  border: 1px solid #c0c0c0;
  background: #fafafa;
  font-family: "Cascadia Mono", "SF Mono", "Consolas", "Menlo", "Courier New", monospace;
  font-size: 12px;
  line-height: 1.45;
  letter-spacing: 0.01em;
  box-sizing: border-box;
}

.log-line {
  white-space: pre-wrap;
  word-break: break-word;
}

.log-time {
  color: #8a8886;
  margin-right: 6px;
}

.log-prefix {
  margin-right: 4px;
  font-weight: 600;
}

.log-message {
  color: inherit;
}

.log-line--info {
  color: #323130;
}

.log-line--info .log-prefix {
  color: #0078d4;
}

.log-line--success {
  color: #0b6a0b;
}

.log-line--success .log-prefix {
  color: #107c10;
}

.log-line--fail {
  color: #a4262c;
  font-weight: 700;
}

.log-line--fail .log-prefix {
  color: #c50f1f;
}

.log-line--error {
  color: #751d1d;
  font-weight: 700;
}

.log-line--error .log-prefix {
  color: #a4262c;
}

.log-line--skip {
  color: #605e5c;
  font-style: italic;
}

.log-line--skip .log-prefix {
  color: #797775;
  font-style: normal;
  font-weight: 600;
}
</style>
