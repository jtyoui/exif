<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type {
  DatePatternRule,
  DateRecoverySettings,
  MatchedFileEntry,
} from "../../types/dateRecovery";
import { isDetectedRule, manualDetectTemplateRules, mergeDetectedRules } from "../../utils/mergeDetectedRules";
import { formatMatchedTime } from "../../utils/parseDateMatch";

const settings = defineModel<DateRecoverySettings>({ required: true });

const props = defineProps<{
  scanning?: boolean;
  scanFileCount?: number;
}>();

const emit = defineEmits<{
  scan: [];
}>();

interface DisplayRow extends DatePatternRule {
  detected: boolean;
}

type ActiveExpand = { kind: "rule"; id: string } | { kind: "unmatched" };

const activeExpand = ref<ActiveExpand | null>(null);

watch(
  () => settings.value.detectedRules,
  () => {
    activeExpand.value = null;
  },
);

watch(
  () => settings.value.unmatchedFiles,
  () => {
    if (activeExpand.value?.kind === "unmatched") {
      activeExpand.value = null;
    }
  },
);

const hasScanned = computed(
  () => settings.value.detectedRules.length > 0 || settings.value.unmatchedFiles.length > 0,
);

const templateRules = computed(() => manualDetectTemplateRules(settings.value));

const displayRows = computed<DisplayRow[]>(() => {
  const { detectedRules } = settings.value;
  const templates = templateRules.value;

  const rules =
    detectedRules.length === 0
      ? templates.map((template) => ({
          id: template.source === "custom" ? template.id : `detected-${template.id}`,
          label: template.label,
          format: template.format,
          example: template.example,
          enabled: false,
          source: template.source === "custom" ? ("custom" as const) : ("detected" as const),
          matchCount: 0,
        }))
      : detectedRules.length < templates.length
        ? mergeDetectedRules(detectedRules, templates)
        : detectedRules;

  return rules.map((rule) => ({
    ...rule,
    detected: isDetectedRule(rule),
  }));
});

const unmatchedFiles = computed(() => settings.value.unmatchedFiles ?? []);

const recognizedFileCount = computed(() => {
  const total = props.scanFileCount;
  if (total != null && total >= 0) {
    return Math.max(0, total - unmatchedFiles.value.length);
  }

  const paths = new Set<string>();
  for (const rule of settings.value.detectedRules) {
    if (!isDetectedRule(rule)) continue;
    for (const file of matchedFilesFor(rule)) {
      paths.add(file.path);
    }
  }
  return paths.size;
});

const totalFileCount = computed(() => {
  const total = props.scanFileCount;
  if (total != null && total >= 0) {
    return total;
  }
  return recognizedFileCount.value + unmatchedFiles.value.length;
});

const detectedCount = computed(() => displayRows.value.filter((rule) => rule.detected).length);

const enabledCount = computed(
  () => displayRows.value.filter((rule) => rule.detected && rule.enabled).length,
);

const allRulesSelected = computed(
  () => detectedCount.value > 0 && enabledCount.value === detectedCount.value,
);

const someRulesSelected = computed(
  () => enabledCount.value > 0 && enabledCount.value < detectedCount.value,
);

const hasDetailPanel = computed(() => activeExpand.value !== null);

const activeRule = computed(() => {
  const expand = activeExpand.value;
  if (!expand || expand.kind !== "rule") return null;
  return displayRows.value.find((rule) => rule.id === expand.id) ?? null;
});

const activeRuleFiles = computed(() => {
  if (!activeRule.value) return [];
  return matchedFilesFor(activeRule.value);
});

const enabledFileCount = computed(() => {
  if (activeExpand.value?.kind === "rule" && activeRule.value) {
    return activeRuleFiles.value.filter(isFileEnabled).length;
  }
  return 0;
});

const allFilesSelected = computed(() => {
  if (activeExpand.value?.kind !== "rule" || activeRuleFiles.value.length === 0) return false;
  return enabledFileCount.value === activeRuleFiles.value.length;
});

const someFilesSelected = computed(() => {
  if (activeExpand.value?.kind !== "rule" || activeRuleFiles.value.length === 0) return false;
  return enabledFileCount.value > 0 && enabledFileCount.value < activeRuleFiles.value.length;
});

function isFileEnabled(file: MatchedFileEntry): boolean {
  return file.enabled !== false;
}

function toggleRule(id: string, enabled: boolean) {
  const rule = settings.value.detectedRules.find((item) => item.id === id);
  if (rule && isDetectedRule(rule)) {
    rule.enabled = enabled;
  }
}

function selectAllRules(enabled: boolean) {
  for (const rule of settings.value.detectedRules) {
    if (isDetectedRule(rule)) {
      rule.enabled = enabled;
    }
  }
}

