import { BUILTIN_DATE_RULES, cloneDateRecoveryRules } from "../constants/datePatterns";
import type { ProcessSettings, PhotoScope } from "../types/exif";
import type {
  DatePatternRule,
  DateRestoreTarget,
  RuleMatchMode,
  UnmatchedStrategy,
} from "../types/dateRecovery";

const STORAGE_KEY = "exif-app-settings";
const LEGACY_CUSTOM_RULES_KEY = "exif-custom-date-rules";

interface StoredCustomRule {
  id: string;
  label: string;
  format: string;
  example: string;
  enabled: boolean;
}

interface StoredAppSettings {
  scope: PhotoScope;
  sourceFolder: string;
  destinationFolder: string;
  activeTab: string;
  dateRecovery: {
    targets: DateRestoreTarget[];
    matchMode: RuleMatchMode;
    unmatchedStrategy: UnmatchedStrategy;
    correctExtension: boolean;
    builtinRulesEnabled: Record<string, boolean>;
    customRules: StoredCustomRule[];
  };
}

const VALID_TARGETS = new Set<DateRestoreTarget>([
  "exif_datetime_original",
  "exif_datetime_digitized",
  "file_creation",
  "file_modification",
]);

const VALID_MATCH_MODES = new Set<RuleMatchMode>(["priority", "selected_only"]);
const VALID_UNMATCHED = new Set<UnmatchedStrategy>(["skip", "use_file_mtime"]);
const VALID_SCOPES = new Set<PhotoScope>(["all", "selected"]);
const VALID_TABS = new Set([
  "targets",
  "strategy",
  "builtin",
  "detect",
  "custom",
  "log",
]);

function isStoredCustomRule(value: unknown): value is StoredCustomRule {
  if (!value || typeof value !== "object") return false;
  const rule = value as StoredCustomRule;
  return (
    typeof rule.id === "string" &&
    typeof rule.label === "string" &&
    typeof rule.format === "string" &&
    typeof rule.example === "string" &&
    typeof rule.enabled === "boolean"
  );
}

function toCustomRule(rule: StoredCustomRule): DatePatternRule {
  return {
    id: rule.id,
    label: rule.label,
    format: rule.format,
    example: rule.example,
    enabled: rule.enabled,
    source: "custom",
  };
}

function loadLegacyCustomRules(): DatePatternRule[] {
  try {
    const raw = localStorage.getItem(LEGACY_CUSTOM_RULES_KEY);
    if (!raw) return [];

    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];

    return parsed.filter(isStoredCustomRule).map(toCustomRule);
  } catch {
    return [];
  }
}

export function createDefaultSettings(): ProcessSettings {
  return {
    scope: "all",
    sourceFolder: "",
    destinationFolder: "",
    dateRecovery: {
      targets: ["exif_datetime_original", "exif_datetime_digitized"],
      matchMode: "selected_only",
      unmatchedStrategy: "skip",
      correctExtension: false,
      builtinRules: cloneDateRecoveryRules(BUILTIN_DATE_RULES),
      detectedRules: [],
      customRules: [],
      unmatchedFiles: [],
    },
  };
}

function mergeBuiltinRules(enabledMap: Record<string, boolean>): DatePatternRule[] {
  return cloneDateRecoveryRules(BUILTIN_DATE_RULES).map((rule) => ({
    ...rule,
    enabled: enabledMap[rule.id] ?? rule.enabled,
  }));
}

