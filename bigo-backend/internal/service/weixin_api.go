package service

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Wire format: https://github.com/Tencent/openclaw-weixin/blob/main/docs/protocol.md
const wxBase = "https://ilinkai.weixin.qq.com"
const wxMedia = "https://novac2c.cdn.weixin.qq.com/c2c"
const wxChannelVersion = "3.1.0/bigo"

var errWXExpired = errors.New("微信连接已过期，请重新扫码")
var errWXService = errors.New("微信服务暂时不可用，请稍后重试")
var errWXImage = errors.New("题图下载失败，请发送清晰的原图（8 MB 以内）")

type wxClient struct{ http *http.Client }

func newWXClient() *wxClient {
	return &wxClient{http: &http.Client{Transport: wxTransport(), Timeout: 48 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func wxEndpoint(raw string, media bool) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" || u.Hostname() == "" {
		return "", errWXService
	}
	host := strings.ToLower(u.Hostname())
	if media {
		if strings.HasSuffix(host, ".cdn.weixin.qq.com") || strings.HasSuffix(host, ".cdn.wechat.com") {
			return u.String(), nil
		}
		return "", errWXImage
	}
	if (host == "ilinkai.weixin.qq.com" || strings.HasSuffix(host, ".ilinkai.weixin.qq.com") || strings.HasPrefix(host, "ilink") && strings.HasSuffix(host, ".weixin.qq.com")) && (u.Path == "" || u.Path == "/") && u.RawQuery == "" {
		return "https://" + host, nil
	}
	return "", errWXService
}

func (c *wxClient) call(ctx context.Context, base, path, token string, body map[string]any, out any) error {
	origin, err := wxEndpoint(base, false)
	if err != nil {
		return err
	}
	method := http.MethodGet
	var content []byte
	if body != nil {
		method = http.MethodPost
		if token != "" {
			body["base_info"] = map[string]string{"channel_version": wxChannelVersion, "bot_agent": "Bigo/1.0"}
		}
		content, err = json.Marshal(body)
		if err != nil {
			return errWXService
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, origin+"/ilink/bot/"+path, bytes.NewReader(content))
	if err != nil {
		return errWXService
	}
	req.Header.Set("iLink-App-Id", "bot")
	req.Header.Set("iLink-App-ClientVersion", strconv.Itoa(3<<16|1<<8))
	if body != nil {
		var uin [4]byte
		if _, err := rand.Read(uin[:]); err != nil {
			return errWXService
		}
		req.Header.Set("X-WECHAT-UIN", base64.StdEncoding.EncodeToString([]byte(fmt.Sprint(binary.BigEndian.Uint32(uin[:])))))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("AuthorizationType", "ilink_bot_token")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	res, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return context.DeadlineExceeded
		}
		return errWXService
	}
	defer res.Body.Close()
	if res.StatusCode == 401 && token != "" {
		return errWXExpired
	}
	if res.StatusCode != 200 {
		return errWXService
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	var meta struct {
		Ret  int `json:"ret"`
		Code int `json:"errcode"`
	}
	if err != nil || json.Unmarshal(raw, &meta) != nil {
		return errWXService
	}
	if meta.Ret == -14 || meta.Code == -14 {
		return errWXExpired
	}
	if meta.Ret != 0 || meta.Code != 0 {
		return errWXService
	}
	if out != nil && json.Unmarshal(raw, out) != nil {
		return errWXService
	}
	return nil
}

type wxImage struct {
	Key   string `json:"aeskey"`
	Media struct {
		Param   string `json:"encrypt_query_param"`
		FullURL string `json:"full_url"`
		Key     string `json:"aes_key"`
	} `json:"media"`
}
type wxMessage struct {
	ID       json.RawMessage `json:"message_id"`
	ClientID string          `json:"client_id"`
	From     string          `json:"from_user_id"`
	To       string          `json:"to_user_id"`
	Group    string          `json:"group_id"`
	Type     int             `json:"message_type"`
	State    int             `json:"message_state"`
	Created  int64           `json:"create_time_ms"`
	Context  string          `json:"context_token"`
	Items    []struct {
		Type int `json:"type"`
		Text struct {
			Value string `json:"text"`
		} `json:"text_item"`
		Image wxImage `json:"image_item"`
	} `json:"item_list"`
}
type wxBatch struct {
	Cursor   string      `json:"get_updates_buf"`
	Messages []wxMessage `json:"msgs"`
}

func (c *wxClient) reply(ctx context.Context, base, token string, msg wxMessage, text string) error {
	item := map[string]any{"type": 1, "text_item": map[string]string{"text": truncateWrongBookRunes(text, 1200)}}
	outgoing := map[string]any{"from_user_id": "", "to_user_id": msg.From, "client_id": uuid.NewString(), "message_type": 2, "message_state": 2, "item_list": []any{item}}
	if msg.Context != "" {
		outgoing["context_token"] = msg.Context
	}
	return c.call(ctx, base, "sendmessage", token, map[string]any{"msg": outgoing}, nil)
}

func (c *wxClient) image(ctx context.Context, img wxImage, index int) (aiImportFilePart, error) {
	var empty aiImportFilePart
	raw := img.Media.FullURL
	if raw == "" && img.Media.Param != "" {
		raw = wxMedia + "/download?encrypted_query_param=" + url.QueryEscape(img.Media.Param)
	}
	addr, err := wxEndpoint(raw, true)
	if err != nil {
		return empty, errWXImage
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return empty, errWXImage
	}
	// CDN requests never carry the bot credential.
	res, err := c.http.Do(req)
	if err != nil {
		return empty, errWXImage
	}
	defer res.Body.Close()
	buf, err := io.ReadAll(io.LimitReader(res.Body, maxAIImportFileSize+aes.BlockSize+1))
	if res.StatusCode != 200 || err != nil || len(buf) > maxAIImportFileSize+aes.BlockSize {
		return empty, errWXImage
	}
	if img.Key != "" || img.Media.Key != "" {
		buf, err = wxDecodeImage(buf, img)
		if err != nil {
			return empty, errWXImage
		}
	}
	return botImagePart(buf, index)
}

// iLink provides the per-image key. This is the platform's media transport
// format, not the storage encryption used for bot secrets.
func wxDecodeImage(data []byte, img wxImage) ([]byte, error) {
	var key []byte
	var err error
	if img.Key != "" {
		key, err = hex.DecodeString(img.Key)
	} else {
		key, err = base64.StdEncoding.DecodeString(img.Media.Key)
		if err == nil && len(key) == 32 {
			key, err = hex.DecodeString(string(key))
		}
	}
	if err != nil || len(key) != 16 || len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, errWXImage
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errWXImage
	}
	for off := 0; off < len(data); off += aes.BlockSize {
		block.Decrypt(data[off:off+aes.BlockSize], data[off:off+aes.BlockSize])
	}
	n := int(data[len(data)-1])
	if n == 0 || n > aes.BlockSize || !bytes.Equal(data[len(data)-n:], bytes.Repeat([]byte{byte(n)}, n)) {
		return nil, errWXImage
	}
	return data[:len(data)-n], nil
}
