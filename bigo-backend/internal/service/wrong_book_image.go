package service

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"path/filepath"
	"strings"

	"bigo-backend-go/internal/model/dto"
)

const (
	maxWrongBookQuestionImages = 4
	maxWrongBookPrintDimension = 3200
	minWrongBookCropUnits      = 30
)

func normalizeWrongBookImageRegions(
	regions []dto.AIQuestionImageRegionVO,
	imageCount int,
) []dto.AIQuestionImageRegionVO {
	if imageCount <= 0 {
		return nil
	}
	result := make([]dto.AIQuestionImageRegionVO, 0, minInt(len(regions), maxWrongBookQuestionImages))
	seen := make(map[dto.AIQuestionImageRegionVO]struct{})
	for _, region := range regions {
		if region.ImageIndex < 0 || region.ImageIndex >= imageCount {
			continue
		}
		x := maxPaperInt(0, minInt(region.X, 999))
		y := maxPaperInt(0, minInt(region.Y, 999))
		right := maxPaperInt(x, minInt(region.X+region.Width, 1000))
		bottom := maxPaperInt(y, minInt(region.Y+region.Height, 1000))
		if right-x < minWrongBookCropUnits || bottom-y < minWrongBookCropUnits {
			continue
		}
		normalized := dto.AIQuestionImageRegionVO{
			ImageIndex: region.ImageIndex,
			X:          x,
			Y:          y,
			Width:      right - x,
			Height:     bottom - y,
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
		if len(result) >= maxWrongBookQuestionImages {
			break
		}
	}
	return result
}

func wrongBookQuestionImageRegions(
	question dto.AIQuestionDraftVO,
	imageCount int,
) []dto.AIQuestionImageRegionVO {
	regions := normalizeWrongBookImageRegions(question.ImageRegions, imageCount)
	if len(regions) > 0 {
		return regions
	}
	result := make([]dto.AIQuestionImageRegionVO, 0, minInt(imageCount, maxWrongBookQuestionImages))
	for index := 0; index < imageCount && index < maxWrongBookQuestionImages; index++ {
		result = append(result, dto.AIQuestionImageRegionVO{
			ImageIndex: index,
			X:          0,
			Y:          0,
			Width:      1000,
			Height:     1000,
		})
	}
	return result
}

func buildWrongBookPrintImage(
	data []byte,
	region *dto.AIQuestionImageRegionVO,
) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil, errors.New("题图格式不受支持")
	}
	if int64(config.Width)*int64(config.Height) > maxEnhancedPaperPixels {
		return nil, errors.New("题图像素尺寸超过限制")
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("题图解码失败")
	}
	oriented := applyPaperImageOrientation(decoded, readJPEGEXIFOrientation(data))
	cropped := cropWrongBookQuestionImage(oriented, region)
	gray, width, height := resizePaperImageToGray(cropped, maxWrongBookPrintDimension)
	if width == 0 || height == 0 {
		return nil, errors.New("题图裁剪区域为空")
	}
	enhanced := image.NewGray(image.Rect(0, 0, width, height))
	copy(enhanced.Pix, enhancePaperGray(gray, width, height))
	var output bytes.Buffer
	if err := jpeg.Encode(&output, enhanced, &jpeg.Options{Quality: 94}); err != nil {
		return nil, errors.New("题图打印增强失败")
	}
	return output.Bytes(), nil
}

func cropWrongBookQuestionImage(source image.Image, region *dto.AIQuestionImageRegionVO) image.Image {
	bounds := source.Bounds()
	if region == nil || bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return source
	}
	x0 := bounds.Min.X + region.X*bounds.Dx()/1000
	y0 := bounds.Min.Y + region.Y*bounds.Dy()/1000
	x1 := bounds.Min.X + (region.X+region.Width)*bounds.Dx()/1000
	y1 := bounds.Min.Y + (region.Y+region.Height)*bounds.Dy()/1000
	x0 = maxPaperInt(bounds.Min.X, minInt(x0, bounds.Max.X-1))
	y0 = maxPaperInt(bounds.Min.Y, minInt(y0, bounds.Max.Y-1))
	x1 = maxPaperInt(x0+1, minInt(x1, bounds.Max.X))
	y1 = maxPaperInt(y0+1, minInt(y1, bounds.Max.Y))
	target := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	draw.Draw(target, target.Bounds(), source, image.Pt(x0, y0), draw.Src)
	return target
}

func (s *WrongBookService) prepareAIQuestionImageURLs(
	userID int64,
	question dto.AIQuestionDraftVO,
	imageParts []aiImportFilePart,
	originalURLs []string,
) ([]string, []string) {
	regions := wrongBookQuestionImageRegions(question, len(imageParts))
	urls := make([]string, 0, len(regions))
	warnings := make([]string, 0)
	for regionIndex, region := range regions {
		if region.ImageIndex >= len(imageParts) {
			continue
		}
		part := imageParts[region.ImageIndex]
		data := part.Data
		if len(data) == 0 && part.DataURL != "" {
			data, _ = decodePaperDataImage(part.DataURL)
		}
		printData, err := buildWrongBookPrintImage(data, &region)
		if err == nil {
			baseName := strings.TrimSuffix(filepath.Base(part.Name), filepath.Ext(part.Name))
			if baseName == "" {
				baseName = "question"
			}
			uploaded, uploadErr := DefaultStorageService.UploadImageData(
				userID,
				fmt.Sprintf("%s-print-%d.jpg", baseName, regionIndex+1),
				"image/jpeg",
				printData,
			)
			if uploadErr == nil {
				urls = append(urls, uploaded.URL)
				continue
			}
			err = uploadErr
		}
		if region.ImageIndex < len(originalURLs) {
			urls = append(urls, originalURLs[region.ImageIndex])
		}
		warnings = append(warnings, fmt.Sprintf("题图 %d 打印增强失败，已保留原图：%v", region.ImageIndex+1, err))
	}
	if len(urls) == 0 {
		urls = append(urls, originalURLs...)
	}
	return uniqueStrings(urls), warnings
}
