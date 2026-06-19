<script setup lang="ts">
import type { DateRecoverySettings } from "../../types/dateRecovery";

const settings = defineModel<DateRecoverySettings>({ required: true });
</script>

<template>
  <div class="recovery-panel">
    <p class="recovery-panel__hint">
      决定如何从文件名中提取日期，以及无法匹配时的处理方式。
    </p>

    <div class="recovery-panel__block">
      <div class="recovery-panel__label">规则使用方式</div>
      <n-radio-group v-model:value="settings.matchMode">
        <n-space vertical :size="8">
          <n-radio value="priority">
            按优先级依次尝试（自定义 → 内置）
          </n-radio>
          <n-radio value="selected_only">
            仅使用手动识别中勾选的规则（须先扫描文件）
          </n-radio>
        </n-space>
      </n-radio-group>
    </div>

    <div class="recovery-panel__block">
      <div class="recovery-panel__label">未匹配时</div>
      <n-radio-group v-model:value="settings.unmatchedStrategy">
        <n-space :size="16">
          <n-radio value="skip">跳过该文件</n-radio>
          <n-radio value="use_file_mtime">使用文件修改时间</n-radio>
        </n-space>
      </n-radio-group>
    </div>

    <div class="recovery-panel__block">
      <div class="recovery-panel__label">文件后缀</div>
      <n-checkbox v-model:checked="settings.correctExtension">
        自动纠正后缀名（按文件头魔数识别真实格式）
      </n-checkbox>
    </div>
  </div>
</template>
