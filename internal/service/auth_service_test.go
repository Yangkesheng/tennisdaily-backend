package service

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"tennisdaily-backend/internal/config"
	"tennisdaily-backend/internal/model"
	"tennisdaily-backend/internal/repository"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Uses only a newly created disposable database; never writes to the DSN's database.
func newAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	raw := os.Getenv("COURT_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("set COURT_TEST_MYSQL_DSN to run isolated MySQL integration tests")
	}
	cfg, err := mysqldriver.ParseDSN(raw)
	if err != nil {
		t.Fatal("invalid integration DSN")
	}
	if cfg.Net != "tcp" || !(strings.HasPrefix(cfg.Addr, "127.0.0.1:") || strings.HasPrefix(cfg.Addr, "localhost:")) {
		t.Fatal("integration tests only allow local MySQL")
	}
	cfg.DBName = ""
	cfg.ParseTime = true
	cfg.MultiStatements = true
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("open admin connection failed")
	}
	dbName := fmt.Sprintf("auth_test_%d_%d", os.Getpid(), time.Now().UnixNano())
	if _, err = admin.Exec("CREATE DATABASE `" + dbName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		admin.Close()
		t.Fatal("create isolated database failed")
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE `" + dbName + "`"); err != nil {
			t.Error("cleanup isolated database failed")
		}
		admin.Close()
	})
	cfg.DBName = dbName
	db, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("open isolated database failed")
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })

	ddl := []string{
		`CREATE TABLE users (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			openid VARCHAR(128) DEFAULT NULL,
			phone VARCHAR(32) DEFAULT NULL,
			nickname VARCHAR(128) NOT NULL DEFAULT '',
			avatar_url TEXT NOT NULL,
			start_playing_date INT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			deleted_at DATETIME DEFAULT NULL,
			UNIQUE KEY uk_users_openid (openid),
			UNIQUE KEY idx_users_phone (phone),
			INDEX idx_users_deleted_at (deleted_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE user_wechat_identities (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			user_id BIGINT NOT NULL,
			appid VARCHAR(64) NOT NULL,
			openid VARCHAR(128) NOT NULL,
			unionid VARCHAR(128) DEFAULT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			deleted_at DATETIME DEFAULT NULL,
			UNIQUE KEY idx_user_wechat_appid_openid (appid, openid),
			INDEX idx_user_wechat_user_id (user_id),
			INDEX idx_user_wechat_unionid (unionid),
			INDEX idx_user_wechat_deleted_at (deleted_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, statement := range ddl {
		if err = db.Exec(statement).Error; err != nil {
			t.Fatalf("create user tables failed: %v", err)
		}
	}
	if err = db.AutoMigrate(&model.TennisSession{}); err != nil {
		t.Fatal("create session table failed")
	}
	return db
}

func newTestAuthService(db *gorm.DB) *AuthService {
	cfg := config.Config{
		JWTSecret:   "test-secret",
		JWTExpire:   time.Hour,
		WechatAppID: "",
	}
	return NewAuthService(cfg, repository.NewUserRepository(db), nil)
}

func TestAuthServicePhoneLoginMergesLegacyUserAndKeepsWechatLoginCompatible(t *testing.T) {
	db := newAuthTestDB(t)
	svc := newTestAuthService(db)
	const (
		loginCode = "login-code-merge"
		openid    = "dev_openid_" + loginCode
		phone     = "13800138000"
	)

	old := model.User{OpenID: openid, Nickname: "老用户", AvatarURL: "https://example.com/old.png"}
	if err := db.Omit("Phone").Create(&old).Error; err != nil {
		t.Fatalf("seed legacy user failed: %v", err)
	}
	if err := db.Create(&model.UserWechatIdentity{UserID: old.ID, AppID: repository.LegacyWechatAppID, OpenID: openid}).Error; err != nil {
		t.Fatalf("seed legacy identity failed: %v", err)
	}
	session := model.TennisSession{UserID: old.ID, Date: time.Now(), Note: "历史记录"}
	if err := db.Create(&session).Error; err != nil {
		t.Fatalf("seed session failed: %v", err)
	}

	resp, err := svc.PhoneLogin(model.PhoneLoginRequest{LoginCode: loginCode, PhoneCode: "phone-code"})
	if err != nil {
		t.Fatalf("phone login failed: %v", err)
	}
	if resp.IsNewUser {
		t.Fatal("legacy user must not be treated as new user")
	}
	if resp.User.ID != old.ID || resp.User.Nickname != "老用户" || resp.User.AvatarURL != "https://example.com/old.png" || resp.User.Phone != phone {
		t.Fatalf("unexpected merged user: %+v", resp.User)
	}
	tokenUserID, err := svc.ParseToken(resp.Token)
	if err != nil || tokenUserID != old.ID {
		t.Fatalf("parse token userID=%d err=%v, want %d", tokenUserID, err, old.ID)
	}
	var sessionCount int64
	if err := db.Model(&model.TennisSession{}).Where("id = ? AND user_id = ?", session.ID, old.ID).Count(&sessionCount).Error; err != nil || sessionCount != 1 {
		t.Fatalf("session count = %d err=%v, want 1", sessionCount, err)
	}

	repeat, err := svc.PhoneLogin(model.PhoneLoginRequest{LoginCode: loginCode, PhoneCode: "phone-code"})
	if err != nil {
		t.Fatalf("repeated phone login failed: %v", err)
	}
	if repeat.IsNewUser || repeat.User.ID != old.ID || repeat.User.Nickname != "老用户" {
		t.Fatalf("repeated login changed account: %+v", repeat)
	}

	wechatResp, err := svc.WechatLogin(loginCode)
	if err != nil {
		t.Fatalf("legacy wechat login failed after merge: %v", err)
	}
	if wechatResp.UserID != old.ID || wechatResp.OpenID != openid {
		t.Fatalf("wechat login returned unexpected account: %+v", wechatResp)
	}
}

func TestAuthServicePhoneLoginMapsAccountConflict(t *testing.T) {
	db := newAuthTestDB(t)
	svc := newTestAuthService(db)
	const (
		loginCode   = "login-code-conflict"
		openid      = "dev_openid_" + loginCode
		otherOpenID = "dev_openid_other"
		phone       = "13800138000"
	)

	old := model.User{OpenID: openid, Nickname: "老账号"}
	if err := db.Omit("Phone").Create(&old).Error; err != nil {
		t.Fatalf("seed legacy user failed: %v", err)
	}
	if err := db.Create(&model.UserWechatIdentity{UserID: old.ID, AppID: repository.LegacyWechatAppID, OpenID: openid}).Error; err != nil {
		t.Fatalf("seed legacy identity failed: %v", err)
	}
	phoneAccount := model.User{OpenID: otherOpenID, Phone: phone, Nickname: "手机号账号"}
	if err := db.Create(&phoneAccount).Error; err != nil {
		t.Fatalf("seed phone account failed: %v", err)
	}

	_, err := svc.PhoneLogin(model.PhoneLoginRequest{LoginCode: loginCode, PhoneCode: "phone-code"})
	if !errors.Is(err, ErrAccountConflict) {
		t.Fatalf("want ErrAccountConflict, got %v", err)
	}
	var reloaded model.User
	if err := db.First(&reloaded, old.ID).Error; err != nil {
		t.Fatal(err)
	}
	if reloaded.Phone != "" || reloaded.Nickname != "老账号" {
		t.Fatalf("old account modified on conflict: %+v", reloaded)
	}
}

func TestAuthServicePhoneLoginCreatesNewUser(t *testing.T) {
	db := newAuthTestDB(t)
	svc := newTestAuthService(db)
	const (
		loginCode = "login-code-new"
		openid    = "dev_openid_" + loginCode
		phone     = "13800138000"
	)

	resp, err := svc.PhoneLogin(model.PhoneLoginRequest{LoginCode: loginCode, PhoneCode: "phone-code"})
	if err != nil {
		t.Fatalf("new user phone login failed: %v", err)
	}
	if !resp.IsNewUser || resp.User.ID <= 0 || resp.User.Phone != phone {
		t.Fatalf("unexpected new user response: %+v", resp)
	}
	var user model.User
	if err := db.First(&user, resp.User.ID).Error; err != nil {
		t.Fatal(err)
	}
	if user.OpenID != openid || user.Phone != phone {
		t.Fatalf("stored new user = %+v", user)
	}
}

func TestAuthServiceWechatLoginRejectsEmptyCode(t *testing.T) {
	svc := NewAuthService(config.Config{JWTSecret: "test-secret", JWTExpire: time.Hour}, nil, nil)
	if _, err := svc.WechatLogin("   "); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("want ErrInvalidRequest, got %v", err)
	}
}

func TestAuthServiceWechatLoginCreatesAndReusesAccountWithConfiguredAppID(t *testing.T) {
	db := newAuthTestDB(t)
	cfg := config.Config{
		JWTSecret:   "test-secret",
		JWTExpire:   time.Hour,
		WechatAppID: "wx5a71746f8be52c75",
	}
	svc := NewAuthService(cfg, repository.NewUserRepository(db), nil)

	// New user created via WechatLogin must leave users.phone NULL so multiple users never collide on idx_users_phone.
	first, err := svc.WechatLogin("wx-code-1")
	if err != nil {
		t.Fatalf("first wechat login failed: %v", err)
	}
	second, err := svc.WechatLogin("wx-code-2")
	if err != nil {
		t.Fatalf("second wechat login failed: %v", err)
	}
	if first.UserID == second.UserID || first.Token == "" || second.Token == "" {
		t.Fatalf("unexpected distinct login responses: first=%+v second=%+v", first, second)
	}

	// Repeat login for first user resolves to the exact same account and normalizes identity under configured appid.
	repeat, err := svc.WechatLogin("wx-code-1")
	if err != nil {
		t.Fatalf("repeat wechat login failed: %v", err)
	}
	if repeat.UserID != first.UserID || repeat.OpenID != first.OpenID {
		t.Fatalf("repeat login changed account: got=%+v want=%+v", repeat, first)
	}

	var identity model.UserWechatIdentity
	if err := db.Where("appid = ? AND openid = ? AND deleted_at IS NULL", cfg.WechatAppID, first.OpenID).First(&identity).Error; err != nil {
		t.Fatalf("expected identity under configured appid: %v", err)
	}
	if identity.UserID != first.UserID {
		t.Fatalf("identity user_id=%d want %d", identity.UserID, first.UserID)
	}

	// CurrentUser works immediately after WechatLogin for frontend Stage 2 nickname check.
	profile, err := svc.CurrentUser(first.UserID)
	if err != nil {
		t.Fatalf("current user failed: %v", err)
	}
	if profile.ID != first.UserID || profile.Phone != "" || profile.Nickname != "" {
		t.Fatalf("unexpected new user profile: %+v", profile)
	}
}
