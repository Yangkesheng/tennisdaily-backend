package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"tennisdaily-backend/internal/config"
	"tennisdaily-backend/internal/model"
	"unicode/utf8"
)

const (
	maxSignatureLength        = 30
	minDefaultDurationMinutes = 30
	maxDefaultDurationMinutes = 600
	maxDefaultCost            = 9999.99
	defaultSessionCategory    = model.SessionCategoryDaily
	defaultSessionSubCategory = model.SessionSubCategoryDoubles
)

type UserSettingStore interface {
	ListByUser(ctx context.Context, userID int64) ([]model.UserSetting, error)
	Apply(ctx context.Context, userID int64, updates []model.UserSetting, deleteKeys []int16, validate func([]model.UserSetting) error) error
}

type UserLookup interface {
	FindByID(id int64) (*model.User, error)
}

type UserSettingsService struct {
	userSettingRepo         UserSettingStore
	userRepo                UserLookup
	contentSecurity         *ContentSecurityService
	sessionCategoryResolver *config.SessionCategoryResolver
}

func NewUserSettingsService(settings UserSettingStore, users UserLookup, security *ContentSecurityService, sessionCategoryResolver *config.SessionCategoryResolver) *UserSettingsService {
	return &UserSettingsService{
		userSettingRepo:         settings,
		userRepo:                users,
		contentSecurity:         security,
		sessionCategoryResolver: sessionCategoryResolver,
	}
}

func validDefaultCategoryPair(resolver *config.SessionCategoryResolver, category, subCategory int) bool {
	if resolver == nil || category <= 0 || subCategory <= 0 {
		return false
	}
	if int(int16(category)) != category || int(int16(subCategory)) != subCategory {
		return false
	}
	_, ok := resolver.Option(model.SessionCategory(category), model.SessionSubCategory(subCategory))
	return ok
}

func isDefaultCategoryPair(category, subCategory int) bool {
	return category == int(defaultSessionCategory) && subCategory == int(defaultSessionSubCategory)
}

func isValidDefaultCost(value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	if value < 0 || value > maxDefaultCost {
		return false
	}
	scaled := value * 100
	return math.Abs(scaled-math.Round(scaled)) <= 1e-6
}

func settingsResponse(rows []model.UserSetting, resolver *config.SessionCategoryResolver) (model.UserSettingsResponse, error) {
	result := model.UserSettingsResponse{}
	seen := make(map[int16]bool)
	var defaultCategory, defaultSubCategory int
	var categoryPresent, subCategoryPresent bool
	var categoryInvalid, subCategoryInvalid bool
	for _, row := range rows {
		if seen[row.SettingKey] {
			return result, errors.New("duplicate active user setting")
		}
		seen[row.SettingKey] = true
		switch row.SettingKey {
		case model.UserSettingSignature:
			result.Signature = row.SettingValue
		case model.UserSettingDefaultCourtName:
			result.DefaultCourtName = row.SettingValue
		case model.UserSettingDefaultDurationMinutes:
			n, err := strconv.Atoi(row.SettingValue)
			if err != nil {
				return result, errors.New("invalid stored duration")
			}
			result.DefaultDurationMinutes = n
		case model.UserSettingDefaultCourtLocation:
			if err := json.Unmarshal([]byte(row.SettingValue), &result.DefaultCourtLocation); err != nil {
				return result, errors.New("invalid stored default location")
			}
		case model.UserSettingDefaultCategory:
			n, err := strconv.Atoi(row.SettingValue)
			if err != nil {
				categoryInvalid = true
				continue
			}
			defaultCategory = n
			categoryPresent = true
		case model.UserSettingDefaultSubCategory:
			n, err := strconv.Atoi(row.SettingValue)
			if err != nil {
				subCategoryInvalid = true
				continue
			}
			defaultSubCategory = n
			subCategoryPresent = true
		case model.UserSettingDefaultCost:
			value, err := strconv.ParseFloat(row.SettingValue, 64)
			if err == nil && isValidDefaultCost(value) && value != 0 {
				result.DefaultCost = value
			}
		}
	}
	if categoryPresent && subCategoryPresent && !categoryInvalid && !subCategoryInvalid &&
		!isDefaultCategoryPair(defaultCategory, defaultSubCategory) &&
		validDefaultCategoryPair(resolver, defaultCategory, defaultSubCategory) {
		result.DefaultCategory = defaultCategory
		result.DefaultSubCategory = defaultSubCategory
	}
	if l := result.DefaultCourtLocation; l != nil && (!l.Valid() || model.TrimCourtText(result.DefaultCourtName) == "") {
		return result, errors.New("invalid stored default court")
	}
	return result, nil
}
func (s *UserSettingsService) Get(ctx context.Context, userID int64) (model.UserSettingsResponse, error) {
	rows, err := s.userSettingRepo.ListByUser(ctx, userID)
	if err != nil {
		return model.UserSettingsResponse{}, err
	}
	return settingsResponse(rows, s.sessionCategoryResolver)
}

