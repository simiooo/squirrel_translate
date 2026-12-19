package llm

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"

	"github.com/simiooo/squirrel_translate/internal/core"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Vision providers commonly preprocess images toward a DeepSeek-style budget
// of roughly 1300x1300 total pixels (~1024 visual tokens) and reject oversized
// payloads. Capping locally keeps uploads fast without losing detail the model
// would keep anyway.
type visionImageBudget struct {
	maxPixels int64
	maxEdge   int
	maxBytes  int
}

var defaultVisionImageBudget = visionImageBudget{
	maxPixels: 1300 * 1300,
	maxEdge:   2560,
	maxBytes:  5 << 20,
}

func fitVisionSelection(selection core.Selection) core.Selection {
	if len(selection.Images) > 0 {
		images := make([][]byte, len(selection.Images))
		for i, data := range selection.Images {
			images[i] = fitVisionImage(data)
		}
		selection.Images = images
	}
	if len(selection.ImagePNG) > 0 {
		selection.ImagePNG = fitVisionImage(selection.ImagePNG)
	}
	if len(selection.ContextImagePNG) > 0 {
		selection.ContextImagePNG = fitVisionImage(selection.ContextImagePNG)
	}
	return selection
}

func fitVisionImage(data []byte) []byte {
	return fitVisionImageWithBudget(data, defaultVisionImageBudget)
}

func fitVisionImageWithBudget(data []byte, budget visionImageBudget) []byte {
	if len(data) == 0 {
		return data
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return data
	}
	scale := 1.0
	if budget.maxPixels > 0 {
		if area := int64(w) * int64(h); area > budget.maxPixels {
			scale = math.Sqrt(float64(budget.maxPixels) / float64(area))
		}
	}
	if budget.maxEdge > 0 {
		if longest := float64(max(w, h)) * scale; longest > float64(budget.maxEdge) {
			scale = float64(budget.maxEdge) / float64(max(w, h))
		}
	}
	if scale >= 1 && (budget.maxBytes <= 0 || len(data) <= budget.maxBytes) {
		return data
	}

	current := img
	if scale < 1 {
		nw := max(1, int(math.Floor(float64(w)*scale)))
		nh := max(1, int(math.Floor(float64(h)*scale)))
		current = resizeVisionImage(img, nw, nh)
	}

	var encoded []byte
	if scale < 1 {
		encoded = encodeVisionPNG(current, png.BestSpeed)
		if budget.maxBytes > 0 && len(encoded) > budget.maxBytes {
			encoded = encodeVisionPNG(current, png.BestCompression)
		}
	} else {
		// Dimensions already fit; try a lossless re-encode before shrinking.
		encoded = encodeVisionPNG(current, png.BestCompression)
	}
	if len(encoded) == 0 {
		return data
	}
	if budget.maxBytes <= 0 || len(encoded) <= budget.maxBytes {
		return encoded
	}

	w, h = current.Bounds().Dx(), current.Bounds().Dy()
	for len(encoded) > budget.maxBytes && max(w, h) > 64 {
		ratio := math.Sqrt(float64(budget.maxBytes) / float64(len(encoded)))
		factor := min(0.85, max(0.4, ratio*0.95))
		nw := max(1, int(math.Floor(float64(w)*factor)))
		nh := max(1, int(math.Floor(float64(h)*factor)))
		if nw >= w && nh >= h {
			if w >= h {
				nw = max(1, w-1)
			} else {
				nh = max(1, h-1)
			}
		}
		current = resizeVisionImage(current, nw, nh)
		w, h = nw, nh
		next := encodeVisionPNG(current, png.BestCompression)
		if len(next) == 0 {
			break
		}
		encoded = next
	}
	return encoded
}

func resizeVisionImage(src image.Image, width, height int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst
}

func encodeVisionPNG(img image.Image, level png.CompressionLevel) []byte {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: level}
	if err := encoder.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
