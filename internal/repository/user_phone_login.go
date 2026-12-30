package repository

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"tennisdaily-backend/internal/model"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

const (
	// LegacyWechatAppID 是历史微信静默登录写入 user_wechat_identities 的 appid 值。
	LegacyWechatAppID = "legacy"

	maxPhoneLoginTxAttempts = 5
)

const (
	mysqlErrDuplicateEntry  = 1062
	mysqlErrLockWaitTimeout = 1205
	mysqlErrDeadlock        = 1213
)

// ErrAccountConflict 表示当前 openid 与手机号对应的账号无法安全自动合并。
var ErrAccountConflict = errors.New("wechat account conflict")

type phoneLoginDecision struct {
	target    *model.User
	createNew bool
}

// decidePhoneLogin 只根据已查询到的同 openid 账号与手机号账号做纯决策，不读写数据库。
func decidePhoneLogin(openIDUsers []model.User, phoneUser *model.User) (phoneLoginDecision, error) {
	unique := make(map[int64]model.User, len(openIDUsers))
	for _, user := range openIDUsers {
		unique[user.ID] = user
	}
	if len(unique) > 1 {
		return phoneLoginDecision{}, fmt.Errorf("%w: openid matches %d accounts", ErrAccountConflict, len(unique))
	}

	for _, user := range unique {
		target := user
		if phoneUser != nil && phoneUser.ID != target.ID {
			return phoneLoginDecision{}, fmt.Errorf("%w: phone account %d differs from openid account %d", ErrAccountConflict, phoneUser.ID, target.ID)
		}
		return phoneLoginDecision{target: &target}, nil
	}

	if phoneUser != nil {
		target := *phoneUser
		return phoneLoginDecision{target: &target}, nil
	}
	return phoneLoginDecision{createNew: true}, nil
}

func (r *UserRepository) findOrCreateByPhoneAndWechat(phone string, appID string, openid string, unionid string) (*model.User, bool, error) {
	phone = strings.TrimSpace(phone)
	openid = strings.TrimSpace(openid)
	appID = strings.TrimSpace(appID)
	if appID == "" {
		appID = LegacyWechatAppID
	}

	var lastErr error
	for attempt := 0; attempt < maxPhoneLoginTxAttempts; attempt++ {
		user, isNewUser, err := r.runPhoneLoginTx(phone, appID, openid, unionid)
		if err == nil {
			return user, isNewUser, nil
		}
		if errors.Is(err, ErrAccountConflict) || !isRetryablePhoneLoginError(err) {
			return nil, false, err
		}
		lastErr = err
	}
	return nil, false, lastErr
}

