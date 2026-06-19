<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { Dialogs, Events } from "@wailsio/runtime";
import { useDialog, useMessage } from "naive-ui";
import FileIcon from "../components/icons/FileIcon.vue";
import FolderIcon from "../components/icons/FolderIcon.vue";
import LogTab from "../components/LogTab.vue";
import RecoveryTargetsTab from "../components/dateRecovery/RecoveryTargetsTab.vue";
import MatchStrategyTab from "../components/dateRecovery/MatchStrategyTab.vue";
import BuiltinRulesTab from "../components/dateRecovery/BuiltinRulesTab.vue";
import AutoDetectTab from "../components/dateRecovery/AutoDetectTab.vue";
import CustomRulesTab from "../components/dateRecovery/CustomRulesTab.vue";
import type { PhotoScope, ProcessSettings } from "../types/exif";
import type { LogEntry, LogKind } from "../types/log";
import { loadAppSettings, saveAppSettings } from "../utils/appSettingsStorage";
import { ExifService } from "../../bindings/github.com/jtyoui/exif";
import type { DatePatternRule, MatchedFileEntry } from "../types/dateRecovery";
import { isDetectedRule, manualDetectTemplateRules, mergeDetectedRules } from "../utils/mergeDetectedRules";
import { formatLogTimestamp, isLogKind } from "../utils/logDisplay";

const message = useMessage();
const dialog = useDialog();
const persisted = loadAppSettings();
const activeTab = ref(persisted.activeTab);
const logEntries = ref<LogEntry[]>([]);

const settings = ref<ProcessSettings>(persisted.settings);

let saveTimer: ReturnType<typeof setTimeout> | undefined;

function scheduleSave() {
  if (saveTimer) clearTimeout(saveTimer);
  saveTimer = setTimeout(() => {
    saveAppSettings(settings.value, activeTab.value);
  }, 300);
}

watch(settings, scheduleSave, { deep: true });
watch(activeTab, scheduleSave);

const processing = ref(false);
const scanning = ref(false);
const hasScanned = ref(false);
const isSelectedScope = computed(() => settings.value.scope === "selected");
const processDisabled = computed(
  () =>
    processing.value ||
    (settings.value.dateRecovery.matchMode === "selected_only" && !hasScanned.value),
);
const sourceLabelText = computed(() => (isSelectedScope.value ? "源文件" : "源文件夹"));
const sourcePlaceholder = computed(() =>
  isSelectedScope.value
    ? "请输入或选择源文件，多个路径用 ; 分隔"
    : "请输入或选择源文件夹路径",
);

const mediaFilters = [
  {
    DisplayName: "照片和视频",
    Pattern:
      "*.jpg;*.jpeg;*.png;*.tif;*.tiff;*.heic;*.webp;*.bmp;*.gif;*.mp4;*.mov;*.avi;*.mkv;*.m4v;*.3gp",
  },
];

const tabs = [
  { key: "targets", label: "恢复目标" },
  { key: "strategy", label: "匹配策略" },
  { key: "builtin", label: "内置规则" },
  { key: "custom", label: "自定义规则" },
  { key: "detect", label: "手动识别" },
  { key: "log", label: "日志" },
];

const tabKeys = tabs.map((tab) => tab.key);

function onTabKeydown(event: KeyboardEvent) {
  const currentIndex = tabKeys.indexOf(activeTab.value);
  if (currentIndex < 0) return;

  if (event.key === "ArrowRight") {
    event.preventDefault();
    activeTab.value = tabKeys[(currentIndex + 1) % tabKeys.length];
  } else if (event.key === "ArrowLeft") {
    event.preventDefault();
    activeTab.value = tabKeys[(currentIndex - 1 + tabKeys.length) % tabKeys.length];
  }
}

function appendLog(kind: LogKind, message: string) {
  logEntries.value.push({
    kind,
    message,
    timestamp: formatLogTimestamp(),
  });
}

function parseUILogEntry(data: unknown): LogEntry | null {
  if (!data || typeof data !== "object") return null;
  const record = data as Record<string, unknown>;
  const kind = record.kind;
  const message = record.message;
  if (typeof kind !== "string" || !isLogKind(kind) || typeof message !== "string") {
    return null;
  }
  return {
    kind,
    message,
    timestamp: formatLogTimestamp(),
  };
}

let offUILog: (() => void) | undefined;

onMounted(() => {
  offUILog = Events.On("ui-log", (event) => {
    const entry = parseUILogEntry(event.data);
    if (entry) {
      logEntries.value.push(entry);
    }
  });
});