function parseStoredSettings(raw: unknown): StoredAppSettings | null {
  if (!raw || typeof raw !== "object") return null;

  const value = raw as Partial<StoredAppSettings>;
  if (
    typeof value.scope !== "string" ||
    typeof value.sourceFolder !== "string" ||
    typeof value.destinationFolder !== "string" ||
    typeof value.activeTab !== "string" ||
    !value.dateRecovery ||
    typeof value.dateRecovery !== "object"
  ) {
    return null;
  }

  const recovery = value.dateRecovery as Partial<StoredAppSettings["dateRecovery"]>;
  if (
    !Array.isArray(recovery.targets) ||
    typeof recovery.matchMode !== "string" ||
    typeof recovery.unmatchedStrategy !== "string" ||
    !recovery.builtinRulesEnabled ||
    typeof recovery.builtinRulesEnabled !== "object" ||
    !Array.isArray(recovery.customRules)
  ) {
    return null;
  }

  return {
    scope: value.scope as PhotoScope,
    sourceFolder: value.sourceFolder,
    destinationFolder: value.destinationFolder,
    activeTab: value.activeTab,
    dateRecovery: {
      targets: recovery.targets as DateRestoreTarget[],
      matchMode: recovery.matchMode as RuleMatchMode,
      unmatchedStrategy: recovery.unmatchedStrategy as UnmatchedStrategy,
      correctExtension: recovery.correctExtension === true,
      builtinRulesEnabled: recovery.builtinRulesEnabled as Record<string, boolean>,
      customRules: recovery.customRules as StoredCustomRule[],
    },
  };
}

function toStoredSettings(settings: ProcessSettings, activeTab: string): StoredAppSettings {
  const builtinRulesEnabled: Record<string, boolean> = {};
  for (const rule of settings.dateRecovery.builtinRules) {
    builtinRulesEnabled[rule.id] = rule.enabled;
  }

  return {
    scope: settings.scope,
    sourceFolder: settings.sourceFolder,
    destinationFolder: settings.destinationFolder,
    activeTab,
    dateRecovery: {
      targets: settings.dateRecovery.targets,
      matchMode: settings.dateRecovery.matchMode,
      unmatchedStrategy: settings.dateRecovery.unmatchedStrategy,
      correctExtension: settings.dateRecovery.correctExtension,
      builtinRulesEnabled,
      customRules: settings.dateRecovery.customRules.map((rule) => ({
        id: rule.id,
        label: rule.label,
        format: rule.format,
        example: rule.example,
        enabled: rule.enabled,
      })),
    },
  };
}

function applyStoredSettings(stored: StoredAppSettings): {
  settings: ProcessSettings;
  activeTab: string;
} {
  const defaults = createDefaultSettings();

  const scope = VALID_SCOPES.has(stored.scope) ? stored.scope : defaults.scope;
  const targets = stored.dateRecovery.targets.filter((target) => VALID_TARGETS.has(target));
  const matchMode = VALID_MATCH_MODES.has(stored.dateRecovery.matchMode)
    ? stored.dateRecovery.matchMode
    : defaults.dateRecovery.matchMode;
  const unmatchedStrategy = VALID_UNMATCHED.has(stored.dateRecovery.unmatchedStrategy)
    ? stored.dateRecovery.unmatchedStrategy
    : defaults.dateRecovery.unmatchedStrategy;
  const activeTab = VALID_TABS.has(stored.activeTab) ? stored.activeTab : "targets";

  const customRules = stored.dateRecovery.customRules
    .filter(isStoredCustomRule)
    .map(toCustomRule);

  return {
    settings: {
      scope,
      sourceFolder: stored.sourceFolder,
      destinationFolder: stored.destinationFolder,
      dateRecovery: {
        targets: targets.length > 0 ? targets : defaults.dateRecovery.targets,
        matchMode,
        unmatchedStrategy,
        correctExtension: stored.dateRecovery.correctExtension === true,
        builtinRules: mergeBuiltinRules(stored.dateRecovery.builtinRulesEnabled),
        detectedRules: [],
        customRules,
        unmatchedFiles: [],
      },
    },
    activeTab,
  };
}

export function loadAppSettings(): { settings: ProcessSettings; activeTab: string } {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = parseStoredSettings(JSON.parse(raw));
      if (parsed) {
        return applyStoredSettings(parsed);
      }
    }
  } catch {
    // fall through to defaults / legacy migration
  }

  const defaults = createDefaultSettings();
  const legacyCustomRules = loadLegacyCustomRules();
  if (legacyCustomRules.length > 0) {
    defaults.dateRecovery.customRules = legacyCustomRules;
  }

  return {
    settings: defaults,
    activeTab: "targets",
  };
}

export function saveAppSettings(settings: ProcessSettings, activeTab: string): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(toStoredSettings(settings, activeTab)));
  } catch {
    // ignore quota or private mode errors
  }
}