function selectAllFiles(enabled: boolean) {
  if (activeExpand.value?.kind !== "rule") return;
  const rule = findStoredRule(activeExpand.value.id);
  if (!rule?.matchedFiles) return;
  for (const file of rule.matchedFiles) {
    file.enabled = enabled;
  }
}

function onRowClick(rule: DisplayRow) {
  if (!hasScanned.value || !rule.detected) return;
  toggleRule(rule.id, !rule.enabled);
}

function isExpanded(id: string): boolean {
  return activeExpand.value?.kind === "rule" && activeExpand.value.id === id;
}

function isUnmatchedExpanded(): boolean {
  return activeExpand.value?.kind === "unmatched";
}

function toggleExpand(id: string) {
  if (isExpanded(id)) {
    activeExpand.value = null;
    return;
  }
  activeExpand.value = { kind: "rule", id };
}

function toggleUnmatchedExpand() {
  if (isUnmatchedExpanded()) {
    activeExpand.value = null;
    return;
  }
  activeExpand.value = { kind: "unmatched" };
}

function collapseDetail() {
  activeExpand.value = null;
}

function matchedFilesFor(rule: DatePatternRule): MatchedFileEntry[] {
  if (rule.matchedFiles && rule.matchedFiles.length > 0) {
    return rule.matchedFiles;
  }
  if (rule.sampleFile && rule.sampleMatch) {
    return [{ path: rule.sampleFile, match: rule.sampleMatch, enabled: true }];
  }
  return [];
}

function findStoredRule(ruleId: string): DatePatternRule | undefined {
  return settings.value.detectedRules.find((item) => item.id === ruleId);
}

function toggleFile(ruleId: string, filePath: string, enabled: boolean) {
  const rule = findStoredRule(ruleId);
  const file = rule?.matchedFiles?.find((item) => item.path === filePath);
  if (!file) return;
  file.enabled = enabled;
}

function displayPath(path: string): string {
  return path.replace(/\\/g, "/");
}

function displayParsedTime(rule: DatePatternRule, file: MatchedFileEntry): string {
  return formatMatchedTime(rule.format, file.match, file.parsedTime);
}
</script>