onUnmounted(() => {
  offUILog?.();
});

function formatProcessDialogContent(result: string): string {
  const statsLine = result.split("\n")[0]?.trim() ?? result;

  const legacy = statsLine.match(
    /^共 (\d+) 个文件，成功 (\d+)，跳过 (\d+)，已是正确时间 (\d+)，失败 (\d+)$/,
  );
  if (legacy) {
    const [, total, success, skip, unchanged, failed] = legacy;
    const skipped = Number(skip) + Number(unchanged);
    return `共 ${total} 个文件\n成功 ${success}\n失败 ${failed}\n跳过 ${skipped}`;
  }

  const simplified = statsLine.match(/^共 (\d+) 个文件，成功 (\d+)，失败 (\d+)，跳过 (\d+)$/);
  if (simplified) {
    const [, total, success, failed, skipped] = simplified;
    return `共 ${total} 个文件\n成功 ${success}\n失败 ${failed}\n跳过 ${skipped}`;
  }

  return statsLine;
}

async function pickSource() {
  try {
    if (isSelectedScope.value) {
      const path = await Dialogs.OpenFile({
        CanChooseDirectories: false,
        CanChooseFiles: true,
        AllowsMultipleSelection: true,
        Filters: mediaFilters,
        Title: "选择源文件（可多选）",
      });
      if (!path) return;
      settings.value.sourceFolder = Array.isArray(path) ? path.join("; ") : path;
      settings.value.dateRecovery.detectedRules = [];
      settings.value.dateRecovery.unmatchedFiles = [];
      hasScanned.value = false;
      return;
    }

    const path = await Dialogs.OpenFile({
      CanChooseDirectories: true,
      CanChooseFiles: false,
      Title: "选择源文件夹",
    });
    if (!path) return;
    settings.value.sourceFolder = path;
    settings.value.dateRecovery.detectedRules = [];
    settings.value.dateRecovery.unmatchedFiles = [];
    hasScanned.value = false;
  } catch (err) {
    message.error(`选择失败: ${String(err)}`);
  }
}

async function pickDestination() {
  try {
    const path = await Dialogs.OpenFile({
      CanChooseDirectories: true,
      CanChooseFiles: false,
      Title: "选择目标文件夹",
    });
    if (!path) return;
    settings.value.destinationFolder = path;
  } catch (err) {
    message.error(`选择文件夹失败: ${String(err)}`);
  }
}

async function processPhotos() {
  const sourcePath = settings.value.sourceFolder.trim();
  if (!sourcePath) {
    message.warning(isSelectedScope.value ? "请先填写或选择源文件" : "请先填写或选择源文件夹");
    return;
  }

  if (settings.value.dateRecovery.targets.length === 0) {
    message.warning("请至少选择一个恢复目标");
    activeTab.value = "targets";
    return;
  }

  const invalidCustomRule = settings.value.dateRecovery.customRules.find(
    (rule) => rule.enabled && (!rule.label.trim() || !rule.format.trim()),
  );
  if (invalidCustomRule) {
    message.warning("自定义规则须填写名称和格式后才能启用");
    activeTab.value = "custom";
    return;
  }

  const { matchMode, builtinRules, customRules, detectedRules } = settings.value.dateRecovery;
  if (matchMode === "priority") {
    const hasEnabledBuiltin = builtinRules.some((rule) => rule.enabled);
    const hasEnabledCustom = customRules.some(
      (rule) => rule.enabled && rule.label.trim() && rule.format.trim(),
    );
    if (!hasEnabledBuiltin && !hasEnabledCustom) {
      message.warning("请至少在内置规则或自定义规则中勾选一条规则");
      activeTab.value = "builtin";
      return;
    }
  } else if (detectedRules.length === 0) {
    message.warning("请先在手动识别中扫描文件");
    activeTab.value = "detect";
    return;
  } else if (
    !detectedRules.some(
      (rule) =>
        rule.enabled &&
        isDetectedRule(rule) &&
        (rule.matchedFiles ?? []).some((file) => file.enabled !== false),
    )
  ) {
    message.warning("请在手动识别中勾选至少一条已识别的规则及文件");
    activeTab.value = "detect";
    return;
  }

  settings.value.sourceFolder = sourcePath;

  processing.value = true;
  appendLog("info", "开始处理文件...");

  try {
    const result = await ExifService.ProcessPhotos(JSON.stringify(settings.value));
    if (result.trim() === "未找到可处理的照片或视频文件") {
      appendLog("info", "未找到可处理的照片或视频文件");
      message.info("未找到可处理的照片或视频文件");
      return;
    }
    dialog.success({
      title: "处理完成",
      content: formatProcessDialogContent(result),
      positiveText: "确定",
    });
  } catch (err) {
    const errorText = String(err);
    dialog.error({
      title: "处理失败",
      content: errorText,
      positiveText: "确定",
    });
  } finally {
    processing.value = false;
    settings.value.dateRecovery.detectedRules = [];
    settings.value.dateRecovery.unmatchedFiles = [];
    hasScanned.value = false;
  }
}

