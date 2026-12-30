package service

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
)

type botTestTransport func(*http.Request) (*http.Response, error)

func (fn botTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func botHTTP(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestStudyBotCommandsAndDelivery(t *testing.T) {
	cmd, arg := botCommand(" /切换   高数 上册 ")
	if cmd != "切换" || arg != "高数 上册" {
		t.Fatal(cmd, arg)
	}
	books := []model.WrongBook{{ID: 1, Name: "系统"}, {ID: 2, Name: "高数 上册"}}
	for _, name := range []string{arg, "#2"} {
		got, err := selectBotBook(books, name)
		if err != nil || got.ID != 2 {
			t.Fatal(got, err)
		}
	}
	for _, name := range []string{"高数", "#0", "不存在", ""} {
		if _, err := selectBotBook(books, name); err == nil {
			t.Fatal("should not fall back to system book")
		}
	}
	if _, err := selectBotBook(append(books, books[1]), arg); err == nil {
		t.Fatal("ambiguous name")
	}
	now := time.Date(2027, 2, 28, 23, 0, 0, 0, time.UTC)
	if morningCutoff(now).Format("2006-01-02 15:04") != "2027-03-01 06:30" {
		t.Fatal("not Beijing morning")
	}
	for _, tc := range []struct {
		attempt int
		err     error
		status  string
	}{
		{1, nil, "sent"}, {1, errors.New("test"), "retry"}, {3, errors.New("test"), "failed"}, {1, errQQUnknown, "unknown"},
	} {
		if got, _ := qqResult(tc.attempt, tc.err); got != tc.status {
			t.Fatal(got)
		}
	}
	if groupNeedsMail([]model.WrongBookItem{{ReminderSentAt: &now}}, now) {
		t.Fatal("QQ retry should not resend mail")
	}
}

func TestQQSignedCallbackAndPrivateScope(t *testing.T) {
	q := newQQClient("112233", "unit-test-only")
	svc := &QQBotService{client: q}
	now := strconv.FormatInt(time.Now().Unix(), 10)
	hdr := http.Header{}
	hdr.Set("X-Bot-Appid", q.app)
	code, answer := svc.Webhook(hdr, []byte(fmt.Sprintf(`{"op":13,"d":{"plain_token":"testchallenge","event_ts":"%s"}}`, now)))
	if code != 200 {
		t.Fatal(code)
	}
	sig, _ := hex.DecodeString(answer.(map[string]string)["signature"])
	if !ed25519.Verify(q.key().Public().(ed25519.PublicKey), []byte(now+"testchallenge"), sig) {
		t.Fatal("challenge response")
	}
	body := []byte(`{"op":0,"t":"GROUP_AT_MESSAGE_CREATE","d":{"id":"x"}}`)
	if code, _ := svc.Webhook(hdr, body); code != 403 {
		t.Fatal("unsigned message accepted")
	}
	hdr.Set("X-Signature-Timestamp", now)
	hdr.Set("X-Signature-Ed25519", hex.EncodeToString(ed25519.Sign(q.key(), append([]byte(now), body...))))
	if code, ack := svc.Webhook(hdr, body); code != 200 || ack.(map[string]int)["op"] != 12 {
		t.Fatal("group is ignored without DB/AI")
	}
	if code, _ := svc.Webhook(hdr, append(body, ' ')); code != 403 {
		t.Fatal("body was not verified")
	}
	if qqFresh("1", time.Now()) {
		t.Fatal("stale event accepted")
	}
}

func TestQQMorningPDFAndReceipt(t *testing.T) {
	q := newQQClient("100", "local-test-only")
	calls := 0
	q.http.Transport = botTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if r.URL.Path == "/app/getAppAccessToken" {
			return botHTTP(`{"access_token":"fake-token","expires_in":"7200"}`), nil
		}
		if r.Header.Get("Authorization") != "QQBot fake-token" {
			t.Fatal("missing authorization")
		}
		switch r.URL.Path {
		case "/v2/users/private/files":
			if body["file_type"] != float64(4) || body["file_name"] != "today.pdf" || body["srv_send_msg"] != false {
				t.Fatal(body)
			}
			decoded, _ := base64.StdEncoding.DecodeString(body["file_data"].(string))
			if string(decoded) != "%PDF-fixture" {
				t.Fatal("wrong file")
			}
			return botHTTP(`{"file_info":"private-file"}`), nil
		case "/v2/users/private/messages":
			if body["msg_type"] != float64(7) || body["media"].(map[string]any)["file_info"] != "private-file" || body["msg_id"] != nil {
				t.Fatal(body)
			}
			return botHTTP(`{"id":"msg-1"}`), nil
		default:
			t.Fatal("unexpected request")
			return nil, nil
		}
	})
	if err := q.pdf(context.Background(), "private", "", 0, "today.pdf", []byte("%PDF-fixture")); err != nil || calls != 3 {
		t.Fatal(err, calls)
	}
	q.http.Transport = botTestTransport(func(*http.Request) (*http.Response, error) {
		return botHTTP(`{"code":4001,"message":"do-not-echo"}`), nil
	})
	if err := q.text(context.Background(), "private", "", 0, "hello"); err == nil || strings.Contains(err.Error(), "do-not-echo") {
		t.Fatal("upstream error leaked or ignored")
	}
}

