package main

import (
	"io"
	"log"
	"net/http"
	"strings"

	_ "golang.org/x/image/webp"
)

const (
	MaxUploadSize = 20 << 20 // 20 MB
)

var (
	defaultQualityLevel = QualityHigh

	// supported target formats -> content-type
	supportedFormats = map[string]string{
		"png":  "image/png",
		"jpg":  "image/jpeg",
		"jpeg": "image/jpeg",
		"webp": "image/webp",
	}
)

func parseQualityLevel(s string) QualityLevel {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "best", "original":
		return QualityBest
	case "high":
		return QualityHigh
	case "medium":
		return QualityMedium
	case "low":
		return QualityLow
	default:
		return defaultQualityLevel
	}
}

func isValidFormat(s string) bool {
	_, ok := supportedFormats[strings.ToLower(strings.TrimSpace(s))]
	return ok
}

func contentTypeForFormat(s string) string {
	if v, ok := supportedFormats[strings.ToLower(strings.TrimSpace(s))]; ok {
		return v
	}
	return "application/octet-stream"
}

func makeConvertHandler(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize+1024)
		if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("image")
		if err != nil {
			http.Error(w, "image form field is required", http.StatusBadRequest)
			return
		}
		defer file.Close()

		target := strings.ToLower(strings.TrimSpace(r.FormValue("format")))
		if target == "" {
			http.Error(w, "format is required", http.StatusBadRequest)
			return
		}
		if !isValidFormat(target) {
			http.Error(w, "unsupported format", http.StatusBadRequest)
			return
		}

		qualityParam := r.FormValue("quality")
		q := parseQualityLevel(qualityParam)

		// set response headers (download)
		w.Header().Set("Content-Type", contentTypeForFormat(target))
		w.Header().Set("Content-Disposition", `attachment; filename="`+strings.Split(header.Filename, ".")[0]+"-converted."+target+`"`)

		limited := io.LimitReader(file, MaxUploadSize+1)

		// convert
		if err := Convert(limited, w, target, q); err != nil {
			// Log internal error but return client-friendly message
			logger.Printf("conversion failed for %s -> %s : %v", header.Filename, target, err)
			http.Error(w, "conversion failed: "+err.Error(), http.StatusBadRequest)
			return
		}

		logger.Printf("converted %s -> %s", header.Filename, target)
	}
}
