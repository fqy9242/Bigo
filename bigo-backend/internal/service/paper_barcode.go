package service

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/url"
	"os"
	"strings"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/qr"
)

const (
	paperBarcodePixelWidth  = 720
	paperBarcodePixelHeight = 150
	paperQRPixelSize        = 384
	paperQRQuietZone        = 24
	defaultBigoWebPublicURL = "https://bigo.codeflux.top"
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

func buildPaperReviewURL(paperCode string) string {
	code := strings.ToUpper(strings.TrimSpace(paperCode))
	if code == "" {
		return ""
	}
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("BIGO_WEB_PUBLIC_URL")), "/")
	if baseURL == "" {
		baseURL = defaultBigoWebPublicURL
	}
	return baseURL + "/#/paper/scan?code=" + url.QueryEscape(code)
}

func buildPaperReviewQRPNG(paperCode string) ([]byte, error) {
	reviewURL := buildPaperReviewURL(paperCode)
	if reviewURL == "" {
		return nil, nil
	}
	encoded, err := qr.Encode(reviewURL, qr.M, qr.Auto)
	if err != nil {
		return nil, fmt.Errorf("生成试卷二维码失败: %w", err)
	}
	coreSize := paperQRPixelSize - paperQRQuietZone*2
	scaled, err := barcode.Scale(encoded, coreSize, coreSize)
	if err != nil {
		return nil, fmt.Errorf("缩放试卷二维码失败: %w", err)
	}
	canvas := image.NewRGBA(image.Rect(0, 0, paperQRPixelSize, paperQRPixelSize))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(
		canvas,
		image.Rect(paperQRQuietZone, paperQRQuietZone, paperQRPixelSize-paperQRQuietZone, paperQRPixelSize-paperQRQuietZone),
		scaled,
		scaled.Bounds().Min,
		draw.Src,
	)
	var output bytes.Buffer
	if err := png.Encode(&output, canvas); err != nil {
		return nil, fmt.Errorf("编码试卷二维码失败: %w", err)
	}
	return output.Bytes(), nil
}

func buildPaperReviewQRDataURI(paperCode string) (string, error) {
	data, err := buildPaperReviewQRPNG(paperCode)
	if err != nil || len(data) == 0 {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}
