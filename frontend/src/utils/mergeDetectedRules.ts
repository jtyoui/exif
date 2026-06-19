import type { DatePatternRule, DateRecoverySettings } from "../types/dateRecovery";

function isRuleComplete(rule: DatePatternRule): boolean {
  return Boolean(rule.label.trim() && rule.format.trim());
}

export function manualDetectTemplateRules(settings: DateRecoverySettings): DatePatternRule[] {
  const enabledCustom = settings.customRules.filter((rule) => rule.enabled && isRuleComplete(rule));
  return [...enabledCustom, ...settings.builtinRules];
}

export function mergeDetectedRules(
  detected: DatePatternRule[] | null | undefined,
  templateRules: DatePatternRule[],
): DatePatternRule[] {
  const safeDetected = Array.isArray(detected) ? detected : [];
  const byFormat = new Map(safeDetected.map((rule) => [rule.format, rule]));
  const byId = new Map(safeDetected.map((rule) => [rule.id, rule]));

  return templateRules.map((template) => {
    const match = byId.get(template.id) ?? byFormat.get(template.format);
    if (match) {
      return {
        ...match,
        label: template.label,
        enabled: match.enabled,
      };
    }

    return {
      id: template.source === "custom" ? template.id : `detected-${template.id}`,
      label: template.label,
      format: template.format,
      example: template.example,
      enabled: false,
      source: template.source === "custom" ? "custom" : "detected",
      matchCount: 0,
    };
  });
}

export function isDetectedRule(rule: DatePatternRule): boolean {
  return (rule.matchCount ?? 0) > 0;
}
