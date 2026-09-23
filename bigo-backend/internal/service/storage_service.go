package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model/dto"
)

const maxUploadImageSize = 10 << 20

type StorageService struct {
	oss config.OSSConfig
}

var DefaultStorageService = &StorageService{}

func InitStorageService(cfg config.StorageConfig) {
	DefaultStorageService = &StorageService{
		oss: cfg.OSS,
	}
}

func (s *StorageService) UploadImage(userID int64, header *multipart.FileHeader) (*dto.UploadImageVO, error) {
	if header == nil {
		return nil, errors.New("请上传图片")
	}
	if err := s.validateOSSConfig(); err != nil {
		return nil, err
	}

	file, err := header.Open()
	if err != nil {
		return nil, err
	}

	data, readErr := io.ReadAll(io.LimitReader(file, maxUploadImageSize+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if len(data) == 0 {
		return nil, errors.New("上传图片为空")
	}
	if len(data) > maxUploadImageSize {
		return nil, errors.New("图片不能超过 10MB")
	}

	contentType := resolveImageContentType(header, data)
	return s.UploadImageData(userID, header.Filename, contentType, data)
}

func (s *StorageService) UploadImageData(
	userID int64,
	filename string,
	contentType string,
	data []byte,
) (*dto.UploadImageVO, error) {
	if err := s.validateOSSConfig(); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("上传图片为空")
	}
	if len(data) > maxUploadImageSize {
		return nil, errors.New("图片不能超过 10MB")
	}
	contentType = strings.TrimSpace(contentType)
	if !strings.HasPrefix(contentType, "image/") {
		contentType = http.DetectContentType(data)
	}
	ext, err := imageExtension(contentType)
	if err != nil {
		return nil, err
	}

	objectKey := s.buildObjectKey(userID, ext)
	if err := s.putOSSObject(objectKey, contentType, data); err != nil {
		return nil, err
	}

	return &dto.UploadImageVO{
		URL:      s.objectURL(objectKey),
		Key:      objectKey,
		Filename: filename,
	}, nil
}

func (s *StorageService) validateOSSConfig() error {
	if strings.TrimSpace(s.oss.Endpoint) == "" ||
		strings.TrimSpace(s.oss.Bucket) == "" ||
		strings.TrimSpace(s.oss.AccessKeyID) == "" ||
		strings.TrimSpace(s.oss.AccessKeySecret) == "" {
		return errors.New("阿里云 OSS 未配置，请设置 endpoint、bucket、access_key_id、access_key_secret")
	}
	return nil
}

func (s *StorageService) buildObjectKey(userID int64, ext string) string {
	prefix := strings.Trim(strings.TrimSpace(s.oss.Prefix), "/")
	if prefix == "" {
		prefix = "bigo/questions"
	}

	datePath := time.Now().Format("2006/01/02")
	filename := fmt.Sprintf("%d-%s%s", userID, uuid.NewString(), ext)
	return path.Join(prefix, datePath, filename)
}

func (s *StorageService) putOSSObject(objectKey string, contentType string, data []byte) error {
	return s.putOSSObjectWithACL(objectKey, contentType, data, s.oss.ACL)
}

func (s *StorageService) putOSSObjectWithACL(objectKey string, contentType string, data []byte, acl string) error {
	return s.putOSSObjectStreamWithACL(
		objectKey,
		contentType,
		bytes.NewReader(data),
		int64(len(data)),
		acl,
		5*time.Minute,
	)
}

func (s *StorageService) putOSSObjectStreamWithACL(
	objectKey string,
	contentType string,
	reader io.Reader,
	contentLength int64,
	acl string,
	timeout time.Duration,
) error {
	endpoint := normalizeOSSEndpoint(s.oss.Endpoint)
	scheme := "https"
	if !s.oss.UseSSL {
		scheme = "http"
	}

	uploadURL := fmt.Sprintf("%s://%s.%s/%s", scheme, s.oss.Bucket, endpoint, objectKey)
	req, err := http.NewRequest(http.MethodPut, uploadURL, reader)
	if err != nil {
		return err
	}
	req.ContentLength = contentLength

	date := time.Now().UTC().Format(http.TimeFormat)
	req.Header.Set("Date", date)
	req.Header.Set("Content-Type", contentType)
	if token := strings.TrimSpace(s.oss.SecurityToken); token != "" {
		req.Header.Set("x-oss-security-token", token)
	}
	if acl = strings.TrimSpace(acl); acl != "" {
		req.Header.Set("x-oss-object-acl", acl)
	}

	auth := s.buildOSSAuthorization(http.MethodPut, contentType, date, objectKey, req.Header)
	req.Header.Set("Authorization", auth)

	client := &http.Client{Timeout: timeout}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	return fmt.Errorf("OSS 上传失败: HTTP %d %s", res.StatusCode, strings.TrimSpace(string(body)))
}

func (s *StorageService) UploadPrivateFile(
	userID int64,
	filename string,
	contentType string,
	reader io.Reader,
	contentLength int64,
) (string, error) {
	return s.uploadPrivateFileAt("bigo/drive", userID, filename, contentType, reader, contentLength)
}

func (s *StorageService) UploadPrivatePaperGradeImage(
	userID int64,
	filename string,
	contentType string,
	reader io.Reader,
	contentLength int64,
) (string, error) {
	return s.uploadPrivateFileAt("bigo/paper-grades", userID, filename, contentType, reader, contentLength)
}

func (s *StorageService) UploadPrivateSystemBackup(
	filename string,
	contentType string,
	reader io.Reader,
	contentLength int64,
) (string, error) {
	return s.uploadPrivateFileAt("bigo/system-backups", 0, filename, contentType, reader, contentLength)
}

func (s *StorageService) uploadPrivateFileAt(
	prefix string,
	userID int64,
	filename string,
	contentType string,
	reader io.Reader,
	contentLength int64,
) (string, error) {
	if err := s.validateOSSConfig(); err != nil {
		return "", err
	}
	ext := strings.ToLower(path.Ext(filename))
	if len(ext) > 12 || strings.ContainsAny(ext, `/\\`) {
		ext = ""
	}
	objectKey := path.Join(
		strings.Trim(prefix, "/"),
		strconv.FormatInt(userID, 10),
		time.Now().Format("2006/01/02"),
		uuid.NewString()+ext,
	)
	if err := s.putOSSObjectStreamWithACL(
		objectKey,
		contentType,
		reader,
		contentLength,
		"private",
		30*time.Minute,
	); err != nil {
		return "", err
	}
	return objectKey, nil
}

func (s *StorageService) OpenPrivateFile(objectKey string) (io.ReadCloser, error) {
	if err := s.validateOSSConfig(); err != nil {
		return nil, err
	}
	requestURL := s.directObjectURL(objectKey)
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	date := time.Now().UTC().Format(http.TimeFormat)
	req.Header.Set("Date", date)
	if token := strings.TrimSpace(s.oss.SecurityToken); token != "" {
		req.Header.Set("x-oss-security-token", token)
	}
	req.Header.Set("Authorization", s.buildOSSAuthorization(http.MethodGet, "", date, objectKey, req.Header))

	res, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return res.Body, nil
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	return nil, fmt.Errorf("OSS 下载失败: HTTP %d %s", res.StatusCode, strings.TrimSpace(string(body)))
}

func (s *StorageService) DeletePrivateFile(objectKey string) error {
	if err := s.validateOSSConfig(); err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodDelete, s.directObjectURL(objectKey), nil)
	if err != nil {
		return err
	}
	date := time.Now().UTC().Format(http.TimeFormat)
	req.Header.Set("Date", date)
	if token := strings.TrimSpace(s.oss.SecurityToken); token != "" {
		req.Header.Set("x-oss-security-token", token)
	}
	req.Header.Set("Authorization", s.buildOSSAuthorization(http.MethodDelete, "", date, objectKey, req.Header))
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	return fmt.Errorf("OSS 删除失败: HTTP %d %s", res.StatusCode, strings.TrimSpace(string(body)))
}

