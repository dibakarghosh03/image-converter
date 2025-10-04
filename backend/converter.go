package main

import (
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/chai2010/webp"
)

type QualityLevel int

const (
	QualityBest QualityLevel = iota
	QualityHigh
	QualityMedium
	QualityLow
)

func (q QualityLevel) String() string {
	switch q {
	case QualityBest:
		return "best"
	case QualityHigh:
		return "high"
	case QualityMedium:
		return "medium"
	case QualityLow:
		return "low"
	default:
		return "best"
	}
}

// map quality levels to actual encoder params
func mapQuality(format string, q QualityLevel) (jpegOpts *jpeg.Options, webpOpts *webp.Options, pngComp png.CompressionLevel) {
	switch format {
	case "jpg", "jpeg":
		switch q {
		case QualityBest:
			return &jpeg.Options{Quality: 100}, nil, 0
		case QualityHigh:
			return &jpeg.Options{Quality: 90}, nil, 0
		case QualityMedium:
			return &jpeg.Options{Quality: 75}, nil, 0
		case QualityLow:
			return &jpeg.Options{Quality: 50}, nil, 0
		}
	case "webp":
		switch q {
		case QualityBest:
			return nil, &webp.Options{Lossless: false, Quality: 100}, 0
		case QualityHigh:
			return nil, &webp.Options{Lossless: false, Quality: 90}, 0
		case QualityMedium:
			return nil, &webp.Options{Lossless: false, Quality: 75}, 0
		case QualityLow:
			return nil, &webp.Options{Lossless: false, Quality: 50}, 0
		}
	case "png":
		switch q {
		case QualityBest:
			return nil, nil, png.NoCompression
		case QualityHigh:
			return nil, nil, png.BestSpeed
		case QualityMedium:
			return nil, nil, png.DefaultCompression
		case QualityLow:
			return nil, nil, png.BestCompression
		}
	}

	// default to best quality
	return &jpeg.Options{Quality: 100}, &webp.Options{Quality: 100}, png.NoCompression
}

// Convert converts an input image (from reader) to the given target format with specified quality.
// Supported now: png, jpg/jpeg
func Convert(r io.Reader, w io.Writer, target string, quality QualityLevel) error {
	// decode image
	img, _, err := image.Decode(r)
	if err != nil {
		return err
	}

	jpegOpts, webpOpts, pngComp := mapQuality(target, quality)

	switch target {
	case "png":
		enc := png.Encoder{CompressionLevel: pngComp}
		return enc.Encode(w, img)

	case "jpg", "jpeg":
		return jpeg.Encode(w, img, jpegOpts)

	case "webp":
		return webp.Encode(w, img, webpOpts)

	default:
		return errors.New("unsupported target format")
	}
}