func TestQQChunkedPDF(t *testing.T) {
	q := newQQClient("1", "local-test-only")
	q.token = "test"
	q.validUntil = time.Now().Add(time.Hour)
	puts, finished := 0, 0
	q.http.Transport = botTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method == "PUT" {
			if r.Header.Get("Authorization") != "" || r.URL.Host != "test.myqcloud.com" {
				t.Fatal("credential exposed to storage")
			}
			raw, _ := io.ReadAll(r.Body)
			if len(raw) != 3 {
				t.Fatal("bad chunk size")
			}
			puts++
			return botHTTP(""), nil
		}
		if strings.HasSuffix(r.URL.Path, "upload_prepare") {
			return botHTTP(`{"block_size":"3","upload_id":"u","parts":[{"index":0,"presigned_url":"https://test.myqcloud.com/a"},{"index":1,"presigned_url":"https://test.myqcloud.com/b"}]}`), nil
		}
		finished++
		return botHTTP("{}"), nil
	})
	id, err := q.uploadParts(context.Background(), "private", "test.pdf", []byte("123456"))
	if err != nil || id != "u" || puts != 2 || finished != 2 {
		t.Fatal(id, err, puts, finished)
	}
}

func TestWeixinPrivateImageOnly(t *testing.T) {
	const raw = `{"message_id":9223372036854775807,"from_user_id":"owner","to_user_id":"bot","message_type":1,"message_state":2,"context_token":"context","item_list":[{"type":2,"image_item":{"media":{"encrypt_query_param":"a+b"}}}]}`
	var m wxMessage
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}
	b := model.WeixinBinding{UserID: 9, OwnerID: "owner", BotID: "bot"}
	if !wxAccept(b, m) || len(m.Items) != 1 || m.Items[0].Type != 2 {
		t.Fatal("image without text was dropped")
	}
	key := wxMessageKey(b, m)
	if key != wxMessageKey(b, m) {
		t.Fatal("unstable message key")
	}
	m.ID = json.RawMessage("9223372036854775806")
	if key == wxMessageKey(b, m) {
		t.Fatal("numeric ID precision lost")
	}
	for _, other := range []string{"different sender", "group", "bot", "stale"} {
		m2 := m
		b2 := b
		switch other {
		case "group":
			m2.Group = "group"
		case "bot":
			m2.Type = 2
		case "different sender":
			m2.From = "someone"
		case "stale":
			m2.Created = 1
			b2.CreatedAt = time.Now()
		}
		if wxAccept(b2, m2) {
			t.Fatal("unexpected input", other)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	plain := buf.Bytes()
	aesKey := []byte("0123456789abcdef")
	block, _ := aes.NewCipher(aesKey)
	n := aes.BlockSize - len(plain)%aes.BlockSize
	encrypted := append(bytes.Clone(plain), bytes.Repeat([]byte{byte(n)}, n)...)
	for i := 0; i < len(encrypted); i += aes.BlockSize {
		block.Encrypt(encrypted[i:i+aes.BlockSize], encrypted[i:i+aes.BlockSize])
	}
	c := newWXClient()
	c.http.Transport = botTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" {
			if r.Header.Get("Authorization") != "" || r.URL.Query().Get("encrypted_query_param") != "a+b" {
				t.Fatal("bad image request")
			}
			return botHTTP(string(encrypted)), nil
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"to_user_id":"owner"`) || !strings.Contains(string(body), `"context_token":"context"`) {
			t.Fatal("wrong reply routing")
		}
		return botHTTP(`{"ret":0}`), nil
	})
	for _, material := range []string{string(aesKey), hex.EncodeToString(aesKey)} {
		img := m.Items[0].Image
		img.Media.Key = base64.StdEncoding.EncodeToString([]byte(material))
		part, err := c.image(context.Background(), img, 0)
		if err != nil || part.MIME != "image/png" || !bytes.Equal(part.Data, plain) || !strings.HasPrefix(part.DataURL, "data:image/png;base64,") {
			t.Fatal("image failed", err)
		}
	}
	if err := c.reply(context.Background(), wxBase, "fake", m, "已记录"); err != nil {
		t.Fatal(err)
	}
	if _, err := wxDecodeImage([]byte("broken"), wxImage{}); err == nil {
		t.Fatal("invalid media accepted")
	}
}

func TestWeixinBindingAndTransport(t *testing.T) {
	if png, err := weixinQRImage("https://example.org/qr"); err != nil || !strings.HasPrefix(png, "data:image/png;base64,") {
		t.Fatal("QR rendering", err)
	}
	svc := &WeixinBotService{client: newWXClient(), logins: map[int64]*wxLogin{7: {id: "test", host: wxBase, qr: "qr", expires: time.Now().Add(time.Minute)}}}
	if _, err := svc.CheckQR(context.Background(), 8, "test", ""); !errors.Is(err, errWXLogin) {
		t.Fatal("different user could poll")
	}
	svc.client.http.Transport = botTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.URL.Query().Get("qrcode") != "qr" {
			t.Fatal("bad QR request")
		}
		if r.URL.Query().Get("verify_code") == "" {
			return botHTTP(`{"status":"need_verifycode"}`), nil
		}
		return botHTTP(`{"status":"scaned"}`), nil
	})
	if state, err := svc.CheckQR(context.Background(), 7, "test", ""); err != nil || state != "pin" {
		t.Fatal(state, err)
	}
	if state, err := svc.CheckQR(context.Background(), 7, "test", "123456"); err != nil || state != "scaned" {
		t.Fatal(state, err)
	}
	for _, addr := range []string{"https://unrelated.example/a", "https://127.0.0.1/", "http://ilinkai.weixin.qq.com", "https://ilinkai.weixin.qq.com.other.example"} {
		if _, err := wxEndpoint(addr, false); err == nil {
			t.Fatal("bad host")
		}
		if _, err := qqMediaURL(addr, false); err == nil {
			t.Fatal("bad media endpoint")
		}
	}
	secret := botCipher{key: "test-only"}
	sealed, err := secret.seal("wx:1:bot:token", "fake-token")
	if err != nil || strings.Contains(sealed, "fake-token") {
		t.Fatal("unprotected settings")
	}
	if opened, err := secret.open("wx:1:bot:token", sealed); err != nil || opened != "fake-token" {
		t.Fatal("failed to reload")
	}
	if _, err := secret.open("wx:2:bot:token", sealed); err == nil {
		t.Fatal("owner scope missing")
	}
}
