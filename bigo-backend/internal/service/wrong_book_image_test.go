package service

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestNormalizeWrongBookImageRegionsSelectsOnlyValidQuestionImages(t *testing.T) {
	regions := normalizeWrongBookImageRegions([]dto.AIQuestionImageRegionVO{
		{ImageIndex: 1, X: 100, Y: 200, Width: 700, Height: 500},
		{ImageIndex: 1, X: 100, Y: 200, Width: 700, Height: 500},
		{ImageIndex: 3, X: 0, Y: 0, Width: 1000, Height: 1000},
		{ImageIndex: 0, X: 0, Y: 0, Width: 10, Height: 10},
	}, 2)

	if len(regions) != 1 {
		t.Fatalf("expected one valid deduplicated region, got %#v", regions)
	}
	if regions[0].ImageIndex != 1 {
		t.Fatalf("expected only the second uploaded image, got %#v", regions)
	}
}

func TestBuildWrongBookPrintImageUsesQuestionCrop(t *testing.T) {
	source := image.NewGray(image.Rect(0, 0, 1000, 500))
	for index := range source.Pix {
		source.Pix[index] = 230
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}

	result, err := buildWrongBookPrintImage(encoded.Bytes(), &dto.AIQuestionImageRegionVO{
		ImageIndex: 0,
		X:          250,
		Y:          100,
		Width:      500,
		Height:     600,
	})
	if err != nil {
		t.Fatal(err)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(result))
	if err != nil {
		t.Fatal(err)
	}
	if config.Width != 500 || config.Height != 300 {
		t.Fatalf("expected a 500x300 question crop, got %dx%d", config.Width, config.Height)
	}
}
