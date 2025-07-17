"use client";

import React, { useState, useRef, useCallback } from "react";
import { Upload, CheckCircle } from "lucide-react";

export const FileUpload: React.FC = () => {
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [isDragOver, setIsDragOver] = useState<boolean>(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(false);
  }, []);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(false);
    const files = e.dataTransfer.files;
    if (files.length > 0) {
      setSelectedFile(files[0]);
    }
  }, []);

  const handleUploadClick = () => {
    fileInputRef.current?.click();
  };

  return (
    <div
      className={`border-2 border-dashed rounded-xl p-12 cursor-pointer transition-all duration-300 ${
        isDragOver
          ? "border-purple-500 bg-purple-50 scale-105"
          : selectedFile
          ? "border-green-500 bg-green-50"
          : "border-slate-300 bg-slate-50 hover:border-purple-400 hover:bg-purple-50/50"
      }`}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
      onClick={handleUploadClick}
    >
      <div className="text-center">
        {selectedFile ? (
          <CheckCircle className="w-16 h-16 text-green-500 mx-auto mb-4" />
        ) : (
          <Upload className="w-16 h-16 text-purple-500 mx-auto mb-4 animate-bounce" />
        )}
        <h3 className="text-xl font-semibold text-slate-800 mb-2">
          {selectedFile
            ? `File Selected: ${selectedFile.name}`
            : "Drag & Drop or Click to Upload"}
        </h3>
        <p className="text-slate-600 mb-6">
          {selectedFile
            ? "Ready to generate summary"
            : "Support for MP4, MP3, MOV, WAV and more"}
        </p>
      </div>
    </div>
  );
};
