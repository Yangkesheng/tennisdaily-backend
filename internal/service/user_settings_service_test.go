package service

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"tennisdaily-backend/internal/config"
	"tennisdaily-backend/internal/model"
)

func intPtr(v int) *int {
	return &v
}

func floatPtr(v float64) *float64 {
	return &v
}

func updatesByKey(updates []model.UserSetting) map[int16]string {
	result := make(map[int16]string, len(updates))
	for _, update := range updates {
		result[update.SettingKey] = update.SettingValue
	}
	return result
}

func newTestUserSettingsService(resolver *config.SessionCategoryResolver) *UserSettingsService {
	return NewUserSettingsService(nil, nil, nil, resolver)
}

func TestUpdateUserSettingsRequestPresence(t *testing.T) {
	var empty model.UpdateUserSettingsRequest
	if err := json.Unmarshal([]byte(`{}`), &empty); err != nil {
		t.Fatalf("unmarshal empty: %v", err)
	}
	if empty.DefaultCategory != nil || empty.DefaultSubCategory != nil || empty.DefaultCost != nil {
		t.Fatal("absent fields should stay nil")
	}

	var zeros model.UpdateUserSettingsRequest
	if err := json.Unmarshal([]byte(`{"defaultCategory":0,"defaultSubCategory":0,"defaultCost":0}`), &zeros); err != nil {
		t.Fatalf("unmarshal zeros: %v", err)
	}
	if zeros.DefaultCategory == nil || *zeros.DefaultCategory != 0 ||
		zeros.DefaultSubCategory == nil || *zeros.DefaultSubCategory != 0 ||
		zeros.DefaultCost == nil || *zeros.DefaultCost != 0 {
		t.Fatal("explicit zeros should be present")
	}

	var values model.UpdateUserSettingsRequest
	if err := json.Unmarshal([]byte(`{"defaultCategory":3,"defaultSubCategory":1,"defaultCost":80.5}`), &values); err != nil {
		t.Fatalf("unmarshal values: %v", err)
	}
	if values.DefaultCategory == nil || *values.DefaultCategory != 3 ||
		values.DefaultSubCategory == nil || *values.DefaultSubCategory != 1 ||
		values.DefaultCost == nil || *values.DefaultCost != 80.5 {
		t.Fatal("values not decoded")
	}

	for _, body := range []string{
		`{"defaultCategory":null}`,
		`{"defaultSubCategory":null}`,
		`{"defaultCost":null}`,
	} {
		var req model.UpdateUserSettingsRequest
		if err := json.Unmarshal([]byte(body), &req); err == nil {
			t.Fatalf("null accepted for %s", body)
		}
	}

	var existing model.UpdateUserSettingsRequest
	if err := json.Unmarshal([]byte(`{"signature":null,"defaultDurationMinutes":null}`), &existing); err != nil {
		t.Fatalf("existing nullable fields changed behavior: %v", err)
	}
	if existing.Signature != nil || existing.DefaultDurationMinutes != nil {
		t.Fatal("existing null fields should stay nil")
	}
}

