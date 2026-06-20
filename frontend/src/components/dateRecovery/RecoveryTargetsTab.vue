<script setup lang="ts">
import type { DateRecoverySettings } from "../../types/dateRecovery";

const settings = defineModel<DateRecoverySettings>({ required: true });

const restoreTargetOptions = [
  {
    value: "exif_datetime_original",
    label: "拍摄日期时间",
    tag: "DateTimeOriginal",
  },
  {
    value: "exif_datetime_digitized",
    label: "数字化日期",
    tag: "DateTimeDigitized",
  },
  {
    value: "file_creation",
    label: "文件创建时间",
    tag: "FileCreateDate",
  },
  {
    value: "file_modification",
    label: "文件修改时间",
    tag: "FileModifyDate",
  },
] as const;
</script>

<template>
  <div class="recovery-panel">
    <div class="recovery-panel__block">
      <div class="recovery-panel__label">恢复目标</div>
      <n-checkbox-group v-model:value="settings.targets">
        <div class="target-list">
          <n-checkbox
            v-for="option in restoreTargetOptions"
            :key="option.value"
            :value="option.value"
          >
            <span class="target-option">
              <span class="target-option__label">{{ option.label }}</span>
              <span class="target-option__tag">{{ option.tag }}</span>
            </span>
          </n-checkbox>
        </div>
      </n-checkbox-group>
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
