package service

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	pathpkg "path"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	DefaultLearningDriveQuotaBytes   int64 = 1 << 30
	DefaultMaxLearningDriveFileBytes int64 = 500 << 20
)

type DriveService struct{}

var DefaultDriveService = &DriveService{}

func (s *DriveService) List(userID int64) (*dto.LearningDriveVO, error) {
	user, err := learningDriveUser(userID)
	if err != nil {
		return nil, err
	}
	var files []model.LearningDriveFile
	if err := repository.DB.Where("user_id = ?", userID).Order("created_at desc, id desc").Find(&files).Error; err != nil {
		return nil, err
	}
	result := &dto.LearningDriveVO{
		Files:        make([]dto.LearningDriveFileVO, 0, len(files)),
		QuotaBytes:   DefaultDriveSettingsService.UserQuotaBytes(),
		MaxFileBytes: DefaultDriveSettingsService.MaxFileBytes(),
		Unlimited:    user.Account == "admin",
	}
	for _, file := range files {
		result.UsedBytes += file.SizeBytes
		result.Files = append(result.Files, learningDriveFileVO(file))
	}
	return result, nil
}

func (s *DriveService) Upload(userID int64, header *multipart.FileHeader) (*dto.LearningDriveFileVO, error) {
	if header == nil {
		return nil, errors.New("请选择要上传的文件")
	}
	filename, err := normalizeLearningDriveFilename(header.Filename)
	if err != nil {
		return nil, err
	}
	user, err := learningDriveUser(userID)
	if err != nil {
		return nil, err
	}
	maxFileBytes := DefaultDriveSettingsService.MaxFileBytes()
	if header.Size > maxFileBytes {
		return nil, errors.New("单个文件不能超过当前系统上限")
	}
	if user.Account != "admin" {
		used, err := learningDriveUsedBytes(repository.DB, userID)
		if err != nil {
			return nil, err
		}
		if used+header.Size > DefaultDriveSettingsService.UserQuotaBytes() {
			return nil, errors.New("云盘空间不足，已超过普通用户容量")
		}
	}

	opened, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	sample := make([]byte, 512)
	sampleSize, readErr := io.ReadFull(opened, sample)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return nil, readErr
	}
	if sampleSize == 0 || header.Size <= 0 {
		return nil, errors.New("不能上传空文件")
	}
	if _, err := opened.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	contentType := resolveLearningDriveContentType(header, sample[:sampleSize])
	objectKey, err := DefaultStorageService.UploadPrivateFile(
		userID,
		filename,
		contentType,
		opened,
		header.Size,
	)
	if err != nil {
		return nil, err
	}

	file := model.LearningDriveFile{
		UserID:       userID,
		OriginalName: filename,
		ObjectKey:    objectKey,
		ContentType:  contentType,
		SizeBytes:    header.Size,
	}
	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		var lockedUser model.UserAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedUser, userID).Error; err != nil {
			return err
		}
		if lockedUser.Account != "admin" {
			used, err := learningDriveUsedBytes(tx, userID)
			if err != nil {
				return err
			}
			if used+file.SizeBytes > DefaultDriveSettingsService.UserQuotaBytes() {
				return errors.New("云盘空间不足，已超过普通用户容量")
			}
		}
		return tx.Create(&file).Error
	})
	if err != nil {
		_ = DefaultStorageService.DeletePrivateFile(objectKey)
		return nil, err
	}
	result := learningDriveFileVO(file)
	return &result, nil
}

func (s *DriveService) OpenDownload(userID, fileID int64) (*model.LearningDriveFile, io.ReadCloser, error) {
	file, err := s.ownedFile(userID, fileID)
	if err != nil {
		return nil, nil, err
	}
	body, err := DefaultStorageService.OpenPrivateFile(file.ObjectKey)
	if err != nil {
		return nil, nil, err
	}
	return file, body, nil
}

func (s *DriveService) Delete(userID, fileID int64) error {
	file, err := s.ownedFile(userID, fileID)
	if err != nil {
		return err
	}
	if err := DefaultStorageService.DeletePrivateFile(file.ObjectKey); err != nil {
		return err
	}
	return repository.DB.Delete(file).Error
}

func (s *DriveService) ownedFile(userID, fileID int64) (*model.LearningDriveFile, error) {
	var file model.LearningDriveFile
	if err := repository.DB.Where("id = ? AND user_id = ?", fileID, userID).First(&file).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文件不存在")
		}
		return nil, err
	}
	return &file, nil
}

func learningDriveUser(userID int64) (*model.UserAccount, error) {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func learningDriveUsedBytes(db *gorm.DB, userID int64) (int64, error) {
	var used int64
	err := db.Model(&model.LearningDriveFile{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(size_bytes), 0)").
		Scan(&used).Error
	return used, err
}

func normalizeLearningDriveFilename(value string) (string, error) {
	filename := strings.TrimSpace(pathpkg.Base(strings.ReplaceAll(value, `\`, "/")))
	if filename == "" || filename == "." {
		return "", errors.New("文件名无效")
	}
	if utf8.RuneCountInString(filename) > 255 {
		runes := []rune(filename)
		filename = string(runes[:255])
	}
	return filename, nil
}

func resolveLearningDriveContentType(header *multipart.FileHeader, data []byte) string {
	contentType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = mime.TypeByExtension(strings.ToLower(filepath.Ext(header.Filename)))
	}
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	if semicolon := strings.Index(contentType, ";"); semicolon >= 0 {
		contentType = contentType[:semicolon]
	}
	if len(contentType) > 128 {
		return "application/octet-stream"
	}
	return contentType
}

func learningDriveFileVO(file model.LearningDriveFile) dto.LearningDriveFileVO {
	createdAt := file.CreatedAt.In(time.Local).Format("2006-01-02 15:04:05")
	return dto.LearningDriveFileVO{
		ID:           file.ID,
		OriginalName: file.OriginalName,
		ContentType:  file.ContentType,
		SizeBytes:    file.SizeBytes,
		CreatedAt:    createdAt,
	}
}
