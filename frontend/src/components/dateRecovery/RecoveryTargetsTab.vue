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
    <p class="recovery-panel__hint">
      勾选需要从文件名恢复并写回的日期字段。网盘下载后通常缺失的是 EXIF 拍摄时间。
    </p>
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
</template>