func (s *UserSettingsService) buildUpdate(req model.UpdateUserSettingsRequest) ([]model.UserSetting, []int16, []string, error) {
	updates := make([]model.UserSetting, 0, 7)
	deleteKeys := make([]int16, 0, 3)
	texts := make([]string, 0, 3)
	if req.Signature != nil {
		if utf8.RuneCountInString(*req.Signature) > maxSignatureLength {
			return nil, nil, nil, NewInvalidRequestError("个性签名最多 30 字")
		}
		texts = append(texts, *req.Signature)
		updates = append(updates, model.UserSetting{SettingKey: model.UserSettingSignature, SettingValue: *req.Signature})
	}
	if req.DefaultCourtName != nil || req.DefaultCourtLocation.Present {
		court, err := normalizeCourt(req.DefaultCourtName, req.DefaultCourtLocation)
		if err != nil {
			return nil, nil, nil, err
		}
		value, err := json.Marshal(court.CourtLocation)
		if err != nil {
			return nil, nil, nil, errors.New("invalid default location serialization")
		}
		updates = append(updates, model.UserSetting{SettingKey: model.UserSettingDefaultCourtName, SettingValue: court.CourtName}, model.UserSetting{SettingKey: model.UserSettingDefaultCourtLocation, SettingValue: string(value)})
		texts = append(texts, court.CourtName, courtAddress(court))
	}
	if req.DefaultDurationMinutes != nil {
		n := *req.DefaultDurationMinutes
		if n != 0 && (n < minDefaultDurationMinutes || n > maxDefaultDurationMinutes) {
			return nil, nil, nil, NewInvalidRequestError("默认时长需在 30-600 分钟之间")
		}
		updates = append(updates, model.UserSetting{SettingKey: model.UserSettingDefaultDurationMinutes, SettingValue: strconv.Itoa(n)})
	}
	if (req.DefaultCategory == nil) != (req.DefaultSubCategory == nil) {
		return nil, nil, nil, NewInvalidRequestError("默认类型无效")
	}
	if req.DefaultCategory != nil && req.DefaultSubCategory != nil {
		category, subCategory := *req.DefaultCategory, *req.DefaultSubCategory
		if category != 0 || subCategory != 0 {
			if !validDefaultCategoryPair(s.sessionCategoryResolver, category, subCategory) {
				return nil, nil, nil, NewInvalidRequestError("默认类型无效")
			}
		}
		// Clean up legacy keys on every default-type update; clearing or the default
		// combination leaves them deleted, while other valid combinations are written below.
		deleteKeys = append(deleteKeys, model.UserSettingDefaultCategory, model.UserSettingDefaultSubCategory)
		if category != 0 || subCategory != 0 {
			if !isDefaultCategoryPair(category, subCategory) {
				updates = append(updates,
					model.UserSetting{SettingKey: model.UserSettingDefaultCategory, SettingValue: strconv.Itoa(category)},
					model.UserSetting{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: strconv.Itoa(subCategory)},
				)
			}
		}
	}
	if req.DefaultCost != nil {
		cost := *req.DefaultCost
		if !isValidDefaultCost(cost) {
			return nil, nil, nil, NewInvalidRequestError("默认花费需在 0-9999.99 元之间，最多两位小数")
		}
		cost = math.Round(cost*100) / 100
		// Normalize -0 and treat 0 as unset: delete the key instead of writing "0".
		if cost == 0 {
			cost = 0
		}
		// Always delete first to clean up legacy meaningless rows such as "0".
		deleteKeys = append(deleteKeys, model.UserSettingDefaultCost)
		if cost != 0 {
			updates = append(updates, model.UserSetting{SettingKey: model.UserSettingDefaultCost, SettingValue: strconv.FormatFloat(cost, 'f', -1, 64)})
		}
	}
	return updates, deleteKeys, texts, nil
}

func (s *UserSettingsService) Update(ctx context.Context, userID int64, req model.UpdateUserSettingsRequest) (model.UserSettingsResponse, error) {
	var result model.UserSettingsResponse
	updates, deleteKeys, texts, err := s.buildUpdate(req)
	if err != nil {
		return result, err
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return result, err
	}
	if user == nil {
		return result, ErrNotFound
	}
	if err := s.contentSecurity.CheckTexts(user.OpenID, texts...); err != nil {
		return result, err
	}
	err = s.userSettingRepo.Apply(ctx, userID, updates, deleteKeys, func(rows []model.UserSetting) error {
		var parseErr error
		result, parseErr = settingsResponse(rows, s.sessionCategoryResolver)
		return parseErr
	})
	return result, err
}
