"use client";

import React, { useEffect, useState } from "react";
import { Clock, Sparkles, AlertCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { SummaryData, SummaryProgressState } from "@/types/summary";

interface SummaryProgressProps {
  summaryId: string;
  initialData?: SummaryData | null;
  onReset?: () => void;
}

export const SummaryProgress: React.FC<SummaryProgressProps> = ({
  summaryId,
  initialData,
  onReset,
}) => {
  const [summary, setSummary] = useState<SummaryData | null>(
    initialData || null
  );
  const [state, setState] = useState<SummaryProgressState>(
    initialData?.status || "queued"
  );
  const [progress, setProgress] = useState<number>(initialData?.progress || 0);
  const [errorMsg, setErrorMsg] = useState<string | null>(
    initialData?.error || null
  );
  const [showFreeLimitMessage, setShowFreeLimitMessage] = useState(false);

  useEffect(() => {
    if (!summaryId) return;

    if (state === "completed" && summary?.summary_text) return;

    const evtSource = new EventSource(
      `${process.env.NEXT_PUBLIC_API_URL}/api/v1/summaries/${summaryId}/progress`
    );

    evtSource.onmessage = (event) => {
      const data = JSON.parse(event.data) as SummaryData & { code?: string };

      if (data.status === "error" || data.error) {
        setState("error");
        setErrorMsg(data.error || "Something went wrong.");

        if (data.code === "FREE_LIMIT_EXCEEDED") {
          setShowFreeLimitMessage(true);
        }
        return;
      }

      if (data.progress !== undefined) setProgress(data.progress);
      if (data.status) setState(data.status);
      if (data.summary_text) setSummary(data);
    };

    evtSource.onerror = () => {
      console.warn("SSE connection lost.");
      evtSource.close();
    };

    return () => evtSource.close();
  }, [summaryId, state, summary?.summary_text]);

  if (state === "error") {
    return (
      <div className="text-center py-16">
        <AlertCircle className="w-16 h-16 text-red-500 mx-auto mb-4" />
        <h3 className="text-xl font-semibold text-slate-800 mb-2">Error</h3>
        <p className="text-slate-600 mb-6">{errorMsg}</p>

        {showFreeLimitMessage && (
          <div className="mt-4 p-4 bg-yellow-50 rounded-md border-l-4 border-yellow-400 text-yellow-800">
            This video exceeded the free limit.{" "}
            <a href="/pricing" className="underline font-semibold">
              Upgrade to Premium
            </a>{" "}
            for full-length summaries.
          </div>
        )}

        {onReset && (
          <Button
            onClick={onReset}
            className="bg-gradient-to-r from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700 text-white px-12 py-6 text-lg font-semibold mt-6"
          >
            Try Again
          </Button>
        )}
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

          {summary.key_points && summary.key_points.length > 0 && (
            <>
              <h4 className="font-semibold mb-2">Key Points:</h4>
              <ul className="list-disc list-inside text-slate-700 mb-4">
                {summary.key_points.map((kp, idx) => (
                  <li key={idx}>{kp}</li>
                ))}
              </ul>
            </>
          )}

          {summary.timestamps && summary.timestamps.length > 0 && (
            <>
              <h4 className="font-semibold mb-2">Timestamps:</h4>
              <ul className="list-disc list-inside text-slate-700">
                {summary.timestamps.map((ts, idx) => (
                  <li key={idx}>
                    {ts.time} — {ts.point}
                  </li>
                ))}
              </ul>
            </>
          )}
        </div>

        {onReset && (
          <Button
            onClick={onReset}
            className="bg-gradient-to-r from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700 text-white px-12 py-6 text-lg font-semibold"
          >
            Process Another
          </Button>
        )}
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
      <div className="h-3 bg-gray-200 rounded-full overflow-hidden mt-4">
        <div
          className="h-full bg-gradient-to-r from-purple-500 to-indigo-600 transition-all"
          style={{ width: `${progress}%` }}
        />
      </div>
      <p className="text-center text-sm text-gray-600 mt-2">
        {progress < 100 ? `Processing: ${progress}%` : "✅ Done!"}
      </p>
    </div>
  );
};
