package service

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/md5" // QQ's upload API requires these content checksums.
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const qqAPIBase = "https://api.bot.qq.com"

var errQQUnknown = errors.New("QQ 发送未确认")
var qqID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var qqApp = regexp.MustCompile(`^[0-9]{1,32}$`)
var qqChallenge = regexp.MustCompile(`^[a-zA-Z0-9._~+/=-]{1,256}$`)

type qqClient struct {
	app, secret string
	http        *http.Client
	mu          sync.Mutex
	token       string
	validUntil  time.Time
}

func newQQClient(app, secret string) *qqClient {
	return &qqClient{app: app, secret: secret, http: &http.Client{
		Timeout:       35 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (q *qqClient) key() ed25519.PrivateKey {
	seed := q.secret
	if seed == "" {
		return nil
	}
	for len(seed) < ed25519.SeedSize {
		seed += seed
	}
	return ed25519.NewKeyFromSeed([]byte(seed[:ed25519.SeedSize]))
}

func qqFresh(timestamp string, now time.Time) bool {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	return err == nil && ts >= now.Unix()-300 && ts <= now.Unix()+300
}

func (q *qqClient) verify(body []byte, headers http.Header, now time.Time) bool {
	stamp := headers.Get("X-Signature-Timestamp")
	sig, err := hex.DecodeString(headers.Get("X-Signature-Ed25519"))
	if q.secret == "" || !qqFresh(stamp, now) || err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(q.key().Public().(ed25519.PublicKey), append([]byte(stamp), body...), sig)
}

func (q *qqClient) accessToken(ctx context.Context) (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.token != "" && time.Now().Before(q.validUntil) {
		return q.token, nil
	}
	var result struct {
		Token   string      `json:"access_token"`
		Expires json.Number `json:"expires_in"`
	}
	if err := q.post(ctx, "/app/getAppAccessToken", "", map[string]string{"appId": q.app, "clientSecret": q.secret}, &result); err != nil {
		return "", err
	}
	ttl, err := result.Expires.Int64()
	if err != nil || ttl <= 0 || result.Token == "" {
		return "", errors.New("QQ 凭据返回异常")
	}
	q.token = result.Token
	q.validUntil = time.Now().Add(time.Duration(min(ttl, 7200)-60) * time.Second)
	return q.token, nil
}

// Never include upstream bodies, credentials, signed URLs or user content in errors.
func (q *qqClient) post(ctx context.Context, path, token string, payload, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return errors.New("QQ 请求参数异常")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, qqAPIBase+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("QQ 地址异常")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "QQBot "+token)
	}
	res, err := q.http.Do(req)
	if err != nil {
		if strings.HasSuffix(path, "/messages") {
			return errQQUnknown
		}
		return errors.New("QQ 网络请求未确认")
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	var meta struct {
		Code    int `json:"code"`
		ErrCode int `json:"err_code"`
	}
	if err != nil || json.Unmarshal(data, &meta) != nil {
		if strings.HasSuffix(path, "/messages") {
			return errQQUnknown
		}
		return fmt.Errorf("QQ 响应异常（HTTP %d）", res.StatusCode)
	}
	if meta.Code == 0 {
		meta.Code = meta.ErrCode
	}
	if meta.Code != 0 {
		return fmt.Errorf("QQ 接口错误 %d", meta.Code)
	}
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("QQ HTTP %d", res.StatusCode)
	}
	if result != nil && json.Unmarshal(data, result) != nil {
		return errors.New("QQ 返回格式异常")
	}
	return nil
}

func (q *qqClient) request(ctx context.Context, peer, action string, body, result any) error {
	if !qqID.MatchString(peer) {
		return errors.New("QQ 联系人无效")
	}
	token, err := q.accessToken(ctx)
	if err != nil {
		return err
	}
	return q.post(ctx, "/v2/users/"+peer+"/"+action, token, body, result)
}

func (q *qqClient) message(ctx context.Context, peer, replyID string, seq int, body map[string]any) error {
	if replyID != "" {
		body["msg_id"] = replyID
		body["msg_seq"] = seq
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := q.request(ctx, peer, "messages", body, &result); err != nil {
		return err
	}
	if result.ID == "" {
		return errQQUnknown
	}
	return nil
}

func (q *qqClient) text(ctx context.Context, peer, replyID string, seq int, text string) error {
	return q.message(ctx, peer, replyID, seq, map[string]any{"msg_type": 0, "content": truncateWrongBookRunes(text, 1200)})
}

func (q *qqClient) pdf(ctx context.Context, peer, replyID string, seq int, name string, data []byte) error {
	if !bytes.HasPrefix(data, []byte("%PDF-")) || len(data) > 200*1000*1000 {
		return errors.New("复习卷文件格式或大小异常")
	}
	payload := map[string]any{"file_type": 4, "file_name": name, "srv_send_msg": false}
	if len(data) < 4_900_000 {
		payload["file_data"] = base64.StdEncoding.EncodeToString(data)
	} else {
		uploadID, err := q.uploadParts(ctx, peer, name, data)
		if err != nil {
			return err
		}
		payload["upload_id"] = uploadID
	}
	var result struct {
		FileInfo string `json:"file_info"`
	}
	if err := q.request(ctx, peer, "files", payload, &result); err != nil {
		return err
	}
	if result.FileInfo == "" {
		return errors.New("QQ 未返回文件凭证")
	}
	return q.message(ctx, peer, replyID, seq, map[string]any{"msg_type": 7, "media": map[string]string{"file_info": result.FileInfo}})
}

func (q *qqClient) uploadParts(ctx context.Context, peer, name string, data []byte) (string, error) {
	var prep struct {
		ID    string      `json:"upload_id"`
		Block json.Number `json:"block_size"`
		Parts []struct {
			Index int    `json:"index"`
			URL   string `json:"presigned_url"`
		} `json:"parts"`
	}
	req := map[string]any{"file_name": name, "file_type": 4, "file_size": strconv.Itoa(len(data)),
		"md5": fmt.Sprintf("%x", md5.Sum(data)), "sha1": fmt.Sprintf("%x", sha1.Sum(data)),
		"md5_10m": fmt.Sprintf("%x", md5.Sum(data[:min(len(data), 10002432)]))}
	if err := q.request(ctx, peer, "upload_prepare", req, &prep); err != nil {
		return "", err
	}
	n, err := strconv.Atoi(prep.Block.String())
	if err != nil || n <= 0 || n > 200*1024*1024 || prep.ID == "" || len(prep.Parts) != (len(data)+n-1)/n || len(prep.Parts) > 256 {
		return "", errors.New("QQ 分片参数异常")
	}
	for i, p := range prep.Parts {
		if p.Index != i {
			return "", errors.New("QQ 分片顺序异常")
		}
		u, err := qqMediaURL(p.URL, true)
		if err != nil {
			return "", err
		}
		part := data[i*n : min(len(data), (i+1)*n)]
		put, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(part))
		if err != nil {
			return "", errors.New("QQ 分片地址异常")
		}
		res, err := q.http.Do(put)
		if err != nil {
			return "", errors.New("QQ 分片上传失败")
		}
		res.Body.Close()
		if res.StatusCode/100 != 2 {
			return "", fmt.Errorf("QQ 分片上传 HTTP %d", res.StatusCode)
		}
		finish := map[string]any{"upload_id": prep.ID, "part_index": i, "block_size": strconv.Itoa(len(part)), "md5": fmt.Sprintf("%x", md5.Sum(part))}
		if err := q.request(ctx, peer, "upload_part_finish", finish, nil); err != nil {
			return "", err
		}
	}
	return prep.ID, nil
}

type qqAttachment struct {
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

// Do not fetch arbitrary URLs in message text or follow media redirects.
func qqMediaURL(raw string, upload bool) (*url.URL, error) {
	bad := errors.New("QQ 媒体地址无效")
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Port() != "" || u.Fragment != "" || u.Host == "" || u.Scheme != "https" {
		return nil, bad
	}
	host := strings.ToLower(u.Hostname())
	if upload {
		if strings.HasSuffix(host, ".myqcloud.com") || strings.HasSuffix(host, ".qcloud.com") || strings.HasSuffix(host, ".qq.com") || strings.HasSuffix(host, ".qq.com.cn") {
			return u, nil
		}
	} else if host == "multimedia.nt.qq.com" || host == "multimedia.nt.qq.com.cn" || host == "gchat.qpic.cn" || host == "c2cpicdw.qpic.cn" || strings.HasSuffix(host, ".qpic.cn") || host == "gchatpic_new.qq.com" {
		return u, nil
	}
	return nil, bad
}

func (q *qqClient) images(ctx context.Context, attachments []qqAttachment) ([]aiImportFilePart, error) {
	if len(attachments) > 6 {
		return nil, errors.New("每次最多发送 6 张题图")
	}
	var parts []aiImportFilePart
	for i, a := range attachments {
		if a.Size > maxAIImportFileSize {
			return nil, errors.New("单张题图请控制在 8 MB 以内")
		}
		if a.ContentType != "" && !strings.HasPrefix(strings.ToLower(a.ContentType), "image/") {
			return nil, errors.New("请直接发送题目图片，不要以文件形式发送")
		}
		u, err := qqMediaURL(a.URL, false)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, errors.New("题图地址异常")
		}
		if u.Hostname() == "multimedia.nt.qq.com" || u.Hostname() == "multimedia.nt.qq.com.cn" {
			token, err := q.accessToken(ctx)
			if err != nil {
				return nil, err
			}
			req.Header.Set("Authorization", "QQBot "+token)
		}
		res, err := q.http.Do(req)
		if err != nil {
			return nil, errors.New("题图下载失败，请重新发送")
		}
		buf, err := io.ReadAll(io.LimitReader(res.Body, maxAIImportFileSize+1))
		res.Body.Close()
		if res.StatusCode != 200 || err != nil || len(buf) > maxAIImportFileSize {
			return nil, errors.New("题图已失效或超过 8 MB，请重新发送")
		}
		part, err := botImagePart(buf, i)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return parts, nil
}

func botImagePart(buf []byte, i int) (aiImportFilePart, error) {
	if len(buf) == 0 || len(buf) > maxAIImportFileSize {
		return aiImportFilePart{}, errors.New("请发送 8 MB 以内的题图")
	}
	mime := http.DetectContentType(buf)
	ext, err := imageExtension(mime)
	if err != nil {
		return aiImportFilePart{}, errors.New("请发送 JPG、PNG、GIF 或 WebP 题图")
	}
	if mime != "image/webp" {
		info, _, err := image.DecodeConfig(bytes.NewReader(buf))
		if err != nil || info.Width <= 0 || info.Height <= 0 || int64(info.Width)*int64(info.Height) > 24_000_000 {
			return aiImportFilePart{}, errors.New("图片损坏或分辨率过大，请裁剪后重发")
		}
	}
	return aiImportFilePart{Name: fmt.Sprintf("question-%d%s", i+1, ext), Kind: "question", MIME: mime, Data: buf, DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(buf)}, nil
}
