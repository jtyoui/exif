<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useMessage } from "naive-ui";
import { createCustomRule } from "../../constants/datePatterns";
import type { DatePatternRule, DateRecoverySettings } from "../../types/dateRecovery";

const settings = defineModel<DateRecoverySettings>({ required: true });
const message = useMessage();

const FIELDS_INLINE_MIN_WIDTH = 320;
const wideFieldIds = ref<Record<string, boolean>>({});
const fieldObservers = new Map<string, ResizeObserver>();

const enabledCount = computed(
  () => settings.value.customRules.filter((rule) => rule.enabled).length,
);

const canAddRule = computed(() =>
  settings.value.customRules.every((rule) => isRuleComplete(rule)),
);

function setWideField(id: string, wide: boolean) {
  if (wideFieldIds.value[id] === wide) return;
  wideFieldIds.value = { ...wideFieldIds.value, [id]: wide };
}

function setFieldsRef(el: unknown, id: string) {
  const prev = fieldObservers.get(id);
  if (prev) {
    prev.disconnect();
    fieldObservers.delete(id);
  }

  if (!(el instanceof HTMLElement)) {
    const next = { ...wideFieldIds.value };
    delete next[id];
    wideFieldIds.value = next;
    return;
  }

  const observer = new ResizeObserver(([entry]) => {
    setWideField(id, entry.contentRect.width >= FIELDS_INLINE_MIN_WIDTH);
  });
  observer.observe(el);
  fieldObservers.set(id, observer);
  setWideField(id, el.clientWidth >= FIELDS_INLINE_MIN_WIDTH);
}

onBeforeUnmount(() => {
  for (const observer of fieldObservers.values()) {
    observer.disconnect();
  }
  fieldObservers.clear();
});

function isRuleComplete(rule: DatePatternRule) {
  return Boolean(rule.label.trim() && rule.format.trim());
}

function toggleRule(id: string, enabled: boolean) {
  const rule = settings.value.customRules.find((item) => item.id === id);
  if (!rule) return;
  if (enabled && !isRuleComplete(rule)) {
    message.warning("请填写规则名称和格式");
    return;
  }
  rule.enabled = enabled;
}

function updateRule(id: string, field: "label" | "format" | "example", value: string) {
  const rule = settings.value.customRules.find((item) => item.id === id);
  if (!rule) return;
  rule[field] = value;
  if ((field === "label" || field === "format") && !isRuleComplete(rule)) {
    rule.enabled = false;
  }
}

function addRule() {
  if (!canAddRule.value) {
    message.warning("请先填完当前规则的名称和格式");
    return;
  }
  settings.value.customRules.push({ ...createCustomRule(), enabled: false });
}

function removeRule(id: string) {
  settings.value.customRules = settings.value.customRules.filter((item) => item.id !== id);
}
</script>

<template>
  <div class="recovery-panel">
    <div class="recovery-panel__toolbar">
      <p class="recovery-panel__hint">
        名称和格式为必填，自动保存。已启用 {{ enabledCount }} / {{ settings.customRules.length }} 条
      </p>
      <n-button size="small" :disabled="!canAddRule" @click="addRule">添加规则</n-button>
    </div>

    <div v-if="settings.customRules.length === 0" class="empty-state empty-state--fill">
      暂无自定义规则，点击「添加规则」创建。
    </div>

    <div v-else class="custom-rule-list custom-rule-list--fill">
      <div
        v-for="rule in settings.customRules"
        :key="rule.id"
        class="custom-rule-row"
      >
        <n-checkbox
          :checked="rule.enabled"
          class="custom-rule-row__check"
          @update:checked="toggleRule(rule.id, $event)"
        />
        <div
          class="custom-rule-row__fields"
          :class="{ 'custom-rule-row__fields--wide': wideFieldIds[rule.id] }"
          :ref="(el) => setFieldsRef(el, rule.id)"
        >
          <div class="custom-field">
            <span class="custom-field__label custom-field__label--required">
              <span class="required-mark">*</span>名称
            </span>
            <n-input
              :value="rule.label"
              size="small"
              placeholder="例如：网盘下载文件名"
              :status="rule.label.trim() ? undefined : 'error'"
              @update:value="updateRule(rule.id, 'label', $event)"
            />
          </div>
          <div class="custom-field">
            <span class="custom-field__label custom-field__label--required">
              <span class="required-mark">*</span>格式
            </span>
            <n-input
              :value="rule.format"
              size="small"
              placeholder="例如：%Y%m%d_%H%M%S"
              :status="rule.format.trim() ? undefined : 'error'"
              @update:value="updateRule(rule.id, 'format', $event)"
            />
          </div>
          <div class="custom-field">
            <span class="custom-field__label">示例</span>
            <n-input
              :value="rule.example"
              size="small"
              placeholder="用于测试的示例文件名（不含扩展名）"
              @update:value="updateRule(rule.id, 'example', $event)"
            />
          </div>
        </div>
        <n-button
          size="tiny"
          quaternary
          type="error"
          class="custom-rule-row__delete"
          @click="removeRule(rule.id)"
        >
          删除
        </n-button>
      </div>
    </div>
  </div>
</template>