func TestBuildUpdateDefaultCategory(t *testing.T) {
	resolver := newTestSessionCategoryResolver(t)
	svc := newTestUserSettingsService(resolver)

	validCases := []struct {
		name     string
		category int
		sub      int
		wantCat  string
		wantSub  string
	}{
		{"daily singles", int(model.SessionCategoryDaily), int(model.SessionSubCategorySingles), "1", "1"},
		{"daily doubles", int(model.SessionCategoryDaily), int(model.SessionSubCategoryDoubles), "1", "2"},
		{"training serve", int(model.SessionCategoryTraining), int(model.SessionSubCategoryServe), "2", "3"},
		{"match singles", int(model.SessionCategoryMatch), int(model.SessionSubCategorySingles), "3", "1"},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			updates, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{
				DefaultCategory:    intPtr(tc.category),
				DefaultSubCategory: intPtr(tc.sub),
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := updatesByKey(updates)
			if got[model.UserSettingDefaultCategory] != tc.wantCat || got[model.UserSettingDefaultSubCategory] != tc.wantSub {
				t.Fatalf("unexpected stored values: %#v", got)
			}
		})
	}

	clearUpdates, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{
		DefaultCategory:    intPtr(0),
		DefaultSubCategory: intPtr(0),
	})
	if err != nil {
		t.Fatalf("clear failed: %v", err)
	}
	cleared := updatesByKey(clearUpdates)
	if cleared[model.UserSettingDefaultCategory] != "0" || cleared[model.UserSettingDefaultSubCategory] != "0" {
		t.Fatalf("clear should persist zeros: %#v", cleared)
	}

	none, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{})
	if err != nil {
		t.Fatalf("empty request failed: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("unset fields should not modify: %#v", none)
	}

	invalidCases := []struct {
		name     string
		category *int
		sub      *int
		resolver *config.SessionCategoryResolver
	}{
		{"only category", intPtr(1), nil, resolver},
		{"only sub category", nil, intPtr(1), resolver},
		{"only zero category", intPtr(0), nil, resolver},
		{"only zero sub category", nil, intPtr(0), resolver},
		{"invalid combination", intPtr(1), intPtr(3), resolver},
		{"zero category nonzero sub", intPtr(0), intPtr(1), resolver},
		{"nonzero category zero sub", intPtr(1), intPtr(0), resolver},
		{"unknown category", intPtr(99), intPtr(1), resolver},
		{"unknown sub category", intPtr(1), intPtr(99), resolver},
		{"negative values", intPtr(-1), intPtr(-1), resolver},
		{"int16 overflow category", intPtr(65537), intPtr(1), resolver},
		{"int16 overflow sub category", intPtr(1), intPtr(65537), resolver},
		{"missing resolver", intPtr(1), intPtr(1), nil},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			testSvc := newTestUserSettingsService(tc.resolver)
			_, _, err := testSvc.buildUpdate(model.UpdateUserSettingsRequest{
				DefaultCategory:    tc.category,
				DefaultSubCategory: tc.sub,
			})
			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest, got %v", err)
			}
			if got := InvalidRequestMessage(err); got != "默认类型无效" {
				t.Fatalf("unexpected message %q", got)
			}
		})
	}

	// Clearing does not require a resolver because 0/0 is always valid.
	clearWithoutResolver := newTestUserSettingsService(nil)
	if _, _, err := clearWithoutResolver.buildUpdate(model.UpdateUserSettingsRequest{
		DefaultCategory:    intPtr(0),
		DefaultSubCategory: intPtr(0),
	}); err != nil {
		t.Fatalf("clear without resolver failed: %v", err)
	}
}

func TestBuildUpdateDefaultCost(t *testing.T) {
	svc := newTestUserSettingsService(newTestSessionCategoryResolver(t))

	validCases := []struct {
		value float64
		want  string
	}{
		{0, "0"},
		{50, "50"},
		{80.5, "80.5"},
		{0.01, "0.01"},
		{9999.99, "9999.99"},
		{math.Copysign(0, -1), "0"},
	}
	for _, tc := range validCases {
		updates, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultCost: floatPtr(tc.value)})
		if err != nil {
			t.Fatalf("value %v failed: %v", tc.value, err)
		}
		got := updatesByKey(updates)
		if got[model.UserSettingDefaultCost] != tc.want {
			t.Fatalf("value %v stored as %q, want %q", tc.value, got[model.UserSettingDefaultCost], tc.want)
		}
	}

	none, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{})
	if err != nil || len(none) != 0 {
		t.Fatalf("unset cost should not modify: updates=%#v err=%v", none, err)
	}

	invalidCases := []float64{-0.01, -1, 10000, 9999.991, 12.345, 0.001, math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, value := range invalidCases {
		_, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultCost: floatPtr(value)})
		if !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("value %v expected ErrInvalidRequest, got %v", value, err)
		}
		if got := InvalidRequestMessage(err); got != "默认花费需在 0-9999.99 元之间，最多两位小数" {
			t.Fatalf("value %v unexpected message %q", value, got)
		}
	}
}

