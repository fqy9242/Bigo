package service

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"math"
	"path/filepath"
	"strings"
)

const (
	maxEnhancedPaperDimension = 2400
	maxEnhancedPaperPixels    = 40_000_000
)

func buildPaperAnswerImageParts(name, mime string, data []byte) (aiImportFilePart, aiImportFilePart) {
	original := aiImportFilePart{
		Name:    name,
		Kind:    "paper-answer-original",
		MIME:    mime,
		DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data),
	}
	baseName := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	if strings.TrimSpace(baseName) == "" {
		baseName = "answer-page"
	}
	enhancedData, ok := enhancePaperAnswerImage(data)
	if !ok {
		return original, aiImportFilePart{
			Name: baseName + "-scan-unavailable",
			Kind: "paper-answer-enhanced-unavailable",
			Text: "该页未能生成扫描增强图，请使用同页原图识别。",
		}
	}
	enhanced := aiImportFilePart{
		Name:    baseName + "-scan.jpg",
		Kind:    "paper-answer-enhanced",
		MIME:    "image/jpeg",
		DataURL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(enhancedData),
	}
	return original, enhanced
}

func enhancePaperAnswerImage(data []byte) ([]byte, bool) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil, false
	}
	if int64(config.Width)*int64(config.Height) > maxEnhancedPaperPixels {
		return nil, false
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	oriented := applyPaperImageOrientation(decoded, readJPEGEXIFOrientation(data))
	gray, width, height := resizePaperImageToGray(oriented, maxEnhancedPaperDimension)
	if width == 0 || height == 0 {
		return nil, false
	}
	enhancedPixels := enhancePaperGray(gray, width, height)
	enhanced := image.NewGray(image.Rect(0, 0, width, height))
	copy(enhanced.Pix, enhancedPixels)
	var output bytes.Buffer
	if err := jpeg.Encode(&output, enhanced, &jpeg.Options{Quality: 90}); err != nil {
		return nil, false
	}
	return output.Bytes(), true
}

func resizePaperImageToGray(source image.Image, maxDimension int) ([]uint8, int, int) {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, 0, 0
	}
	sourceGray := make([]uint8, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			sourceGray[y*width+x] = paperLuminance(source.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	if maxDimension <= 0 || (width <= maxDimension && height <= maxDimension) {
		return sourceGray, width, height
	}
	scale := math.Min(float64(maxDimension)/float64(width), float64(maxDimension)/float64(height))
	targetWidth := maxPaperInt(1, int(math.Round(float64(width)*scale)))
	targetHeight := maxPaperInt(1, int(math.Round(float64(height)*scale)))
	target := make([]uint8, targetWidth*targetHeight)
	for y := 0; y < targetHeight; y++ {
		sourceY := (float64(y)+0.5)*float64(height)/float64(targetHeight) - 0.5
		y0, fy := interpolationCoordinate(sourceY, height)
		y1 := minInt(y0+1, height-1)
		for x := 0; x < targetWidth; x++ {
			sourceX := (float64(x)+0.5)*float64(width)/float64(targetWidth) - 0.5
			x0, fx := interpolationCoordinate(sourceX, width)
			x1 := minInt(x0+1, width-1)
			top := float64(sourceGray[y0*width+x0])*(1-fx) + float64(sourceGray[y0*width+x1])*fx
			bottom := float64(sourceGray[y1*width+x0])*(1-fx) + float64(sourceGray[y1*width+x1])*fx
			target[y*targetWidth+x] = uint8(math.Round(top*(1-fy) + bottom*fy))
		}
	}
	return target, targetWidth, targetHeight
}

func interpolationCoordinate(value float64, size int) (int, float64) {
	if value <= 0 {
		return 0, 0
	}
	base := int(math.Floor(value))
	if base >= size-1 {
		return size - 1, 0
	}
	return base, value - float64(base)
}

func paperLuminance(value color.Color) uint8 {
	r, g, b, a := value.RGBA()
	if a < 0xffff {
		r += 0xffff - a
		g += 0xffff - a
		b += 0xffff - a
	}
	luminance := (uint64(r)*19595 + uint64(g)*38470 + uint64(b)*7471 + (1 << 23)) >> 24
	if luminance > 255 {
		return 255
	}
	return uint8(luminance)
}

func enhancePaperGray(source []uint8, width, height int) []uint8 {
	if len(source) != width*height || width == 0 || height == 0 {
		return source
	}
	radius := maxPaperInt(12, minInt(width, height)/60)
	integral := buildGrayIntegral(source, width, height)
	corrected := make([]uint8, len(source))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			background := boxAverage(integral, width, height, x, y, radius)
			if background < 32 {
				background = 32
			}
			index := y*width + x
			normalized := clampByte(int(source[index]) * 245 / background)
			corrected[index] = uint8((normalized*9 + int(source[index])) / 10)
		}
	}

	result := make([]uint8, len(corrected))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			neighborAverage := localGrayAverage(corrected, width, height, x, y)
			sharpened := int(corrected[index]) + (int(corrected[index])-neighborAverage)*3/5
			result[index] = uint8(clampByte(sharpened))
		}
	}
	return result
}

