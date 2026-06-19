<script setup lang="ts">
import { computed } from "vue";
import { System, Window } from "@wailsio/runtime";
import { zhCN, dateZhCN, type GlobalThemeOverrides } from "naive-ui";
import MainView from "./views/MainView.vue";

const isMac = System.IsMac();

async function onTitlebarDoubleClick() {
  if (isMac) {
    await Window.Zoom();
  }
}

const themeOverrides = computed<GlobalThemeOverrides>(() => ({
  common: {
    borderRadius: "0px",
    fontSize: "13px",
    fontFamily: '"Segoe UI", "Microsoft YaHei", "PingFang SC", sans-serif',
    primaryColor: "#0078d4",
    primaryColorHover: "#106ebe",
    primaryColorPressed: "#005a9e",
    bodyColor: "#f0f0f0",
    cardColor: "#f0f0f0",
    inputColor: "#fff",
    borderColor: "#c0c0c0",
  },
  Button: {
    borderRadius: "0px",
    heightMedium: "24px",
  },
  Tabs: {
    tabBorderRadius: "0px",
    tabGapMediumLine: "0px",
  },
  Input: {
    borderRadius: "0px",
  },
  Radio: {
    dotColorActive: "#0078d4",
  },
}));
</script>

<template>
  <n-config-provider
    :locale="zhCN"
    :date-locale="dateZhCN"
    :theme-overrides="themeOverrides"
  >
    <n-message-provider>
      <n-dialog-provider>
        <div class="app-shell">
          <header v-if="isMac" class="mac-titlebar-wrap">
            <div
              class="mac-titlebar mac-titlebar--inset"
              @dblclick="onTitlebarDoubleClick"
            >
              <h1 class="app-title app-title--titlebar">
                <span class="app-title__brand">EXIF</span>
                <span class="app-title__text">日期修复器</span>
              </h1>
            </div>
            <div class="mac-titlebar-divider" aria-hidden="true" />
          </header>

          <main class="app-content">
            <div class="content-frame">
              <h1 v-if="!isMac" class="app-title">
                <span class="app-title__brand">EXIF</span>
                <span class="app-title__text">日期修复器</span>
              </h1>
              <MainView />
            </div>
          </main>
        </div>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>