function onScopeChange(value: PhotoScope) {
  if (settings.value.scope !== value) {
    settings.value.sourceFolder = "";
    settings.value.dateRecovery.detectedRules = [];
    settings.value.dateRecovery.unmatchedFiles = [];
    hasScanned.value = false;
  }
  settings.value.scope = value;
}

function normalizeMatchedFiles(files?: MatchedFileEntry[]): MatchedFileEntry[] {
  return (files ?? []).map((file) => ({
    ...file,
    enabled: file.enabled !== false,
  }));
}

function normalizeDetectedRules(rules: DatePatternRule[]): DatePatternRule[] {
  return rules.map((rule) => ({
    ...rule,
    enabled: rule.enabled !== false,
    matchedFiles: normalizeMatchedFiles(rule.matchedFiles),
  }));
}

function scanFilenamePatterns() {
  if (scanning.value) return;

  const sourcePath = settings.value.sourceFolder.trim();
  if (!sourcePath) {
    message.warning(isSelectedScope.value ? "请先填写或选择源文件" : "请先填写或选择源文件夹");
    return;
  }

  void runFilenameScan(sourcePath);
}

function parseDetectResponse(raw: string): {
  fileCount: number;
  rules: DatePatternRule[];
  unmatchedFiles: MatchedFileEntry[];
} {
  const parsed = JSON.parse(raw) as unknown;
  if (Array.isArray(parsed)) {
    return { fileCount: -1, rules: normalizeDetectedRules(parsed as DatePatternRule[]), unmatchedFiles: [] };
  }
  if (parsed && typeof parsed === "object") {
    const record = parsed as Record<string, unknown>;
    const rules = Array.isArray(record.rules)
      ? normalizeDetectedRules(record.rules as DatePatternRule[])
      : [];
    const unmatchedFiles = Array.isArray(record.unmatchedFiles)
      ? normalizeMatchedFiles(record.unmatchedFiles as MatchedFileEntry[])
      : [];
    const fileCount = typeof record.fileCount === "number" ? record.fileCount : 0;
    return { fileCount, rules, unmatchedFiles };
  }
  return { fileCount: 0, rules: [], unmatchedFiles: [] };
}

function applyScanResult(detected: DatePatternRule[], unmatchedFiles: MatchedFileEntry[], fileCount: number) {
  hasScanned.value = true;
  settings.value.dateRecovery.detectedRules = mergeDetectedRules(
    detected,
    manualDetectTemplateRules(settings.value.dateRecovery),
  );
  settings.value.dateRecovery.unmatchedFiles = unmatchedFiles;

  const matched = detected.filter((rule) => isDetectedRule(rule));

  if (fileCount === 0) {
    appendLog("info", "扫描完成：未找到可扫描的照片或视频文件");
    message.info("未找到可扫描的照片或视频文件");
    return;
  }

  if (matched.length === 0 && unmatchedFiles.length === 0) {
    appendLog("info", "扫描完成：未识别到已知日期格式");
    message.info("未识别到已知日期格式，可尝试勾选内置规则或添加自定义规则");
    return;
  }

  if (matched.length === 0) {
    appendLog("info", `扫描完成：未识别到已知日期格式，未识别 ${unmatchedFiles.length} 个文件`);
    message.info(`未识别到已知日期格式，${unmatchedFiles.length} 个文件未识别`);
    return;
  }

  appendLog("info", `扫描完成：识别到 ${matched.length} 种日期格式`);
  for (const rule of matched) {
    appendLog("info", `${rule.label}（匹配 ${rule.matchCount} 个，样例：${rule.sampleFile}）`);
  }
  if (unmatchedFiles.length > 0) {
    appendLog("info", `未识别 ${unmatchedFiles.length} 个文件`);
  }
  message.success(`识别到 ${matched.length} 种日期格式`);
}

