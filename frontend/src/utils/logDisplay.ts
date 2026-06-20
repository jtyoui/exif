import type { LogKind } from "../types/log";

export const LOG_KINDS: LogKind[] = ["info", "success", "fail", "error", "skip"];

export const LOG_PREFIX: Record<LogKind, string> = {
  info: "[信息]",
  success: "[成功]",
  fail: "[失败]",
  error: "[错误]",
  skip: "[跳过]",
};

export const LOG_KIND_LABEL: Record<LogKind, string> = {
  info: "信息",
  success: "成功",
  fail: "失败",
  error: "错误",
  skip: "跳过",
};

export function formatLogTimestamp(): string {
  return new Date().toLocaleTimeString("zh-CN", { hour12: false });
}

export function isLogKind(value: string): value is LogKind {
  return value === "info" || value === "success" || value === "fail" || value === "error" || value === "skip";
}