<template>
  <div class="recovery-panel detect-panel">
    <div class="recovery-panel__toolbar">
      <p class="recovery-panel__hint">
        <template v-if="scanning">
          正在扫描，请稍候…
        </template>
        <template v-else-if="hasScanned">
          总文件 {{ totalFileCount }}，识别成功 {{ recognizedFileCount }}，未识别
          {{ unmatchedFiles.length }}
        </template>
        <template v-else>
          扫描源文件后，根据文件名推测可用规则；未识别到的格式以灰色显示。
        </template>
      </p>
      <div class="detect-panel__actions">
        <n-button
          size="small"
          :loading="scanning"
          :disabled="scanning"
          @click="emit('scan')"
        >
          扫描文件
        </n-button>
      </div>
    </div>

    <div
      class="detect-rule-table rule-list--fill"
      :class="{ 'detect-rule-table--has-detail': hasDetailPanel }"
    >
      <div class="detect-rule-scroll">
        <div class="detect-rule-header">
          <span class="detect-rule-header__check">
            <n-checkbox
              :checked="allRulesSelected"
              :indeterminate="someRulesSelected"
              :disabled="!hasScanned || detectedCount === 0"
              @update:checked="selectAllRules"
            />
          </span>
          <span class="detect-rule-header__name">名称</span>
          <span class="detect-rule-header__count">匹配</span>
        </div>

        <div
          v-for="rule in displayRows"
          :key="rule.id"
          class="rule-item rule-item--detect-row"
          :class="{
            'rule-item--detect-row-active': rule.detected,
            'rule-item--detect-row-muted': !rule.detected,
            'rule-item--detect-row-expanded': isExpanded(rule.id),
          }"
          @click="onRowClick(rule)"
        >
          <n-checkbox
            :checked="rule.enabled"
            :disabled="!hasScanned || !rule.detected"
            class="rule-item__check"
            @click.stop
            @update:checked="toggleRule(rule.id, $event)"
          />
          <div class="detect-row__name">
            <div class="detect-row__head">
              <button
                v-if="rule.detected && matchedFilesFor(rule).length > 0"
                type="button"
                class="detect-row__toggle"
                :aria-expanded="isExpanded(rule.id)"
                :aria-label="isExpanded(rule.id) ? '收起文件列表' : '展开文件列表'"
                @click.stop="toggleExpand(rule.id)"
              >
                <span class="detect-row__chevron">{{ isExpanded(rule.id) ? "▼" : "▶" }}</span>
              </button>
              <div class="detect-row__title">{{ rule.label }}</div>
              <button
                v-if="rule.detected && matchedFilesFor(rule).length > 0"
                type="button"
                class="detect-row__summary"
                @click.stop="toggleExpand(rule.id)"
              >
                {{ isExpanded(rule.id) ? "收起" : "展开" }} · {{ matchedFilesFor(rule).length }} 个文件
              </button>
            </div>
          </div>
          <span class="rule-item__col rule-item__col--count">
            <template v-if="rule.detected">{{ rule.matchCount }}</template>
            <template v-else>—</template>
          </span>
        </div>

        <div
          v-if="hasScanned && unmatchedFiles.length > 0"
          class="rule-item rule-item--detect-row rule-item--detect-row-unmatched"
          :class="{ 'rule-item--detect-row-expanded': isUnmatchedExpanded() }"
        >
          <span class="rule-item__check rule-item__check--placeholder" />
          <div class="detect-row__name">
            <div class="detect-row__head">
              <button
                type="button"
                class="detect-row__toggle"
                :aria-expanded="isUnmatchedExpanded()"
                :aria-label="isUnmatchedExpanded() ? '收起文件列表' : '展开文件列表'"
                @click.stop="toggleUnmatchedExpand"
              >
                <span class="detect-row__chevron">{{ isUnmatchedExpanded() ? "▼" : "▶" }}</span>
              </button>
              <div class="detect-row__title">未识别</div>
              <button
                type="button"
                class="detect-row__summary"
                @click.stop="toggleUnmatchedExpand"
              >
                {{ isUnmatchedExpanded() ? "收起" : "展开" }} · {{ unmatchedFiles.length }} 个文件
              </button>
            </div>
          </div>
          <span class="rule-item__col rule-item__col--count">{{ unmatchedFiles.length }}</span>
        </div>
      </div>

      <div
        v-if="activeExpand?.kind === 'rule' && activeRule && activeRuleFiles.length > 0"
        class="detect-detail-panel detect-detail-panel--matched"
      >
        <div class="detect-detail-panel__toolbar">
          <button
            type="button"
            class="detect-detail-panel__collapse"
            aria-label="收起文件列表"
            @click="collapseDetail"
          >
            <span class="detect-row__chevron">▼</span>
            <span>收起</span>
          </button>
          <span class="detect-detail-panel__title">{{ activeRule.label }}</span>
          <span class="detect-detail-panel__meta">
            已选 {{ enabledFileCount }} / {{ activeRuleFiles.length }}
          </span>
        </div>
        <ul class="detect-detail-panel__list">
          <li class="detect-detail-panel__row detect-detail-panel__row--head">
            <span class="detect-detail-panel__check">
              <n-checkbox
                :checked="allFilesSelected"
                :indeterminate="someFilesSelected"
                @update:checked="selectAllFiles"
              />
            </span>
            <span class="detect-detail-panel__path">文件路径</span>
            <span class="detect-detail-panel__time">识别时间（CST）</span>
          </li>
          <li
            v-for="file in activeRuleFiles"
            :key="file.path"
            class="detect-detail-panel__row"
          >
            <span class="detect-detail-panel__check">
              <n-checkbox
                :checked="isFileEnabled(file)"
                @update:checked="toggleFile(activeRule.id, file.path, $event)"
              />
            </span>
            <span class="detect-detail-panel__path" :title="displayPath(file.path)">
              {{ displayPath(file.path) }}
            </span>
            <span class="detect-detail-panel__time">
              {{ displayParsedTime(activeRule, file) }}
            </span>
          </li>
        </ul>
      </div>

      <div
        v-else-if="activeExpand?.kind === 'unmatched' && unmatchedFiles.length > 0"
        class="detect-detail-panel detect-detail-panel--unmatched"
      >
        <div class="detect-detail-panel__toolbar">
          <button
            type="button"
            class="detect-detail-panel__collapse"
            aria-label="收起文件列表"
            @click="collapseDetail"
          >
            <span class="detect-row__chevron">▼</span>
            <span>收起</span>
          </button>
          <span class="detect-detail-panel__title">未识别</span>
          <span class="detect-detail-panel__meta">{{ unmatchedFiles.length }} 个文件</span>
        </div>
        <ul class="detect-detail-panel__list">
          <li class="detect-detail-panel__row detect-detail-panel__row--head">
            <span class="detect-detail-panel__check detect-detail-panel__check--placeholder" />
            <span class="detect-detail-panel__path">文件路径</span>
            <span class="detect-detail-panel__time detect-detail-panel__time--placeholder">—</span>
          </li>
          <li
            v-for="file in unmatchedFiles"
            :key="file.path"
            class="detect-detail-panel__row"
          >
            <span class="detect-detail-panel__check detect-detail-panel__check--placeholder" />
            <span class="detect-detail-panel__path" :title="displayPath(file.path)">
              {{ displayPath(file.path) }}
            </span>
            <span class="detect-detail-panel__time detect-detail-panel__time--placeholder">—</span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>
