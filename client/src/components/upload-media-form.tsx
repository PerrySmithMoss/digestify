"use client";

import React, { useState, useRef } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FileUpload } from "./file-upload";

export const UploadMediaForm: React.FC = () => {
  const [url, setUrl] = useState<string>(
    "https://www.youtube.com/watch?v=BPC7e8W8u18"
  );
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const router = useRouter();

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files && files.length > 0) {
      setSelectedFile(files[0]);
    }
  };

  const resetForm = () => {
    setUrl("");
    setSelectedFile(null);
    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  const handleSummaryGeneration = async () => {
    if (!url.trim() && !selectedFile) {
      alert("Please provide a URL or select a file first!");
      return;
    }

    setIsSubmitting(true);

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

      if (!res.ok) throw new Error("Failed to create summary");

      const data = await res.json();
      const summaryId = data.id;

      router.push(`/summary/${summaryId}`);
    } catch (err) {
      console.error("Failed to create summary:", err);
      alert("Failed to create summary. Please try again.");
      setIsSubmitting(false);
    }
  };

  return (
    <div className="pt-10">
      <FileUpload />

      <div className="mt-6">
        <Input
          type="text"
          placeholder="Or paste a YouTube, Vimeo, or audio link here..."
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          className="text-center py-6 text-lg border-2 focus:border-purple-500 transition-colors"
        />
        <p className="text-sm text-center text-slate-600 mt-2">
          Free users can summarise videos and audio up to{" "}
          <strong className="font-bold">10 minutes</strong>. Longer content
          requires a paid plan.
        </p>
      </div>

      <Button
        onClick={handleSummaryGeneration}
        disabled={isSubmitting}
        className="mt-6 bg-gradient-to-r w-full from-purple-500 to-indigo-600 hover:from-purple-600 hover:to-indigo-700 text-white px-12 py-6 text-lg font-semibold tracking-wide uppercase hover:shadow-lg cursor-pointer disabled:opacity-70"
      >
        {isSubmitting ? "Processing..." : "Generate Summary"}
      </Button>

      <Button
        variant="ghost"
        onClick={resetForm}
        className="mt-2 w-full tracking-wide cursor-pointer"
      >
        Reset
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
