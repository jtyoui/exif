import type { DatePatternRule } from "../types/dateRecovery";

let ruleId = 0;

function createBuiltinRule(
  label: string,
  format: string,
  example: string,
  enabled = true,
): DatePatternRule {
  ruleId += 1;
  return {
    id: `builtin-${ruleId}`,
    label,
    format,
    example,
    enabled,
    source: "builtin",
  };
}

export const BUILTIN_DATE_RULES: DatePatternRule[] = [
  // 通用日期时间
  createBuiltinRule("紧凑·日期+时间", "%Y%m%d_%H%M%S", "20240618_143052"),
  createBuiltinRule("ISO·日期+时间", "%Y-%m-%d %H:%M:%S", "2024-06-18 14:30:52"),
  createBuiltinRule("ISO·日期+点号时间", "%Y-%m-%d %H.%M.%S", "2024-06-18 14.30.52"),
  createBuiltinRule("ISO·日期+横线时间", "%Y-%m-%d %H-%M-%S", "2024-06-18 14-30-52"),
  createBuiltinRule("短年·日期+时间", "%y%m%d_%H%M%S", "240618_143052"),
  {
    id: "builtin-10",
    label: "紧凑·日期+空格时间",
    format: "%Y%m%d %H%M%S",
    example: "20240618 143052",
    enabled: true,
    source: "builtin",
  },
  {
    id: "builtin-11",
    label: "ISO·日期+紧凑时间",
    format: "%Y-%m-%d %H%M%S",
    example: "2024-06-18 143052",
    enabled: true,
    source: "builtin",
  },
  // 仅日期
  createBuiltinRule("紧凑·仅日期", "%Y%m%d", "20240618"),
  createBuiltinRule("ISO·仅日期", "%Y-%m-%d", "2024-06-18"),
  // 时间戳
  createBuiltinRule("时间戳·10 位秒", "unix_s", "1718701200"),
  createBuiltinRule("时间戳·13 位毫秒", "unix_ms", "1718701200000"),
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
