package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

func studyImageExportURL(raw string, userID int64) (string, error) {
	storage := DefaultStorageService
	if err := storage.validateOSSConfig(); err != nil {
		return "", errors.New("图片存储尚未配置")
	}
	base, err := url.Parse(storage.objectURL(""))
	if err != nil {
		return "", err
	}
	target, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("图片地址无效")
	}
	prefix := strings.Trim(storage.oss.Prefix, "/")
	if prefix == "" {
		prefix = "bigo/questions"
	}
	allowed := "/" + strings.Trim(path.Clean(path.Join(base.Path, prefix)), "/") + "/"
	if target.User != nil || target.Scheme != base.Scheme || !strings.EqualFold(target.Host, base.Host) || !strings.HasPrefix(path.Clean(target.Path), allowed) || !strings.HasPrefix(path.Base(target.Path), fmt.Sprintf("%d-", userID)) {
		return "", errors.New("只能导出当前账号上传到已配置存储的图片")
	}
	return target.String(), nil
}

func (s *StudyPlanService) Image(ctx context.Context, userID, planID int64, nodeID string) ([]byte, string, error) {
	plan, err := s.Get(userID, planID)
	if err != nil {
		return nil, "", err
	}
	raw := ""
	for _, node := range plan.Document.Nodes {
		if node.ID == nodeID && node.Image != nil {
			raw = node.Image.URL
			break
		}
	}
	if raw == "" {
		return nil, "", errors.New("该主题没有图片")
	}
	return readOwnedStudyImage(ctx, userID, raw)
}

// Only read files stored under the signed-in user's configured image prefix.
func readOwnedStudyImage(ctx context.Context, userID int64, raw string) ([]byte, string, error) {
	target, err := studyImageExportURL(raw, userID)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, "", err
	}
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("图片跳转次数过多")
		}
		_, err := studyImageExportURL(req.URL.String(), userID)
		return err
	}}
	response, err := client.Do(req)
	if err != nil {
		return nil, "", errors.New("图片读取失败，请稍后重试")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, "", errors.New("图片读取失败")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxUploadImageSize+1))
	if err != nil || len(data) == 0 || len(data) > maxUploadImageSize {
		return nil, "", errors.New("图片为空或超过10MB")
	}
	contentType := http.DetectContentType(data)
	if _, err := imageExtension(contentType); err != nil {
		return nil, "", errors.New("导出图片格式不受支持")
	}
	return data, contentType, nil
}
