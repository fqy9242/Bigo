package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var DefaultQQBot = &QQBotService{}
var errQQUnavailable = errors.New("QQ 机器人尚未启用，请联系管理员")
var errQQStorage = errors.New("QQ 机器人数据暂不可用，请刷新重试")

type QQBotService struct {
	botCipher
	mu     sync.RWMutex
	saveMu sync.Mutex
	once   sync.Once
	client *qqClient
	wake   chan struct{}
}

type botCipher struct{ key string }

type QQSettings struct {
	Enabled          bool   `json:"enabled"`
	AppID            string `json:"appId"`
	SecretConfigured bool   `json:"secretConfigured"`
	Ready            bool   `json:"ready"`
}
type QQSaveSettings struct {
	Enabled bool   `json:"enabled"`
	AppID   string `json:"appId"`
	Secret  string `json:"secret"`
}

type QQStatus struct {
	Enabled     bool               `json:"enabled"`
	Bound       bool               `json:"bound"`
	DailyPDF    bool               `json:"dailyPdf"`
	DailyDigest bool               `json:"dailyDigest"`
	DefaultBook string             `json:"defaultBook"`
	Today       []QQDeliveryStatus `json:"today"`
}
type QQDeliveryStatus struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Problem string `json:"problem"`
}

func (s *QQBotService) active() *qqClient {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.client
}

func (s *QQBotService) Start(key string) {
	s.once.Do(func() {
		s.key = strings.TrimSpace(key)
		s.wake = make(chan struct{}, 1)
		setting, err := loadQQSetting()
		if err == nil && setting.Enabled {
			var secret string
			secret, err = s.open("config:"+setting.AppID, setting.SecretCipher)
			if err == nil && secret != "" && qqApp.MatchString(setting.AppID) {
				s.client = newQQClient(setting.AppID, secret)
			}
		}
		if err != nil {
			log.Print("QQ bot disabled: check settings and database migration")
		}
		go s.consumeEvents()
	})
}

func loadQQSetting() (model.QQBotSetting, error) {
	var setting model.QQBotSetting
	err := repository.DB.First(&setting, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.QQBotSetting{ID: 1}, nil
	}
	if err != nil {
		return setting, errQQStorage
	}
	return setting, nil
}

func (s *botCipher) aead() (cipher.AEAD, error) {
	if s.key == "" {
		return nil, errors.New("服务器缺少 BIGO_SETTINGS_ENCRYPTION_KEY")
	}
	key := sha256.Sum256([]byte("bigo:study-bot:v1:" + s.key))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (s *botCipher) seal(scope, plain string) (string, error) {
	aead, err := s.aead()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.RawStdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(plain), []byte(scope))), nil
}

func (s *botCipher) open(scope, value string) (string, error) {
	aead, err := s.aead()
	if err != nil {
		return "", err
	}
	raw, err := base64.RawStdEncoding.DecodeString(value)
	if err == nil && len(raw) >= aead.NonceSize() {
		nonce := raw[:aead.NonceSize()]
		if data, err := aead.Open(nil, nonce, raw[len(nonce):], []byte(scope)); err == nil {
			return string(data), nil
		}
	}
	return "", errors.New("机器人密钥解密失败，请重新填写")
}

func (s *QQBotService) Settings(userID int64) (*QQSettings, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	setting, err := loadQQSetting()
	if err != nil {
		return nil, err
	}
	return &QQSettings{setting.Enabled, setting.AppID, setting.SecretCipher != "", s.active() != nil}, nil
}

func (s *QQBotService) SaveSettings(ctx context.Context, userID int64, req QQSaveSettings, test bool) (*QQSettings, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	row, err := loadQQSetting()
	if err != nil {
		return nil, err
	}
	app, secret := strings.TrimSpace(req.AppID), strings.TrimSpace(req.Secret)
	if !qqApp.MatchString(app) {
		return nil, errors.New("请填写数字 AppID")
	}
	if secret == "" {
		if app != row.AppID || row.SecretCipher == "" {
			return nil, errors.New("首次配置或更换 AppID 时需要填写 AppSecret")
		}
		if req.Enabled || test {
			secret, err = s.open("config:"+app, row.SecretCipher)
			if err != nil {
				return nil, err
			}
		}
	} else {
		if len(secret) < 8 || len(secret) > 256 || strings.ContainsAny(secret, "\r\n\t ") {
			return nil, errors.New("请检查 AppSecret")
		}
		row.SecretCipher, err = s.seal("config:"+app, secret)
		if err != nil {
			return nil, err
		}
	}
	var client *qqClient
	if req.Enabled || test {
		if secret == "" {
			return nil, errors.New("请填写 AppSecret")
		}
		client = newQQClient(app, secret)
		if _, err = client.accessToken(ctx); err != nil {
			return nil, err
		}
	}
	if !test {
		row.AppID, row.Enabled = app, req.Enabled
		if err := repository.DB.Save(&row).Error; err != nil {
			return nil, errQQStorage
		}
		s.mu.Lock()
		s.client = client
		s.mu.Unlock()
	}
	return &QQSettings{row.Enabled, row.AppID, row.SecretCipher != "", s.active() != nil}, nil
}

