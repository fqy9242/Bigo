package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"log"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var DefaultWeixinBot = &WeixinBotService{client: newWXClient()}
var errWXDB = errors.New("暂时无法读取微信绑定，请稍后重试")
var errWXLogin = errors.New("二维码已过期，请重新获取")
var wxPIN = regexp.MustCompile(`^[0-9]{4,10}$`)

type WeixinBotService struct {
	botCipher
	client  *wxClient
	once    sync.Once
	mu      sync.Mutex
	logins  map[int64]*wxLogin
	workers map[int64]context.CancelFunc
}

type wxLogin struct {
	id, qr, host string
	expires      time.Time
	polling      bool
}

type WeixinStatus struct {
	Bound       bool   `json:"bound"`
	Active      bool   `json:"active"`
	DefaultBook string `json:"defaultBook"`
	Problem     string `json:"problem"`
	LastMessage string `json:"lastMessage"`
}

type WeixinQR struct {
	LoginID string `json:"loginId"`
	Image   string `json:"image"`
}
type wxPollResult struct {
	Status   string `json:"status"`
	Redirect string `json:"redirect_host"`
	Base     string `json:"baseurl"`
	BotID    string `json:"ilink_bot_id"`
	UserID   string `json:"ilink_user_id"`
	Token    string `json:"bot_token"`
}

func (s *WeixinBotService) Start(key string) {
	s.once.Do(func() {
		s.key = strings.TrimSpace(key)
		s.logins = make(map[int64]*wxLogin)
		s.workers = make(map[int64]context.CancelFunc)
		if s.key == "" {
			return
		}
		s.resume()
		go func() {
			for now := range time.Tick(time.Minute) {
				s.mu.Lock()
				for uid, session := range s.logins {
					if now.After(session.expires) {
						delete(s.logins, uid)
					}
				}
				s.mu.Unlock()
				s.resume()
			}
		}()
	})
}

func (s *WeixinBotService) resume() {
	var rows []model.WeixinBinding
	if err := repository.DB.Select("id").Where("active = ?", true).Find(&rows).Error; err != nil {
		log.Print("Weixin bindings unavailable; check database migration")
		return
	}
	for _, row := range rows {
		// run long-polls until unbound. Never block HTTP startup or later
		// users on the first active binding. run guards duplicate workers.
		go s.run(row.ID)
	}
}

func (s *WeixinBotService) Status(uid int64) (*WeixinStatus, error) {
	status := &WeixinStatus{}
	var b model.WeixinBinding
	err := repository.DB.Where("user_id = ?", uid).First(&b).Error
	if err == nil {
		status.Bound = true
		status.Active = b.Active
		status.Problem = b.LastError
		status.LastMessage = formatOptionalTime(b.LastMessageAt)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errWXDB
	}
	var book model.WrongBook
	if err := repository.DB.Select("name").Where("user_id = ? AND is_import_default = ?", uid, true).Order("updated_at desc, id desc").First(&book).Error; err == nil {
		status.DefaultBook = book.Name
	}
	return status, nil
}