func (r *UserRepository) runPhoneLoginTx(phone string, appID string, openid string, unionid string) (*model.User, bool, error) {
	var result *model.User
	var isNewUser bool
	err := r.db.Transaction(func(tx *gorm.DB) error {
		openIDUsers, phoneUser, err := gatherPhoneLoginCandidates(tx, appID, openid, phone)
		if err != nil {
			return err
		}
		decision, err := decidePhoneLogin(openIDUsers, phoneUser)
		if err != nil {
			return err
		}

		if decision.createNew {
			user := model.User{Phone: phone, OpenID: openid}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
			if err := ensurePhoneLoginIdentity(tx, user.ID, appID, openid, unionid); err != nil {
				return err
			}
			result = &user
			isNewUser = true
			return nil
		}

		target := *decision.target
		updates := make(map[string]interface{})
		if target.Phone != phone {
			updates["phone"] = phone
		}
		if target.OpenID == "" {
			canAssign, err := canAssignUserOpenID(tx, target.ID, openid)
			if err != nil {
				return err
			}
			if canAssign {
				updates["openid"] = openid
			}
		}
		if len(updates) > 0 {
			if err := tx.Model(&model.User{}).Where("id = ? AND deleted_at IS NULL", target.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		if err := ensurePhoneLoginIdentity(tx, target.ID, appID, openid, unionid); err != nil {
			return err
		}

		var reloaded model.User
		if err := tx.Where("id = ? AND deleted_at IS NULL", target.ID).First(&reloaded).Error; err != nil {
			return err
		}
		result = &reloaded
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return result, isNewUser, nil
}

func gatherPhoneLoginCandidates(tx *gorm.DB, appID string, openid string, phone string) ([]model.User, *model.User, error) {
	appIDs := []string{appID}
	if appID != LegacyWechatAppID {
		appIDs = append(appIDs, LegacyWechatAppID)
	}

	var identities []model.UserWechatIdentity
	if err := tx.Where("appid IN ? AND openid = ? AND deleted_at IS NULL", appIDs, openid).Find(&identities).Error; err != nil {
		return nil, nil, err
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
			return nil, nil, err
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
		return nil, nil, err
	}

	openIDUsers := make([]model.User, 0, len(usersByID))
	for _, user := range usersByID {
		openIDUsers = append(openIDUsers, user)
	}
	sort.Slice(openIDUsers, func(i, j int) bool { return openIDUsers[i].ID < openIDUsers[j].ID })

	var phoneUser *model.User
	var phoneRow model.User
	err = tx.Where("phone = ? AND deleted_at IS NULL", phone).First(&phoneRow).Error
	if err == nil {
		user := phoneRow
		phoneUser = &user
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, err
	}
	return openIDUsers, phoneUser, nil
}

func canAssignUserOpenID(tx *gorm.DB, userID int64, openid string) (bool, error) {
	var count int64
	if err := tx.Unscoped().Model(&model.User{}).Where("openid = ? AND id <> ?", openid, userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count == 0, nil
}

// ensurePhoneLoginIdentity 保证当前 appid 下存在指向该用户的微信身份记录。
// 只有历史 legacy 记录时会把 legacy 记录平滑规范为当前 appid；当前槽位被软删除记录占用时恢复该记录，避免唯一索引冲突。
func ensurePhoneLoginIdentity(tx *gorm.DB, userID int64, appID string, openid string, unionid string) error {
	var current model.UserWechatIdentity
	err := tx.Where("appid = ? AND openid = ? AND deleted_at IS NULL", appID, openid).First(&current).Error
	if err == nil {
		updates := make(map[string]interface{})
		if current.UserID != userID {
			updates["user_id"] = userID
		}
		if unionid != "" && current.UnionID == "" {
			updates["unionid"] = unionid
		}
		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&model.UserWechatIdentity{}).Where("id = ?", current.ID).Updates(updates).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if appID != LegacyWechatAppID {
		var legacy model.UserWechatIdentity
		legacyErr := tx.Where("appid = ? AND openid = ? AND deleted_at IS NULL", LegacyWechatAppID, openid).First(&legacy).Error
		if legacyErr == nil {
			var occupying model.UserWechatIdentity
			occupyErr := tx.Unscoped().Where("appid = ? AND openid = ?", appID, openid).First(&occupying).Error
			if errors.Is(occupyErr, gorm.ErrRecordNotFound) {
				updates := map[string]interface{}{"appid": appID}
				if legacy.UserID != userID {
					updates["user_id"] = userID
				}
				if unionid != "" && legacy.UnionID == "" {
					updates["unionid"] = unionid
				}
				return tx.Model(&model.UserWechatIdentity{}).Where("id = ?", legacy.ID).Updates(updates).Error
			}
			if occupyErr != nil {
				return occupyErr
			}
			updates := map[string]interface{}{"user_id": userID, "deleted_at": nil}
			if unionid != "" && occupying.UnionID == "" {
				updates["unionid"] = unionid
			}
			if err := tx.Unscoped().Model(&model.UserWechatIdentity{}).Where("id = ?", occupying.ID).Updates(updates).Error; err != nil {
				return err
			}
			if legacy.UserID != userID {
				if err := tx.Model(&model.UserWechatIdentity{}).Where("id = ?", legacy.ID).Update("user_id", userID).Error; err != nil {
					return err
				}
			}
			return nil
		}
		if !errors.Is(legacyErr, gorm.ErrRecordNotFound) {
			return legacyErr
		}
	}

	var deleted model.UserWechatIdentity
	deletedErr := tx.Unscoped().Where("appid = ? AND openid = ? AND deleted_at IS NOT NULL", appID, openid).First(&deleted).Error
	if deletedErr == nil {
		updates := map[string]interface{}{"user_id": userID, "deleted_at": nil}
		if unionid != "" && deleted.UnionID == "" {
			updates["unionid"] = unionid
		}
		return tx.Unscoped().Model(&model.UserWechatIdentity{}).Where("id = ?", deleted.ID).Updates(updates).Error
	}
	if !errors.Is(deletedErr, gorm.ErrRecordNotFound) {
		return deletedErr
	}

	identity := model.UserWechatIdentity{UserID: userID, AppID: appID, OpenID: openid, UnionID: unionid}
	return tx.Create(&identity).Error
}

func isRetryablePhoneLoginError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var mysqlErr *mysqldriver.MySQLError
	if !errors.As(err, &mysqlErr) {
		return false
	}
	switch mysqlErr.Number {
	case mysqlErrDuplicateEntry, mysqlErrLockWaitTimeout, mysqlErrDeadlock:
		return true
	default:
		return false
	}
}
