import React, { useState, useEffect } from "react";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardFooter,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { UploadCloud, X, Loader2, Download, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { toast } from "sonner";
import axios from "axios";

const ACCEPTED_IMAGE_TYPES = [
  "image/jpeg",
  "image/jpg",
  "image/png",
  "image/webp",
];
const MAX_FILE_SIZE = 20 * 1024 * 1024; // 20MB

const ImageConverter: React.FC = () => {
  const [file, setFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [convertedUrl, setConvertedUrl] = useState<string | null>(null);
  const [isConverting, setIsConverting] = useState(false);
  const [format, setFormat] = useState("png");
  const [quality, setQuality] = useState("best");

  // Revoke URL on unmount
  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl);
      if (convertedUrl) URL.revokeObjectURL(convertedUrl);
    };
  }, [previewUrl, convertedUrl]);

  const handleFileSelect = (f: File | undefined) => {
    if (!f) return;
    if (f.size > MAX_FILE_SIZE) {
      toast.error("File too large! Max 20MB.");
      return;
    }
    if (!ACCEPTED_IMAGE_TYPES.includes(f.type)) {
      toast.error("Invalid file type! Only PNG, JPG, WEBP allowed.");
      return;
    }

    if (previewUrl) URL.revokeObjectURL(previewUrl);
    setFile(f);
    setPreviewUrl(URL.createObjectURL(f));
    setConvertedUrl(null);
  };

  const removeFile = () => {
    if (previewUrl) URL.revokeObjectURL(previewUrl);
    if (convertedUrl) URL.revokeObjectURL(convertedUrl);
    setFile(null);
    setPreviewUrl(null);
    setConvertedUrl(null);
    setFormat("png");
    setQuality("best");
  };

  const handleDrag = (e: React.DragEvent<HTMLDivElement>, enter: boolean) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(enter);
  };

  const handleDrop = (e: React.DragEvent<HTMLDivElement>) => {
    handleDrag(e, false);
    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      handleFileSelect(e.dataTransfer.files[0]);
    }
  };

  const handleConvert = async () => {
    if (!file) {
      toast.error("Please select an image to convert.");
      return;
    }

    try {
      setIsConverting(true);

      const formData = new FormData();
      formData.append("image", file);
      formData.append("format", format);
      formData.append("quality", quality);

      const res = await axios.post("http://localhost:8080/convert", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
        responseType: "blob",
      });

      if (res.status !== 200) {
        toast.error("Conversion failed.");
        return;
      }

      const blob = new Blob([res.data]);
      setConvertedUrl(URL.createObjectURL(blob));

      toast.success("Conversion successful.");
    } catch (error) {
      toast.error("An error occurred while converting the image.");
      console.error(error);
    } finally {
      setIsConverting(false);
    }
  };

  const handleDownload = () => {
    if (!convertedUrl || !file) return;
    const link = document.createElement("a");
    link.href = convertedUrl;
    const originalName =
      file.name.substring(0, file.name.lastIndexOf(".")) || "converted";
    link.download = `${originalName}-converted.${format}`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  return (
    <div className="flex items-center justify-center min-h-screen w-screen p-6 bg-transparent">
      <Card className="w-full max-w-xl shadow-lg bg-white/5 backdrop-blur-md ">
        <CardHeader>
          <CardTitle className="text-center text-xl font-bold">
            🖼️ Image Converter
          </CardTitle>
        </CardHeader>
        <CardContent className="">
          {/* Drag & Drop area */}
          <div
            onDragEnter={(e) => handleDrag(e, true)}
            onDragLeave={(e) => handleDrag(e, false)}
            onDragOver={(e) => handleDrag(e, true)}
            onDrop={handleDrop}
            onClick={() =>
              !file && document.getElementById("file-upload")?.click()
            }
            className={cn(
              "relative flex flex-col items-center justify-center w-full h-64 border-2 border-dashed rounded-lg cursor-pointer transition-colors duration-300",
              isDragging
                ? "border-primary bg-primary/10"
                : "border-primary/30 hover:border-primary/50",
              !previewUrl && "bg-black/20",
            )}
          >
            <input
              id="file-upload"
              type="file"
              accept={ACCEPTED_IMAGE_TYPES.join(",")}
              className="hidden"
              onChange={(e) => handleFileSelect(e.target.files?.[0])}
            />

            {previewUrl ? (
              <>
                <img
                  src={previewUrl}
                  alt="preview"
                  className="object-contain w-full h-full rounded-lg p-2"
                />
                <Button
                  variant="destructive"
                  size="icon"
                  className="absolute top-3 right-3 z-10 h-8 w-8 shadow-md"
                  onClick={(e) => {
                    e.stopPropagation();
                    removeFile();
                  }}
                >
                  <X className="h-4 w-4" />
                </Button>
              </>
            ) : (
              <div className="flex flex-col items-center justify-center text-center p-4">
                <UploadCloud className="w-12 h-12 text-muted-foreground mb-3" />
                <p className="font-semibold text-foreground">
                  Drag & drop an image
                </p>
                <p className="text-sm text-muted-foreground">
                  or click to browse
                </p>
                <p className="text-xs text-muted-foreground mt-2">
                  PNG, JPG, WEBP up to 20MB
                </p>
              </div>
            )}
          </div>

          {/* Select options */}
          {file && !convertedUrl && (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-10">
              <div className="mx-auto">
                <p className="text-sm mb-2 font-medium">Output Format</p>
                <Select value={format} onValueChange={setFormat}>
                  <SelectTrigger>
                    <SelectValue placeholder="Select format" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="png">PNG</SelectItem>
                    <SelectItem value="jpeg">JPEG</SelectItem>
                    <SelectItem value="webp">WEBP</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="mx-auto">
                <p className="text-sm mb-2 font-medium">Quality</p>
                <Select value={quality} onValueChange={setQuality}>
                  <SelectTrigger>
                    <SelectValue placeholder="Select quality" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="best">Best</SelectItem>
                    <SelectItem value="high">High</SelectItem>
                    <SelectItem value="medium">Medium</SelectItem>
                    <SelectItem value="low">Low</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          )}

          {/* Converted preview */}
          {convertedUrl && (
            <div className="space-y-3">
              <h3 className="font-semibold text-center">
                ✅ Conversion Complete
              </h3>
              <div className="relative w-full h-64 border rounded-lg bg-card/50">
                <img
                  src={convertedUrl}
                  alt="Converted preview"
                  className="object-contain w-full h-full rounded-lg p-2"
                />
              </div>
            </div>
          )}
        </CardContent>
        <CardFooter className="flex flex-col sm:flex-row gap-4 justify-end">
          {convertedUrl && (
            <Button variant="outline" onClick={() => setConvertedUrl(null)}>
              <RefreshCw className="mr-2 h-4 w-4" /> Convert Again
            </Button>
          )}
          {file && !convertedUrl && (
            <Button onClick={handleConvert} disabled={isConverting}>
              {isConverting && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Convert
            </Button>
          )}
          {convertedUrl && (
            <Button onClick={handleDownload} variant={"destructive"}>
              <Download className="mr-2 h-4 w-4" /> Download
            </Button>
          )}
        </CardFooter>
      </Card>
    </div>
  );
};

export default ImageConverter;
