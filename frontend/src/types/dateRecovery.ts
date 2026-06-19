export type DateRestoreTarget =
  | "exif_datetime_original"
  | "exif_datetime_digitized"
  | "file_creation"
  | "file_modification";

export type UnmatchedStrategy = "skip" | "use_file_mtime";

export type RuleMatchMode = "priority" | "selected_only";

export interface MatchedFileEntry {
  path: string;
  match: string;
  parsedTime?: string;
  enabled?: boolean;
}

export interface DatePatternRule {
  id: string;
  label: string;
  format: string;
  example: string;
  enabled: boolean;
  source: "builtin" | "detected" | "custom";
  matchCount?: number;
  sampleFile?: string;
  sampleMatch?: string;
  matchedFiles?: MatchedFileEntry[];
}

export interface DateRecoverySettings {
  targets: DateRestoreTarget[];
  matchMode: RuleMatchMode;
  unmatchedStrategy: UnmatchedStrategy;
  correctExtension: boolean;
  builtinRules: DatePatternRule[];
  detectedRules: DatePatternRule[];
  customRules: DatePatternRule[];
  unmatchedFiles: MatchedFileEntry[];
}