func qqBinding(app string, uid int64) (*model.QQBotBinding, error) {
	var binding model.QQBotBinding
	err := repository.DB.Where("app_id = ? AND user_id = ? AND open_id IS NOT NULL", app, uid).First(&binding).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, errQQStorage
	}
	return &binding, nil
}

func (s *QQBotService) Status(uid int64) (*QQStatus, error) {
	cfg, err := loadQQSetting()
	if err != nil {
		return nil, err
	}
	status := &QQStatus{Enabled: s.active() != nil, Today: []QQDeliveryStatus{}}
	if cfg.AppID == "" {
		return status, nil
	}
	binding, err := qqBinding(cfg.AppID, uid)
	if err != nil || binding == nil {
		return status, err
	}
	status.Bound, status.DailyPDF, status.DailyDigest = true, binding.DailyPDF, binding.DailyDigest
	var books []model.WrongBook
	if err := repository.DB.Select("id,name,is_import_default").Where("user_id = ?", uid).Find(&books).Error; err != nil {
		return nil, errQQStorage
	}
	names := map[int64]string{0: "学习早报"}
	for _, book := range books {
		names[book.ID] = book.Name
		if book.IsImportDefault {
			status.DefaultBook = book.Name
		}
	}
	var sends []model.QQBotDelivery
	err = repository.DB.Where("binding_id = ? AND day = ?", binding.ID, time.Now().In(userStudyLocation).Format(time.DateOnly)).Order("book_id").Find(&sends).Error
	if err != nil {
		return nil, errQQStorage
	}
	for _, d := range sends {
		if name := names[d.BookID]; name != "" {
			status.Today = append(status.Today, QQDeliveryStatus{name, d.State, d.LastError})
		}
	}
	return status, nil
}

func qqCodeHash(app, code string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(app+":"+strings.ToUpper(code))))
}

func (s *QQBotService) NewCode(uid int64) (string, error) {
	q := s.active()
	if q == nil {
		return "", errQQUnavailable
	}
	if uid <= 0 {
		return "", errQQStorage
	}
	raw := make([]byte, 6)
	if _, err := rand.Read(raw); err != nil {
		return "", errQQStorage
	}
	code := strings.ToUpper(hex.EncodeToString(raw))
	hash := qqCodeHash(q.app, code)
	expires := time.Now().Add(5 * time.Minute)
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		var row model.QQBotBinding
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("app_id = ? AND user_id = ?", q.app, uid).First(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&model.QQBotBinding{AppID: q.app, UserID: uid, CodeHash: &hash, ExpiresAt: &expires}).Error
		}
		if err != nil {
			return err
		}
		if row.OpenID != nil {
			return errors.New("请先解除已绑定的 QQ")
		}
		return tx.Model(&row).Updates(map[string]any{"code_hash": hash, "expires_at": expires}).Error
	})
	if err != nil {
		return "", errors.New("生成失败，请刷新确认绑定状态")
	}
	return code, nil
}

func bindQQ(app, peer, code string, now time.Time) (*model.QQBotBinding, error) {
	if _, err := hex.DecodeString(code); len(code) != 12 || err != nil || !qqID.MatchString(peer) {
		return nil, errors.New("绑定码不正确")
	}
	var binding model.QQBotBinding
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("app_id = ? AND code_hash = ? AND open_id IS NULL AND expires_at > ?", app, qqCodeHash(app, code), now).First(&binding).Error
		if err != nil {
			return err
		}
		binding.OpenID = &peer
		binding.CodeHash = nil
		binding.ExpiresAt = nil
		binding.BoundAt = &now
		binding.DailyPDF, binding.DailyDigest = true, true
		return tx.Save(&binding).Error
	})
	if err != nil {
		return nil, errors.New("绑定码无效或已过期，或此 QQ 已绑定其他账号")
	}
	return &binding, nil
}

func (s *QQBotService) Unbind(uid int64) error {
	if uid <= 0 {
		return errQQStorage
	}
	if err := repository.DB.Where("user_id = ?", uid).Delete(&model.QQBotBinding{}).Error; err != nil {
		return errQQStorage
	}
	return nil
}

func (s *QQBotService) Preferences(uid int64, pdf, digest bool) error {
	q := s.active()
	if q == nil {
		return errQQUnavailable
	}
	b, err := qqBinding(q.app, uid)
	if err != nil {
		return err
	}
	if b == nil {
		return errors.New("请先绑定 QQ")
	}
	if err := repository.DB.Model(b).Updates(map[string]any{"daily_pdf": pdf, "daily_digest": digest}).Error; err != nil {
		return errQQStorage
	}
	return nil
}

func (s *QQBotService) TestPush(ctx context.Context, uid int64) error {
	q := s.active()
	if q == nil {
		return errQQUnavailable
	}
	b, err := qqBinding(q.app, uid)
	if err != nil {
		return err
	}
	if b == nil {
		return errors.New("请先绑定 QQ")
	}
	return q.text(ctx, *b.OpenID, "", 0, "Bigo · 测试成功。每天 06:30 按设置发送早报和复习卷。回复「帮助」查看用法。")
}
