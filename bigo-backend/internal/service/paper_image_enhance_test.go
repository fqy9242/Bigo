package service

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestEnhancePaperAnswerImageReducesUnevenBackgroundAndKeepsInk(t *testing.T) {
	const width, height = 900, 600
	source := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			background := uint8(150 + 85*x/(width-1))
			source.SetGray(x, y, color.Gray{Y: background})
		}
	}
	for y := 275; y < 285; y++ {
		for x := 340; x < 560; x++ {
			source.SetGray(x, y, color.Gray{Y: 45})
		}
	}

	var input bytes.Buffer
	if err := png.Encode(&input, source); err != nil {
		t.Fatalf("encode source image: %v", err)
	}
	enhancedData, ok := enhancePaperAnswerImage(input.Bytes())
	if !ok || len(enhancedData) == 0 {
		t.Fatal("expected image enhancement to succeed")
	}
	enhanced, _, err := image.Decode(bytes.NewReader(enhancedData))
	if err != nil {
		t.Fatalf("decode enhanced image: %v", err)
	}
	if got := enhanced.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("unexpected enhanced size: %v", got)
	}

	left := int(paperLuminance(enhanced.At(100, 100)))
	right := int(paperLuminance(enhanced.At(800, 100)))
	if difference := absPaperInt(left - right); difference >= 25 {
		t.Fatalf("expected background illumination to be flattened, left=%d right=%d", left, right)
	}
	background := int(paperLuminance(enhanced.At(450, 250)))
	ink := int(paperLuminance(enhanced.At(450, 280)))
	if background-ink < 80 {
		t.Fatalf("expected handwriting contrast to remain visible, background=%d ink=%d", background, ink)
	}
}

func TestApplyPaperImageOrientationRotatesClockwise(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 3))
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 255, A: 255}
	source.SetNRGBA(0, 0, red)
	source.SetNRGBA(1, 2, green)

	rotated := applyPaperImageOrientation(source, 6)
	if got := rotated.Bounds().Size(); got.X != 3 || got.Y != 2 {
		t.Fatalf("unexpected rotated size: %v", got)
	}
	if got := color.NRGBAModel.Convert(rotated.At(2, 0)).(color.NRGBA); got != red {
		t.Fatalf("expected top-left source pixel at rotated coordinate (2,0), got %#v", got)
	}
	if got := color.NRGBAModel.Convert(rotated.At(0, 1)).(color.NRGBA); got != green {
		t.Fatalf("expected bottom-right source pixel at rotated coordinate (0,1), got %#v", got)
	}
}

func TestBuildPaperAnswerImagePartsKeepsOriginalAndAddsScan(t *testing.T) {
	source := image.NewGray(image.Rect(0, 0, 20, 10))
	for index := range source.Pix {
		source.Pix[index] = 230
	}
	var input bytes.Buffer
	if err := png.Encode(&input, source); err != nil {
		t.Fatalf("encode source image: %v", err)
	}

	original, enhanced := buildPaperAnswerImageParts("answer-page.png", "image/png", input.Bytes())
	if original.Name != "answer-page.png" || original.Kind != "paper-answer-original" || original.MIME != "image/png" {
		t.Fatalf("unexpected original part: %#v", original)
	}
	if !strings.HasPrefix(original.DataURL, "data:image/png;base64,") {
		t.Fatalf("unexpected original data URL prefix: %q", original.DataURL)
	}
	encodedOriginal := strings.TrimPrefix(original.DataURL, "data:image/png;base64,")
	decodedOriginal, err := base64.StdEncoding.DecodeString(encodedOriginal)
	if err != nil || !bytes.Equal(decodedOriginal, input.Bytes()) {
		t.Fatal("expected original bytes to remain unchanged")
	}
	if enhanced.Name != "answer-page-scan.jpg" || enhanced.Kind != "paper-answer-enhanced" || enhanced.MIME != "image/jpeg" {
		t.Fatalf("unexpected enhanced part: %#v", enhanced)
	}
	if !strings.HasPrefix(enhanced.DataURL, "data:image/jpeg;base64,") {
		t.Fatalf("unexpected enhanced data URL prefix: %q", enhanced.DataURL)
	}
}

func TestBuildPaperAnswerImagePartsPreservesPageWhenEnhancementFails(t *testing.T) {
	original, enhanced := buildPaperAnswerImageParts("answer.webp", "image/webp", []byte("unsupported image"))
	if !strings.HasPrefix(original.DataURL, "data:image/webp;base64,") {
		t.Fatalf("expected original image to remain available, got %q", original.DataURL)
	}
	if enhanced.Kind != "paper-answer-enhanced-unavailable" || !strings.Contains(enhanced.Text, "同页原图") {
		t.Fatalf("expected an enhanced-image placeholder that preserves page order: %#v", enhanced)
	}
}

func absPaperInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
