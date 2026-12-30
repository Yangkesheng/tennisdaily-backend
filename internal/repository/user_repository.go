package repository

import (
	"errors"
	"fmt"
	"strings"

	"tennisdaily-backend/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindOrCreateByOpenID(openid string) (*model.User, error) {
	return r.FindOrCreateByWechat(LegacyWechatAppID, openid, "")
}

func (r *UserRepository) FindOrCreateByWechat(appID string, openid string, unionid string) (*model.User, error) {
	openid = strings.TrimSpace(openid)
	appID = strings.TrimSpace(appID)
	unionid = strings.TrimSpace(unionid)
	if appID == "" {
		appID = LegacyWechatAppID
	}

	var lastErr error
	for attempt := 0; attempt < maxPhoneLoginTxAttempts; attempt++ {
		user, err := r.runWechatLoginTx(appID, openid, unionid)
		if err == nil {
			return user, nil
		}
		if errors.Is(err, ErrAccountConflict) || !isRetryablePhoneLoginError(err) {
			return nil, err
		}
		lastErr = err
	}
	return nil, lastErr
}

func (r *UserRepository) runWechatLoginTx(appID string, openid string, unionid string) (*model.User, error) {
	var result *model.User
	err := r.db.Transaction(func(tx *gorm.DB) error {
		appIDs := []string{appID}
		if appID != LegacyWechatAppID {
			appIDs = append(appIDs, LegacyWechatAppID)
		}

		var identities []model.UserWechatIdentity
		if err := tx.Where("appid IN ? AND openid = ? AND deleted_at IS NULL", appIDs, openid).Find(&identities).Error; err != nil {
			return err
		}

		userIDs := make([]int64, 0, len(identities))
		seen := make(map[int64]struct{}, len(identities))
		for _, identity := range identities {
			if _, ok := seen[identity.UserID]; ok {
				continue
			}
			seen[identity.UserID] = struct{}{}
			userIDs = append(userIDs, identity.UserID)
		}

		usersByID := make(map[int64]model.User, len(userIDs)+1)
		if len(userIDs) > 0 {
			var users []model.User
			if err := tx.Where("id IN ? AND deleted_at IS NULL", userIDs).Find(&users).Error; err != nil {
				return err
			}
			for _, user := range users {
				usersByID[user.ID] = user
			}
		}

		var openIDUser model.User
		err := tx.Where("openid = ? AND deleted_at IS NULL", openid).First(&openIDUser).Error
		if err == nil {
			usersByID[openIDUser.ID] = openIDUser
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if len(usersByID) > 1 {
			return fmt.Errorf("%w: openid matches %d accounts", ErrAccountConflict, len(usersByID))
		}

		for _, existing := range usersByID {
			user := existing
			if err := ensurePhoneLoginIdentity(tx, user.ID, appID, openid, unionid); err != nil {
				return err
			}
			result = &user
			return nil
		}

		user := model.User{OpenID: openid}
		if err := tx.Omit("Phone").Create(&user).Error; err != nil {
			return err
		}
		if err := ensurePhoneLoginIdentity(tx, user.ID, appID, openid, unionid); err != nil {
			return err
		}
		result = &user
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *UserRepository) FindByID(id int64) (*model.User, error) {
	var user model.User
	err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindOrCreateByPhoneAndWechat(phone string, appID string, openid string, unionid string) (*model.User, bool, error) {
	return r.findOrCreateByPhoneAndWechat(phone, appID, openid, unionid)
}

func (r *UserRepository) FindByPhone(phone string) (*model.User, error) {
	var user model.User
	err := r.db.Where("phone = ? AND deleted_at IS NULL", phone).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateProfile(userID int64, nickname string, avatarURL string, startPlayingDate *int) (*model.User, error) {
	updates := map[string]interface{}{"nickname": nickname, "avatar_url": avatarURL}
	if startPlayingDate != nil {
		if *startPlayingDate == 0 {
			updates["start_playing_date"] = nil
		} else {
			updates["start_playing_date"] = *startPlayingDate
		}
	}
	if err := r.db.Model(&model.User{}).Where("id = ? AND deleted_at IS NULL", userID).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.FindByID(userID)
}
