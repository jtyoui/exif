import type { DateRecoverySettings } from "./dateRecovery";

export type PhotoScope = "all" | "selected";

export interface ProcessSettings {
  scope: PhotoScope;
  sourceFolder: string;
  destinationFolder: string;
  dateRecovery: DateRecoverySettings;
}
