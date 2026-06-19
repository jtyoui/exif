export type LogKind = "info" | "success" | "fail" | "error" | "skip";

export interface LogEntry {
  kind: LogKind;
  message: string;
  timestamp: string;
}
