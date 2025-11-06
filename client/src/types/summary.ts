export type SummaryProgressState =
  | "queued"
  | "transcribing"
  | "summarising"
  | "completed"
  | "error";

  export interface SummaryData {
  summary_text?: string | null;
  key_points?: string[];
  timestamps?: { time: string; point: string }[];
  progress?: number;
  status?: SummaryProgressState;
  error?: string | null;
}