func (s *StorageService) directObjectURL(objectKey string) string {
	scheme := "https"
	if !s.oss.UseSSL {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s.%s/%s", scheme, s.oss.Bucket, normalizeOSSEndpoint(s.oss.Endpoint), objectKey)
}

func (s *StorageService) buildOSSAuthorization(method string, contentType string, date string, objectKey string, headers http.Header) string {
	canonicalHeaders := canonicalOSSHeaders(headers)
	resource := fmt.Sprintf("/%s/%s", s.oss.Bucket, objectKey)
	stringToSign := strings.Join([]string{
		method,
		"",
		contentType,
		date,
		canonicalHeaders + resource,
	}, "\n")

	mac := hmac.New(sha1.New, []byte(s.oss.AccessKeySecret))
	mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("OSS %s:%s", s.oss.AccessKeyID, signature)
}

func canonicalOSSHeaders(headers http.Header) string {
	keys := make([]string, 0)
	values := map[string]string{}
	for key, rawValues := range headers {
		lowerKey := strings.ToLower(strings.TrimSpace(key))
		if !strings.HasPrefix(lowerKey, "x-oss-") {
			continue
		}
		keys = append(keys, lowerKey)
		values[lowerKey] = strings.Join(rawValues, ",")
	}
	sort.Strings(keys)

	var builder strings.Builder
	for _, key := range keys {
		builder.WriteString(key)
		builder.WriteString(":")
		builder.WriteString(strings.TrimSpace(values[key]))
		builder.WriteString("\n")
	}
	return builder.String()
}

func (s *StorageService) objectURL(objectKey string) string {
	if publicURL := strings.TrimRight(strings.TrimSpace(s.oss.PublicURL), "/"); publicURL != "" {
		return publicURL + "/" + objectKey
	}

	scheme := "https"
	if !s.oss.UseSSL {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s.%s/%s", scheme, s.oss.Bucket, normalizeOSSEndpoint(s.oss.Endpoint), objectKey)
}

func normalizeOSSEndpoint(endpoint string) string {
	trimmed := strings.TrimSpace(endpoint)
	trimmed = strings.TrimPrefix(trimmed, "https://")
	trimmed = strings.TrimPrefix(trimmed, "http://")
	return strings.TrimRight(trimmed, "/")
}

func resolveImageContentType(header *multipart.FileHeader, data []byte) string {
	if contentType := strings.TrimSpace(header.Header.Get("Content-Type")); strings.HasPrefix(contentType, "image/") {
		return contentType
	}
	if byExt := mime.TypeByExtension(strings.ToLower(path.Ext(header.Filename))); strings.HasPrefix(byExt, "image/") {
		return byExt
	}
	return http.DetectContentType(data)
}

func imageExtension(contentType string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/jpeg", "image/jpg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	case "image/webp":
		return ".webp", nil
	case "image/gif":
		return ".gif", nil
	default:
		return "", errors.New("仅支持 jpg、png、webp、gif 图片")
	}
}
