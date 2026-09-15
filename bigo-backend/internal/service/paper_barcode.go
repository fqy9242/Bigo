package service

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"strings"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
)

const (
	paperBarcodePixelWidth  = 720
	paperBarcodePixelHeight = 150
)

func buildPaperBarcodePNG(paperCode string) ([]byte, error) {
	code := strings.ToUpper(strings.TrimSpace(paperCode))
	if code == "" {
		return nil, nil
	}
	encoded, err := code128.Encode(code)
	if err != nil {
		return nil, fmt.Errorf("生成试卷条形码失败: %w", err)
	}
	scaled, err := barcode.Scale(encoded, paperBarcodePixelWidth, paperBarcodePixelHeight)
	if err != nil {
		return nil, fmt.Errorf("缩放试卷条形码失败: %w", err)
	}
	var output bytes.Buffer
	if err := png.Encode(&output, scaled); err != nil {
		return nil, fmt.Errorf("编码试卷条形码失败: %w", err)
	}
	return output.Bytes(), nil
}

func buildPaperBarcodeDataURI(paperCode string) (string, error) {
	data, err := buildPaperBarcodePNG(paperCode)
	if err != nil || len(data) == 0 {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}