func TestBuildUpdateExistingSettingsUnchanged(t *testing.T) {
	svc := newTestUserSettingsService(newTestSessionCategoryResolver(t))

	updates, texts, err := svc.buildUpdate(model.UpdateUserSettingsRequest{Signature: strPtr("底线抽球爱好者")})
	if err != nil {
		t.Fatalf("signature update failed: %v", err)
	}
	if updatesByKey(updates)[model.UserSettingSignature] != "底线抽球爱好者" || len(texts) != 1 || texts[0] != "底线抽球爱好者" {
		t.Fatalf("unexpected signature result: updates=%#v texts=%#v", updates, texts)
	}
	if _, ok := updatesByKey(updates)[model.UserSettingDefaultCategory]; ok {
		t.Fatal("signature update should not touch default category")
	}
	if _, ok := updatesByKey(updates)[model.UserSettingDefaultCost]; ok {
		t.Fatal("signature update should not touch default cost")
	}

	_, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{Signature: strPtr(strings.Repeat("a", maxSignatureLength+1))})
	if !errors.Is(err, ErrInvalidRequest) || InvalidRequestMessage(err) != "个性签名最多 30 字" {
		t.Fatalf("long signature not rejected: %v", err)
	}

	for _, value := range []int{29, 601} {
		_, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultDurationMinutes: intPtr(value)})
		if !errors.Is(err, ErrInvalidRequest) || InvalidRequestMessage(err) != "默认时长需在 30-600 分钟之间" {
			t.Fatalf("duration %d not rejected: %v", value, err)
		}
	}
	updates, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultDurationMinutes: intPtr(120)})
	if err != nil || updatesByKey(updates)[model.UserSettingDefaultDurationMinutes] != "120" {
		t.Fatalf("duration update failed: %#v err=%v", updates, err)
	}
	updates, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultDurationMinutes: intPtr(0)})
	if err != nil || updatesByKey(updates)[model.UserSettingDefaultDurationMinutes] != "0" {
		t.Fatalf("duration clear failed: %#v err=%v", updates, err)
	}

	_, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultCourtName: strPtr("奥森网球场")})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("court without location should fail, got %v", err)
	}
}

func strPtr(v string) *string {
	return &v
}

func TestSettingsResponseDefaultPreferences(t *testing.T) {
	resolver := newTestSessionCategoryResolver(t)

	valid, err := settingsResponse([]model.UserSetting{
		{SettingKey: model.UserSettingSignature, SettingValue: "底线抽球爱好者"},
		{SettingKey: model.UserSettingDefaultCourtName, SettingValue: "奥森网球场"},
		{SettingKey: model.UserSettingDefaultDurationMinutes, SettingValue: "120"},
		{SettingKey: model.UserSettingDefaultCategory, SettingValue: "3"},
		{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		{SettingKey: model.UserSettingDefaultCost, SettingValue: "80.5"},
	}, resolver)
	if err != nil {
		t.Fatalf("valid settings failed: %v", err)
	}
	if valid.Signature != "底线抽球爱好者" || valid.DefaultCourtName != "奥森网球场" || valid.DefaultDurationMinutes != 120 {
		t.Fatalf("existing settings changed: %#v", valid)
	}
	if valid.DefaultCategory != 3 || valid.DefaultSubCategory != 1 || valid.DefaultCost != 80.5 {
		t.Fatalf("new settings not parsed: %#v", valid)
	}

	degradedCases := []struct {
		name     string
		rows     []model.UserSetting
		wantCat  int
		wantSub  int
		wantCost float64
	}{
		{"explicit unset", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "0"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "0"},
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "0"},
		}, 0, 0, 0},
		{"invalid category combination", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "2"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		}, 0, 0, 0},
		{"only category stored", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "3"},
		}, 0, 0, 0},
		{"only sub category stored", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		}, 0, 0, 0},
		{"corrupt category", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "abc"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		}, 0, 0, 0},
		{"corrupt sub category", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "3"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: ""},
		}, 0, 0, 0},
		{"overflow category", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "65537"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		}, 0, 0, 0},
		{"zero category nonzero sub", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "0"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		}, 0, 0, 0},
		{"corrupt cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "3"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "abc"},
		}, 3, 1, 0},
		{"negative cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "-1"},
		}, 0, 0, 0},
		{"too large cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "10000"},
		}, 0, 0, 0},
		{"three decimal cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "12.345"},
		}, 0, 0, 0},
		{"non finite cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "NaN"},
		}, 0, 0, 0},
		{"infinite cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "Inf"},
		}, 0, 0, 0},
		{"empty cost", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCost, SettingValue: ""},
		}, 0, 0, 0},
	}
	for _, tc := range degradedCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := settingsResponse(tc.rows, resolver)
			if err != nil {
				t.Fatalf("stored invalid value must not fail: %v", err)
			}
			if got.DefaultCategory != tc.wantCat || got.DefaultSubCategory != tc.wantSub || got.DefaultCost != tc.wantCost {
				t.Fatalf("unexpected degraded response: %#v", got)
			}
		})
	}

	noResolver, err := settingsResponse([]model.UserSetting{
		{SettingKey: model.UserSettingDefaultCategory, SettingValue: "3"},
		{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "1"},
		{SettingKey: model.UserSettingDefaultCost, SettingValue: "80"},
	}, nil)
	if err != nil {
		t.Fatalf("nil resolver should not fail: %v", err)
	}
	if noResolver.DefaultCategory != 0 || noResolver.DefaultSubCategory != 0 || noResolver.DefaultCost != 80 {
		t.Fatalf("unexpected nil resolver response: %#v", noResolver)
	}
}
