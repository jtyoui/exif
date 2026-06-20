import type { DatePatternRule } from "../types/dateRecovery";

export const BUILTIN_DATE_RULES: DatePatternRule[] = [
  {
    id: "builtin-1",
    label: "通用·年月日时分秒",
    format: "ymdhms",
    example: "20240618_143052",
    enabled: true,
    source: "builtin",
  },
  {
    id: "builtin-5",
    label: "短年·日期+时间",
    format: "%y%m%d_%H%M%S",
    example: "240618_143052",
    enabled: true,
    source: "builtin",
  },
  {
    id: "builtin-6",
    label: "紧凑·仅日期",
    format: "%Y%m%d",
    example: "20240618",
    enabled: true,
    source: "builtin",
  },
  {
    id: "builtin-7",
    label: "ISO·仅日期",
    format: "%Y-%m-%d",
    example: "2024-06-18",
    enabled: true,
    source: "builtin",
  },
  {
    id: "builtin-8",
    label: "时间戳·10 位秒",
    format: "unix_s",
    example: "1718701200",
    enabled: true,
    source: "builtin",
  },
  {
    id: "builtin-9",
    label: "时间戳·13 位毫秒",
    format: "unix_ms",
    example: "1718701200000",
    enabled: true,
    source: "builtin",
  },
];

export function createCustomRule(): DatePatternRule {
  return {
    id: `custom-${Date.now()}`,
    label: "",
    format: "",
    example: "",
    enabled: true,
    source: "custom",
  };
}

export function cloneDateRecoveryRules(rules: DatePatternRule[]): DatePatternRule[] {
  return rules.map((rule) => ({ ...rule }));
}
