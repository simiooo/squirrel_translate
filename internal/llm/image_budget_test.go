package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/simiooo/squirrel_translate/internal/core"
)

func budgetTestPNG(t *testing.T, img image.Image, level png.CompressionLevel) []byte {
	t.Helper()
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: level}
	if err := encoder.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func budgetTestImage(width, height int, noisy bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	rng := rand.New(rand.NewSource(1))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if noisy {
				img.SetNRGBA(x, y, color.NRGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: 255})
			} else {
				img.SetNRGBA(x, y, color.NRGBA{R: uint8(x % 200), G: uint8(y % 180), B: 120, A: 255})
			}
		}
	}
	return img
}

func TestFitVisionImageLeavesImagesWithinBudgetUntouched(t *testing.T) {
	original := budgetTestPNG(t, budgetTestImage(120, 60, false), png.BestSpeed)
	if got := fitVisionImage(original); !bytes.Equal(got, original) {
		t.Fatal("small image was re-encoded instead of being sent as captured")
	}
	raw := []byte("legacy non-image bytes")
	if got := fitVisionImage(raw); !bytes.Equal(got, raw) {
		t.Fatal("undecodable legacy bytes were altered")
	}
}

func TestFitVisionImageCapsBaselinePixelArea(t *testing.T) {
	large := budgetTestPNG(t, budgetTestImage(2000, 1000, false), png.BestSpeed)
	fitted := fitVisionImage(large)
	decoded, err := png.Decode(bytes.NewReader(fitted))
	if err != nil {
		t.Fatal(err)
	}
	w, h := decoded.Bounds().Dx(), decoded.Bounds().Dy()
	if int64(w)*int64(h) > defaultVisionImageBudget.maxPixels {
		t.Fatalf("fitted image kept too many pixels: %dx%d", w, h)
	}
	if w >= 2000 || h >= 1000 || w < 1800 {
		t.Fatalf("unexpected fitted dimensions: %dx%d", w, h)
	}
}

func TestFitVisionImageLosslesslyReencodesBeforeShrinking(t *testing.T) {
	img := budgetTestImage(1300, 1300, false)
	for y := 0; y < 1300; y += 7 {
		for x := 0; x < 1300; x += 11 {
			img.SetNRGBA(x, y, color.NRGBA{R: 10, G: 20, B: 30, A: 254})
		}
	}
	oversized := budgetTestPNG(t, img, png.NoCompression)
	if len(oversized) <= defaultVisionImageBudget.maxBytes {
		t.Fatalf("test image was not larger than the byte cap: %d", len(oversized))
	}
	fitted := fitVisionImage(oversized)
	if len(fitted) > defaultVisionImageBudget.maxBytes {
		t.Fatalf("fitted image still exceeds the byte cap: %d", len(fitted))
	}
	decoded, err := png.Decode(bytes.NewReader(fitted))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 1300 || decoded.Bounds().Dy() != 1300 {
		t.Fatalf("lossless re-encode shrank an image that already fit: %v", decoded.Bounds())
	}
}

func TestFitVisionImageDownscalesUntilUnderByteCap(t *testing.T) {
	noisy := budgetTestPNG(t, budgetTestImage(200, 150, true), png.BestSpeed)
	budget := visionImageBudget{maxPixels: 1_000_000_000, maxEdge: 10000, maxBytes: 16 << 10}
	fitted := fitVisionImageWithBudget(noisy, budget)
	if len(fitted) > budget.maxBytes {
		t.Fatalf("fitted image still exceeds byte cap: %d > %d", len(fitted), budget.maxBytes)
	}
	decoded, err := png.Decode(bytes.NewReader(fitted))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() >= 200 || decoded.Bounds().Dy() >= 150 {
		t.Fatalf("byte-cap fallback did not downscale: %v", decoded.Bounds())
	}
}

func TestVisionStreamSendsShrunkContextAndKeepsSelection(t *testing.T) {
	selected := budgetTestPNG(t, budgetTestImage(200, 100, false), png.BestSpeed)
	contextImage := budgetTestPNG(t, budgetTestImage(2000, 1000, false), png.BestSpeed)
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, map[string]string{"content": "<source>text</source><translation>译文</translation>"}, "")
		sse(w, map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	err := Stream(context.Background(), Request{
		Selection: core.Selection{ImagePNG: selected, ContextImagePNG: contextImage, Locale: "zh-CN"},
		Mode:      "image",
		Target:    "简体中文",
		Config:    testConfig(server.URL),
		Key:       "test-vision-key",
	}, func(Event) {})
	if err != nil {
		t.Fatal(err)
	}
	msgs := captured["messages"].([]any)
	parts := msgs[1].(map[string]any)["content"].([]any)
	decodePart := func(part any) []byte {
		url := part.(map[string]any)["image_url"].(map[string]any)["url"].(string)
		prefix := "data:image/png;base64,"
		if !strings.HasPrefix(url, prefix) {
			t.Fatalf("image was not sent as PNG: %q", url[:min(len(url), 40)])
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, prefix))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	gotSelected := decodePart(parts[1])
	gotContext := decodePart(parts[2])
	if !bytes.Equal(gotSelected, selected) {
		t.Fatal("selection image was altered even though it fit the budget")
	}
	ctxImg, err := png.Decode(bytes.NewReader(gotContext))
	if err != nil {
		t.Fatal(err)
	}
	if int64(ctxImg.Bounds().Dx())*int64(ctxImg.Bounds().Dy()) > defaultVisionImageBudget.maxPixels {
		t.Fatalf("context image kept too many pixels: %v", ctxImg.Bounds())
	}
	if ctxImg.Bounds().Dx() >= 2000 {
		t.Fatalf("context image was not downscaled: %v", ctxImg.Bounds())
	}
}
