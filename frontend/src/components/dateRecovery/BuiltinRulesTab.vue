<script setup lang="ts">
import { computed, ref } from "vue";
import { useMessage } from "naive-ui";
import type { DateRecoverySettings } from "../../types/dateRecovery";

const settings = defineModel<DateRecoverySettings>({ required: true });
const message = useMessage();

const menuShow = ref(false);
const menuX = ref(0);
const menuY = ref(0);
const copyText = ref("");

const menuOptions = [{ label: "复制", key: "copy" }];

const enabledCount = computed(
  () => settings.value.builtinRules.filter((rule) => rule.enabled).length,
);

const allSelected = computed(
  () =>
    settings.value.builtinRules.length > 0 &&
    enabledCount.value === settings.value.builtinRules.length,
);

const someSelected = computed(
  () => enabledCount.value > 0 && !allSelected.value,
);

function toggleRule(id: string, enabled: boolean) {
  const rule = settings.value.builtinRules.find((item) => item.id === id);
  if (rule) rule.enabled = enabled;
}

function selectAll(enabled: boolean) {
  for (const rule of settings.value.builtinRules) {
    rule.enabled = enabled;
  }
}

function openCopyMenu(event: MouseEvent, text: string) {
  event.preventDefault();
  event.stopPropagation();
  copyText.value = text;
  menuX.value = event.clientX;
  menuY.value = event.clientY;
  menuShow.value = true;
}

function closeCopyMenu() {
  menuShow.value = false;
}

async function onMenuSelect(key: string) {
  closeCopyMenu();
  if (key !== "copy") return;

  try {
    await navigator.clipboard.writeText(copyText.value);
    message.success("已复制");
  } catch {
    message.error("复制失败");
  }
}
</script>

<template>
  <div class="recovery-panel">
    <div class="recovery-panel__toolbar">
      <p class="recovery-panel__hint">
        常见文件名日期格式，已启用 {{ enabledCount }} / {{ settings.builtinRules.length }} 条
      </p>
    </div>

    <div class="builtin-rule-table rule-list--fill">
      <div class="builtin-rule-scroll" @scroll="closeCopyMenu">
        <div class="builtin-rule-header">
          <span class="builtin-rule-header__check">
            <n-checkbox
              :checked="allSelected"
              :indeterminate="someSelected"
              @update:checked="selectAll"
            />
          </span>
          <span class="builtin-rule-header__name">名称</span>
          <span class="builtin-rule-header__format">格式</span>
          <span class="builtin-rule-header__example">示例</span>
        </div>

        <label
          v-for="rule in settings.builtinRules"
          :key="rule.id"
          class="rule-item rule-item--builtin"
          @click="toggleRule(rule.id, !rule.enabled)"
        >
          <n-checkbox
            :checked="rule.enabled"
            class="rule-item__check"
            @click.prevent
          />
          <span
            class="rule-item__col rule-item__col--name rule-item__col--copyable"
            :title="rule.label"
            @contextmenu="openCopyMenu($event, rule.label)"
          >
            {{ rule.label }}
          </span>
          <span
            class="rule-item__col rule-item__col--format rule-item__col--copyable"
            :title="rule.format"
            @contextmenu="openCopyMenu($event, rule.format)"
          >
            {{ rule.format }}
          </span>
          <span
            class="rule-item__col rule-item__col--example rule-item__col--copyable"
            :title="rule.example"
            @contextmenu="openCopyMenu($event, rule.example)"
          >
            {{ rule.example }}
          </span>
        </label>
      </div>
    </div>

    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :show="menuShow"
      :x="menuX"
      :y="menuY"
      :options="menuOptions"
      @select="onMenuSelect"
      @clickoutside="closeCopyMenu"
    />
  </div>
</template>
