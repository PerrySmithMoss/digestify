"use client";

import React, { useState, useRef } from "react";
import { Clock, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FileUpload } from "./file-upload";

type ProcessingState = "idle" | "processing" | "complete";

export const UploadMediaForm: React.FC = () => {
  const [url, setUrl] = useState<string>("");
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [processingState, setProcessingState] =
    useState<ProcessingState>("idle");
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files && files.length > 0) {
      setSelectedFile(files[0]);
    }
  };

  const handleProcessContent = () => {
    if (!url.trim() && !selectedFile) {
      alert("Please provide a URL or select a file first!");
      return;
    }

    setProcessingState("processing");

    setTimeout(() => {
      setProcessingState("complete");
    }, 3000);
  };

  const resetForm = () => {
    setUrl("");
    setSelectedFile(null);
    setProcessingState("idle");
  };

  if (processingState === "processing") {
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

  if (processingState === "complete") {
    return (
      <div className="text-center py-16">
        <Sparkles className="w-16 h-16 text-green-500 mx-auto mb-4" />
        <h3 className="text-xl font-semibold text-slate-800 mb-2">
          Summary Generated!
        </h3>
        <p className="text-slate-600 mb-6">
          Your content has been successfully summarized
        </p>
        <Button
          onClick={resetForm}
          className="bg-gradient-to-r from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700"
        >
          Process Another
        </Button>
      </div>
    );
  }

  return (
    <>
      <FileUpload />

      <div className="mt-6">
        <Input
          type="text"
          placeholder="Or paste a YouTube, Vimeo, or audio link here..."
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          className="text-center py-6 text-lg border-2 focus:border-purple-500 transition-colors"
        />
      </div>

      <Button
        onClick={handleProcessContent}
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
    </>
  );
};