func weixinQRImage(content string) (string, error) {
	code, err := qr.Encode(content, qr.M, qr.Auto)
	if err != nil {
		return "", errWXService
	}
	scaled, err := barcode.Scale(code, 360, 360)
	if err != nil {
		return "", errWXService
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, scaled); err != nil {
		return "", errWXService
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func (s *WeixinBotService) NewQR(ctx context.Context, uid int64) (*WeixinQR, error) {
	if uid <= 0 || s.key == "" {
		return nil, errors.New("请先配置系统加密密钥并登录")
	}
	var b model.WeixinBinding
	err := repository.DB.Select("id,active").Where("user_id = ?", uid).First(&b).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errWXDB
	}
	if b.Active {
		return nil, errors.New("微信已绑定，请先解除绑定")
	}
	session := &wxLogin{id: uuid.NewString(), host: wxBase, expires: time.Now().Add(5 * time.Minute)}
	s.mu.Lock()
	if prev := s.logins[uid]; prev != nil && time.Until(prev.expires) > 295*time.Second {
		s.mu.Unlock()
		return nil, errors.New("请稍后再获取二维码")
	}
	s.logins[uid] = session
	s.mu.Unlock()
	var response struct {
		Code    string `json:"qrcode"`
		Content string `json:"qrcode_img_content"`
	}
	err = s.client.call(ctx, wxBase, "get_bot_qrcode?bot_type=3", "", map[string]any{"local_token_list": []string{}}, &response)
	if err != nil || response.Code == "" || response.Content == "" {
		return nil, errors.New("获取微信二维码失败，请检查微信服务或稍后重试")
	}
	image, err := weixinQRImage(response.Content)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logins[uid] != session {
		return nil, errWXLogin
	}
	session.qr = response.Code
	return &WeixinQR{session.id, image}, nil
}

func (s *WeixinBotService) CheckQR(ctx context.Context, uid int64, id, pin string) (string, error) {
	if pin != "" && !wxPIN.MatchString(pin) {
		return "", errors.New("请填写微信手机端显示的数字")
	}
	s.mu.Lock()
	login := s.logins[uid]
	if login == nil || login.id != id || login.qr == "" || time.Now().After(login.expires) || login.polling {
		s.mu.Unlock()
		return "", errWXLogin
	}
	login.polling = true
	host := login.host
	s.mu.Unlock()
	path := "get_qrcode_status?qrcode=" + url.QueryEscape(login.qr)
	if pin != "" {
		path += "&verify_code=" + url.QueryEscape(pin)
	}
	var result wxPollResult
	err := s.client.call(ctx, host, path, "", nil, &result)
	s.mu.Lock()
	defer s.mu.Unlock()
	login.polling = false
	if s.logins[uid] != login || time.Now().After(login.expires) {
		return "", errWXLogin
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "wait", nil
	}
	if err != nil {
		return "", err
	}
	switch result.Status {
	case "wait", "scaned":
		return result.Status, nil
	case "scaned_but_redirect":
		next, e := wxEndpoint("https://"+result.Redirect, false)
		if e != nil {
			return "", e
		}
		login.host = next
		return "scaned", nil
	case "need_verifycode", "confirmed_but_need_verifycode":
		return "pin", nil
	case "confirmed":
		if result.Base == "" {
			result.Base = host
		}
		b, e := s.saveWXLogin(uid, result)
		if e != nil {
			return "", e
		}
		delete(s.logins, uid)
		go s.run(b.ID)
		return "confirmed", nil
	case "binded_redirect":
		delete(s.logins, uid)
		return "", errors.New("微信提示该机器人已绑定，请检查微信中的插件绑定后重新扫码")
	default:
		delete(s.logins, uid)
		return "", errWXLogin
	}
}

func wxScope(uid int64, bot, kind string) string { return fmt.Sprintf("wx:%d:%s:%s", uid, bot, kind) }

func (s *WeixinBotService) saveWXLogin(uid int64, result wxPollResult) (*model.WeixinBinding, error) {
	base, err := wxEndpoint(result.Base, false)
	if err != nil || result.UserID == "" || len(result.UserID) > 160 || result.BotID == "" || len(result.BotID) > 160 || strings.TrimSpace(result.Token) == "" {
		return nil, errWXService
	}
	sealed, err := s.seal(wxScope(uid, result.BotID, "token"), result.Token)
	if err != nil {
		return nil, err
	}
	binding := model.WeixinBinding{UserID: uid, BotID: result.BotID, OwnerID: result.UserID, TokenCipher: sealed, BaseURL: base, Active: true}
	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND active = ?", uid, false).Delete(&model.WeixinBinding{}).Error; err != nil {
			return err
		}
		return tx.Create(&binding).Error
	})
	if err != nil {
		return nil, errors.New("微信已绑定其他账号或保存失败，请核对后重试")
	}
	return &binding, nil
}

func (s *WeixinBotService) Unbind(uid int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.logins, uid)
	var b model.WeixinBinding
	err := repository.DB.Where("user_id = ?", uid).First(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return errWXDB
	}
	if cancel := s.workers[b.ID]; cancel != nil {
		cancel()
	}
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Where("app_id = ? AND binding_id = ?", wxApp, b.ID).Delete(&model.StudyBotEvent{}).Error; e != nil {
			return e
		}
		return tx.Delete(&b).Error
	}); err != nil {
		return errWXDB
	}
	return nil
}