async function runFilenameScan(sourcePath: string) {
  scanning.value = true;
  settings.value.dateRecovery.detectedRules = [];
  settings.value.dateRecovery.unmatchedFiles = [];
  hasScanned.value = false;
  appendLog("info", "开始扫描文件中的日期格式...");

  try {
    const enabledCustomRules = settings.value.dateRecovery.customRules.filter(
      (rule) => rule.enabled && rule.label.trim() && rule.format.trim(),
    );
    const raw = await ExifService.DetectFilenamePatterns(
      sourcePath,
      settings.value.scope,
      JSON.stringify(enabledCustomRules),
    );
    const { fileCount, rules: detected, unmatchedFiles } = parseDetectResponse(raw);
    applyScanResult(detected, unmatchedFiles, fileCount);
  } catch (err) {
    appendLog("error", `扫描失败：${String(err)}`);
    message.error(String(err));
  } finally {
    scanning.value = false;
  }
}
</script>

<template>
  <div class="main-view">
    <fieldset class="group-box">
      <legend class="group-box-title">照片 / 视频</legend>

      <n-radio-group
        :value="settings.scope"
        class="mb-3"
        @update:value="onScopeChange"
      >
        <n-space>
          <n-radio value="all">源文件夹中的所有文件</n-radio>
          <n-radio value="selected">选定的文件</n-radio>
        </n-space>
      </n-radio-group>

      <div class="form-row">
        <span class="form-label">
          <span class="required-mark">*</span>{{ sourceLabelText }}：
        </span>
        <n-input
          v-model:value="settings.sourceFolder"
          class="folder-input"
          :placeholder="sourcePlaceholder"
          clearable
          size="small"
        />
        <n-button size="small" title="浏览" class="folder-btn" quaternary @click="pickSource">
          <FileIcon v-if="isSelectedScope" :size="22" />
          <FolderIcon v-else :size="22" variant="source" />
        </n-button>
      </div>

      <div class="form-row">
        <span class="form-label">目标文件夹：</span>
        <n-input
          v-model:value="settings.destinationFolder"
          class="folder-input"
          placeholder="留空则原地修改"
          readonly
          size="small"
        />
        <n-button size="small" title="浏览" class="folder-btn" quaternary @click="pickDestination">
          <FolderIcon :size="22" variant="destination" />
        </n-button>
      </div>
    </fieldset>

    <div class="classic-tabs">
      <div class="classic-tab-strip" role="tablist" aria-label="设置分类" @keydown="onTabKeydown">
        <template v-for="(tab, index) in tabs" :key="tab.key">
          <button
            type="button"
            role="tab"
            class="classic-tab"
            :class="{ 'classic-tab--active': activeTab === tab.key }"
            :aria-selected="activeTab === tab.key"
            :tabindex="activeTab === tab.key ? 0 : -1"
            @click="activeTab = tab.key"
          >
            <span class="classic-tab__label">{{ tab.label }}</span>
          </button>
          <span
            v-if="index < tabs.length - 1"
            class="classic-tab-sep"
            aria-hidden="true"
          >/</span>
        </template>
      </div>

      <div class="tab-panel" role="tabpanel">
        <RecoveryTargetsTab
          v-if="activeTab === 'targets'"
          v-model="settings.dateRecovery"
        />
        <MatchStrategyTab
          v-else-if="activeTab === 'strategy'"
          v-model="settings.dateRecovery"
        />
        <BuiltinRulesTab
          v-else-if="activeTab === 'builtin'"
          v-model="settings.dateRecovery"
        />
        <CustomRulesTab
          v-else-if="activeTab === 'custom'"
          v-model="settings.dateRecovery"
        />
        <AutoDetectTab
          v-else-if="activeTab === 'detect'"
          v-model="settings.dateRecovery"
          :scanning="scanning"
          @scan="scanFilenamePatterns"
        />
        <LogTab v-else-if="activeTab === 'log'" v-model="logEntries" />
      </div>

      <div class="action-bar">
        <button
          class="action-button action-button--compact"
          :class="{ 'action-button--processing': processing }"
          type="button"
          :disabled="processDisabled"
          @click="processPhotos"
        >
          <span
            v-if="processing"
            class="action-button__icon action-button__icon--loading"
            aria-hidden="true"
          />
          <span v-else class="action-button__icon action-button__icon--success">✓</span>
          <span>处理文件</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.main-view {
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  box-sizing: border-box;
}
</style>