func buildGrayIntegral(source []uint8, width, height int) []uint64 {
	stride := width + 1
	integral := make([]uint64, stride*(height+1))
	for y := 0; y < height; y++ {
		var row uint64
		for x := 0; x < width; x++ {
			row += uint64(source[y*width+x])
			integral[(y+1)*stride+x+1] = integral[y*stride+x+1] + row
		}
	}
	return integral
}

func boxAverage(integral []uint64, width, height, x, y, radius int) int {
	x0, x1 := maxPaperInt(0, x-radius), minInt(width, x+radius+1)
	y0, y1 := maxPaperInt(0, y-radius), minInt(height, y+radius+1)
	stride := width + 1
	sum := integral[y1*stride+x1] - integral[y0*stride+x1] - integral[y1*stride+x0] + integral[y0*stride+x0]
	area := (x1 - x0) * (y1 - y0)
	if area == 0 {
		return 255
	}
	return int(sum / uint64(area))
}

func localGrayAverage(source []uint8, width, height, x, y int) int {
	var sum, count int
	for offsetY := -1; offsetY <= 1; offsetY++ {
		py := y + offsetY
		if py < 0 || py >= height {
			continue
		}
		for offsetX := -1; offsetX <= 1; offsetX++ {
			px := x + offsetX
			if px < 0 || px >= width {
				continue
			}
			sum += int(source[py*width+px])
			count++
		}
	}
	return sum / maxPaperInt(1, count)
}

func maxPaperInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampByte(value int) int {
	if value < 0 {
		return 0
	}
	if value > 255 {
		return 255
	}
	return value
}

func readJPEGEXIFOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return 1
	}
	for offset := 2; offset+4 <= len(data); {
		if data[offset] != 0xff {
			break
		}
		marker := data[offset+1]
		offset += 2
		if marker == 0xd9 || marker == 0xda {
			break
		}
		if offset+2 > len(data) {
			break
		}
		length := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if length < 2 || offset+length > len(data) {
			break
		}
		segment := data[offset+2 : offset+length]
		if marker == 0xe1 && len(segment) >= 14 && bytes.Equal(segment[:6], []byte("Exif\x00\x00")) {
			if orientation := readTIFFOrientation(segment[6:]); orientation >= 1 && orientation <= 8 {
				return orientation
			}
		}
		offset += length
	}
	return 1
}

func readTIFFOrientation(data []byte) int {
	if len(data) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	if order.Uint16(data[2:4]) != 42 {
		return 1
	}
	ifdOffset := int(order.Uint32(data[4:8]))
	if ifdOffset < 0 || ifdOffset+2 > len(data) {
		return 1
	}
	entryCount := int(order.Uint16(data[ifdOffset : ifdOffset+2]))
	for index := 0; index < entryCount; index++ {
		offset := ifdOffset + 2 + index*12
		if offset+12 > len(data) {
			break
		}
		if order.Uint16(data[offset:offset+2]) != 0x0112 {
			continue
		}
		if order.Uint16(data[offset+2:offset+4]) != 3 || order.Uint32(data[offset+4:offset+8]) != 1 {
			return 1
		}
		return int(order.Uint16(data[offset+8 : offset+10]))
	}
	return 1
}

func applyPaperImageOrientation(source image.Image, orientation int) image.Image {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if orientation < 2 || orientation > 8 || width == 0 || height == 0 {
		return source
	}
	targetWidth, targetHeight := width, height
	if orientation >= 5 {
		targetWidth, targetHeight = height, width
	}
	target := image.NewNRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var targetX, targetY int
			switch orientation {
			case 2:
				targetX, targetY = width-1-x, y
			case 3:
				targetX, targetY = width-1-x, height-1-y
			case 4:
				targetX, targetY = x, height-1-y
			case 5:
				targetX, targetY = y, x
			case 6:
				targetX, targetY = height-1-y, x
			case 7:
				targetX, targetY = height-1-y, width-1-x
			case 8:
				targetX, targetY = y, width-1-x
			}
			target.Set(targetX, targetY, source.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return target
}
