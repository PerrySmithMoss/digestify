"use client";

import React, { useEffect, useRef, useState } from "react";
import { Clock, Sparkles, AlertCircle } from "lucide-react";
import { Button } from "@/components/ui/button";

type SummaryProgressState =
  | "queued"
  | "transcribing"
  | "summarising"
  | "completed"
  | "error";

interface SummaryProgressProps {
  summaryId: string;
  onReset: () => void;
}

interface SummaryData {
  summary_text: string;
  key_points: string[];
  timestamps: { time: string; point: string }[];
}

export const SummaryProgress: React.FC<SummaryProgressProps> = ({
  summaryId,
  onReset,
}) => {
  const [state, setState] = useState<SummaryProgressState>("queued");
  const [summary, setSummary] = useState<SummaryData | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [progress, setProgress] = useState(0);
  const summaryRef = useRef(summary);

  useEffect(() => {
    summaryRef.current = summary;
  }, [summary]);

  useEffect(() => {
    const evtSource = new EventSource(
      `${process.env.NEXT_PUBLIC_API_URL}/api/v1/summaries/${summaryId}/progress`
    );

    evtSource.onmessage = (event) => {
      const data = JSON.parse(event.data);
      console.log("SSE Event:", data);

      if (data.progress !== undefined) {
        setProgress(data.progress);

        if (data.progress >= 100) {
          setState("completed");
        }
      }

      if (data.status) {
        setState(data.status);
      }

      if (data.summary_text) {
        setSummary({
          summary_text: data.summary_text,
          key_points: data.key_points || [],
          timestamps: data.timestamps || [],
        });
      }

      if (data.error) {
        setState("error");
        setErrorMsg(data.error);
      }
    };

    evtSource.onerror = () => {
      evtSource.close();

      if (!summaryRef.current)
        setErrorMsg("Connection lost. Please try again.");
    };

    return () => evtSource.close();
  }, [summaryId]);

  if (state === "error") {
    return (
      <div className="text-center py-16">
        <AlertCircle className="w-16 h-16 text-red-500 mx-auto mb-4" />
        <h3 className="text-xl font-semibold text-slate-800 mb-2">Error</h3>
        <p className="text-slate-600 mb-6">{errorMsg}</p>
        <Button
          onClick={onReset}
          className="bg-gradient-to-r from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700 text-white px-12 py-6 text-lg font-semibold"
        >
          Try Again
        </Button>
      </div>
    );
  }

  if (state === "completed" && summary) {
    return (
      <div className="text-center mt-8">
        <Sparkles className="w-16 h-16 text-green-500 mx-auto mb-4" />
        <h3 className="text-xl font-semibold text-slate-800 mb-2">
          Summary Generated!
        </h3>
        <p className="text-slate-600 mb-6">
          Your content has been successfully summarised.
        </p>

        <div className="text-left max-w-xl mx-auto mb-6">
          <h4 className="font-semibold mb-2">Summary:</h4>
          <p className="text-slate-700 mb-4">{summary.summary_text}</p>

          <h4 className="font-semibold mb-2">Key Points:</h4>
          <ul className="list-disc list-inside text-slate-700 mb-4">
            {summary.key_points.map((kp, idx) => (
              <li key={idx}>{kp}</li>
            ))}
          </ul>

          <h4 className="font-semibold mb-2">Timestamps:</h4>
          <ul className="list-disc list-inside text-slate-700">
            {summary.timestamps.map((ts, idx) => (
              <li key={idx}>
                {ts.time} — {ts.point}
              </li>
            ))}
          </ul>
        </div>

        <Button
          onClick={onReset}
          className="bg-gradient-to-r from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700 text-white px-12 py-6 text-lg font-semibold"
        >
          Process Another
        </Button>
      </div>
    );
  }

  const statusText =
    state === "queued"
      ? "Queued for processing..."
      : state === "transcribing"
      ? "Transcribing your media..."
      : "Generating summary...";

  return (
    <div className="text-center py-16">
      <Clock className="w-16 h-16 text-purple-500 mx-auto mb-4 animate-spin" />
      <h3 className="text-xl font-semibold text-slate-800 mb-2">
        {statusText}
      </h3>
      <p className="text-slate-600">This may take a few moments</p>
      <div className="h-3 bg-gray-200 rounded-full overflow-hidden">
        <div
          className="h-full bg-gradient-to-r from-purple-500 to-indigo-600 transition-all"
          style={{ width: `${progress}%` }}
        />
      </div>
      <p className="text-center text-sm text-gray-600 mt-2">
        {progress < 100 ? `Processing: ${progress}%` : "✅ Done!"}
      </p>
      {progress === 100 && (
        <button
          onClick={onReset}
          className="mt-4 px-4 cursor-pointer py-2 rounded-lg bg-purple-600 text-white hover:bg-purple-700"
        >
          Summarise another
        </button>
      )}
    </div>
  );
};
