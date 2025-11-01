"use client";

import React, { useState, useRef } from "react";
import { Clock } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FileUpload } from "./file-upload";
import { SummaryProgress } from "./summary-progress";

type ProcessingState = "idle" | "processing" | "complete";

export const UploadMediaForm: React.FC = () => {
  const [url, setUrl] = useState<string>(
    "https://www.youtube.com/watch?v=BPC7e8W8u18"
  );
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [processingState, setProcessingState] =
    useState<ProcessingState>("idle");
  const [summaryId, setSummaryId] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files && files.length > 0) {
      setSelectedFile(files[0]);
    }
  };

  const resetForm = () => {
    setUrl("");
    setSelectedFile(null);
    setProcessingState("idle");
    setSummaryId(null);

    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  const handleSummaryGeneration = async () => {
    if (!url.trim() && !selectedFile) {
      alert("Please provide a URL or select a file first!");
      return;
    }

    setProcessingState("processing");

    try {
      const formData = new FormData();

      if (selectedFile) formData.append("file", selectedFile);
      else formData.append("media_url", url);

      const res = await fetch(
        `${process.env.NEXT_PUBLIC_API_URL}/api/v1/summaries`,
        {
          method: "POST",
          body: formData,
        }
      );
      const data = await res.json();

      setSummaryId(data.id);
    } catch (err) {
      console.error("Failed to create summary:", err);
      alert("Failed to create summary");
    }
  };

  if (summaryId) {
    return <SummaryProgress summaryId={summaryId} onReset={resetForm} />;
  }

  if (processingState === "processing" && summaryId) {
    return (
      <div className="text-center py-16">
        <Clock className="w-16 h-16 text-purple-500 mx-auto mb-4 animate-spin" />
        <h3 className="text-xl font-semibold text-slate-800 mb-2">
          Processing your content...
        </h3>
        <p className="text-slate-600">This may take a few moments</p>
      </div>
    );
  }

  return (
    <div className="pt-10">
      <FileUpload />

      <div className="mt-6">
        <Input
          type="text"
          // e.g https://www.youtube.com/watch?v=BPC7e8W8u18
          placeholder="Or paste a YouTube, Vimeo, or audio link here..."
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          className="text-center py-6 text-lg border-2 focus:border-purple-500 transition-colors"
        />
      </div>

      <Button
        onClick={handleSummaryGeneration}
        className="mt-6 bg-gradient-to-r w-full from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700 text-white px-12 py-6 text-lg font-semibold tracking-wide uppercase hover:shadow-lg cursor-pointer"
      >
        Generate Summary
      </Button>

      <Input
        type="file"
        ref={fileInputRef}
        onChange={handleFileSelect}
        accept="video/*,audio/*"
        className="hidden"
      />
    </div>
  );
};
