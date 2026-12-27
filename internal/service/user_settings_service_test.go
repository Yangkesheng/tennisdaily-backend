package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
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

func keySet(keys []int16) map[int16]bool {
	result := make(map[int16]bool, len(keys))
	for _, key := range keys {
		result[key] = true
	}
	return result
}

func newTestUserSettingsService(resolver *config.SessionCategoryResolver) *UserSettingsService {
	return NewUserSettingsService(nil, nil, nil, resolver)
}

type fakeUserSettingStore struct {
	rows           map[int64]map[int16]model.UserSetting
	nextID         int64
	applyCalls     int
	lastDeleteKeys []int16
	lastUpdates    []model.UserSetting
}

func newFakeUserSettingStore() *fakeUserSettingStore {
	return &fakeUserSettingStore{rows: make(map[int64]map[int16]model.UserSetting)}
}

func (f *fakeUserSettingStore) seed(userID int64, values map[int16]string) {
	if f.rows[userID] == nil {
		f.rows[userID] = make(map[int16]model.UserSetting, len(values))
	}
	for key, value := range values {
		f.nextID++
		f.rows[userID][key] = model.UserSetting{
			ID:           f.nextID,
			UserID:       userID,
			SettingKey:   key,
			SettingValue: value,
		}
	}
}

func (f *fakeUserSettingStore) ListByUser(ctx context.Context, userID int64) ([]model.UserSetting, error) {
	rows := make([]model.UserSetting, 0, len(f.rows[userID]))
	for _, row := range f.rows[userID] {
		rows = append(rows, row)
	}
	return rows, nil
}

// Apply mirrors the repository contract: delete keys first, then upsert updates,
// and pass the resulting active rows to validate.
func (f *fakeUserSettingStore) Apply(ctx context.Context, userID int64, updates []model.UserSetting, deleteKeys []int16, validate func([]model.UserSetting) error) error {
	f.applyCalls++
	f.lastDeleteKeys = append([]int16(nil), deleteKeys...)
	f.lastUpdates = append([]model.UserSetting(nil), updates...)
	if f.rows == nil {
		f.rows = make(map[int64]map[int16]model.UserSetting)
	}
	if f.rows[userID] == nil {
		f.rows[userID] = make(map[int16]model.UserSetting)
	}
	for _, key := range deleteKeys {
		delete(f.rows[userID], key)
	}
	for _, update := range updates {
		update.UserID = userID
		if existing, ok := f.rows[userID][update.SettingKey]; ok {
			existing.SettingValue = update.SettingValue
			f.rows[userID][update.SettingKey] = existing
			continue
		}
		f.nextID++
		update.ID = f.nextID
		f.rows[userID][update.SettingKey] = update
	}
	rows := make([]model.UserSetting, 0, len(f.rows[userID]))
	for _, row := range f.rows[userID] {
		rows = append(rows, row)
	}
	return validate(rows)
}

func (f *fakeUserSettingStore) activeValues(userID int64) map[int16]string {
	result := make(map[int16]string, len(f.rows[userID]))
	for key, row := range f.rows[userID] {
		result[key] = row.SettingValue
	}
	return result
}

type fakeUserLookup struct{}

func (fakeUserLookup) FindByID(id int64) (*model.User, error) {
	return &model.User{ID: id, OpenID: "test-openid"}, nil
}

func newTestUserSettingsServiceWithStore(store UserSettingStore, resolver *config.SessionCategoryResolver) *UserSettingsService {
	return NewUserSettingsService(store, fakeUserLookup{}, nil, resolver)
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
		{"training serve", int(model.SessionCategoryTraining), int(model.SessionSubCategoryServe), "2", "3"},
		{"match singles", int(model.SessionCategoryMatch), int(model.SessionSubCategorySingles), "3", "1"},
		{"match doubles", int(model.SessionCategoryMatch), int(model.SessionSubCategoryDoubles), "3", "2"},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			updates, deleteKeys, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{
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
			deleted := keySet(deleteKeys)
			if !deleted[model.UserSettingDefaultCategory] || !deleted[model.UserSettingDefaultSubCategory] {
				t.Fatalf("keys 5/6 should be cleaned before upsert: %#v", deleteKeys)
			}
		})
	}

	clearCases := []struct {
		name     string
		category int
		sub      int
	}{
		{"clear zeros", 0, 0},
		{"default daily doubles normalized", int(model.SessionCategoryDaily), int(model.SessionSubCategoryDoubles)},
	}
	for _, tc := range clearCases {
		t.Run(tc.name, func(t *testing.T) {
			updates, deleteKeys, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{
				DefaultCategory:    intPtr(tc.category),
				DefaultSubCategory: intPtr(tc.sub),
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := updatesByKey(updates)
			if _, ok := got[model.UserSettingDefaultCategory]; ok {
				t.Fatalf("key 5 must not be written: %#v", got)
			}
			if _, ok := got[model.UserSettingDefaultSubCategory]; ok {
				t.Fatalf("key 6 must not be written: %#v", got)
			}
			deleted := keySet(deleteKeys)
			if !deleted[model.UserSettingDefaultCategory] || !deleted[model.UserSettingDefaultSubCategory] {
				t.Fatalf("keys 5/6 should be deleted: %#v", deleteKeys)
			}
		})
	}

	none, deleteKeys, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{})
	if err != nil {
		t.Fatalf("empty request failed: %v", err)
	}
	if len(none) != 0 || len(deleteKeys) != 0 {
		t.Fatalf("unset fields should not modify: updates=%#v deletes=%#v", none, deleteKeys)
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
			_, _, _, err := testSvc.buildUpdate(model.UpdateUserSettingsRequest{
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
	if _, _, _, err := clearWithoutResolver.buildUpdate(model.UpdateUserSettingsRequest{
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
		{0, ""},
		{math.Copysign(0, -1), ""},
		{50, "50"},
		{80.5, "80.5"},
		{0.01, "0.01"},
		{9999.99, "9999.99"},
	}
	for _, tc := range validCases {
		updates, deleteKeys, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultCost: floatPtr(tc.value)})
		if err != nil {
			t.Fatalf("value %v failed: %v", tc.value, err)
		}
		got := updatesByKey(updates)
		stored, hasUpdate := got[model.UserSettingDefaultCost]
		if tc.want == "" {
			if hasUpdate {
				t.Fatalf("value %v must delete key 7 instead of writing %q", tc.value, stored)
			}
		} else if !hasUpdate || stored != tc.want {
			t.Fatalf("value %v stored as %q (present=%v), want %q", tc.value, stored, hasUpdate, tc.want)
		}
		if !keySet(deleteKeys)[model.UserSettingDefaultCost] {
			t.Fatalf("value %v should clean key 7 first: %#v", tc.value, deleteKeys)
		}
	}

	none, deleteKeys, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{})
	if err != nil || len(none) != 0 || len(deleteKeys) != 0 {
		t.Fatalf("unset cost should not modify: updates=%#v deletes=%#v err=%v", none, deleteKeys, err)
	}

	invalidCases := []float64{-0.01, -1, 10000, 9999.991, 12.345, 0.001, math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, value := range invalidCases {
		_, _, _, err := svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultCost: floatPtr(value)})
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

	updates, deleteKeys, texts, err := svc.buildUpdate(model.UpdateUserSettingsRequest{Signature: strPtr("底线抽球爱好者")})
	if err != nil {
		t.Fatalf("signature update failed: %v", err)
	}
	if updatesByKey(updates)[model.UserSettingSignature] != "底线抽球爱好者" || len(texts) != 1 || texts[0] != "底线抽球爱好者" {
		t.Fatalf("unexpected signature result: updates=%#v texts=%#v", updates, texts)
	}
	if len(deleteKeys) != 0 {
		t.Fatalf("signature update should not delete default preferences: %#v", deleteKeys)
	}
	if _, ok := updatesByKey(updates)[model.UserSettingDefaultCategory]; ok {
		t.Fatal("signature update should not touch default category")
	}
	if _, ok := updatesByKey(updates)[model.UserSettingDefaultCost]; ok {
		t.Fatal("signature update should not touch default cost")
	}

	_, _, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{Signature: strPtr(strings.Repeat("a", maxSignatureLength+1))})
	if !errors.Is(err, ErrInvalidRequest) || InvalidRequestMessage(err) != "个性签名最多 30 字" {
		t.Fatalf("long signature not rejected: %v", err)
	}

	for _, value := range []int{29, 601} {
		_, _, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultDurationMinutes: intPtr(value)})
		if !errors.Is(err, ErrInvalidRequest) || InvalidRequestMessage(err) != "默认时长需在 30-600 分钟之间" {
			t.Fatalf("duration %d not rejected: %v", value, err)
		}
	}
	updates, deleteKeys, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultDurationMinutes: intPtr(120)})
	if err != nil || updatesByKey(updates)[model.UserSettingDefaultDurationMinutes] != "120" || len(deleteKeys) != 0 {
		t.Fatalf("duration update failed: %#v deletes=%#v err=%v", updates, deleteKeys, err)
	}
	updates, _, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultDurationMinutes: intPtr(0)})
	if err != nil || updatesByKey(updates)[model.UserSettingDefaultDurationMinutes] != "0" {
		t.Fatalf("duration clear failed: %#v err=%v", updates, err)
	}

	_, _, _, err = svc.buildUpdate(model.UpdateUserSettingsRequest{DefaultCourtName: strPtr("奥森网球场")})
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

	otherValidPairs := []struct {
		name     string
		category int
		sub      int
	}{
		{"daily singles", 1, 1},
		{"training serve", 2, 3},
		{"match doubles", 3, 2},
	}
	for _, tc := range otherValidPairs {
		t.Run(tc.name, func(t *testing.T) {
			got, err := settingsResponse([]model.UserSetting{
				{SettingKey: model.UserSettingDefaultCategory, SettingValue: strconv.Itoa(tc.category)},
				{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: strconv.Itoa(tc.sub)},
			}, resolver)
			if err != nil {
				t.Fatalf("valid pair failed: %v", err)
			}
			if got.DefaultCategory != tc.category || got.DefaultSubCategory != tc.sub {
				t.Fatalf("unexpected pair response: %#v", got)
			}
		})
	}

	degradedCases := []struct {
		name     string
		rows     []model.UserSetting
		wantCat  int
		wantSub  int
		wantCost float64
	}{
		{"missing keys", []model.UserSetting{}, 0, 0, 0},
		{"explicit unset", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "0"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "0"},
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "0"},
		}, 0, 0, 0},
		{"default combination stored", []model.UserSetting{
			{SettingKey: model.UserSettingDefaultCategory, SettingValue: "1"},
			{SettingKey: model.UserSettingDefaultSubCategory, SettingValue: "2"},
			{SettingKey: model.UserSettingDefaultCost, SettingValue: "0.00"},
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

func TestUpdateUserSettingsDeletesDefaultPreferencesInsteadOfWritingZero(t *testing.T) {
	resolver := newTestSessionCategoryResolver(t)
	store := newFakeUserSettingStore()
	store.seed(1, map[int16]string{
		model.UserSettingSignature:              "旧签名",
		model.UserSettingDefaultDurationMinutes: "120",
		model.UserSettingDefaultCategory:        "0",
		model.UserSettingDefaultSubCategory:     "0",
		model.UserSettingDefaultCost:            "0",
	})
	svc := newTestUserSettingsServiceWithStore(store, resolver)

	got, err := svc.Update(context.Background(), 1, model.UpdateUserSettingsRequest{
		DefaultCategory:    intPtr(0),
		DefaultSubCategory: intPtr(0),
		DefaultCost:        floatPtr(0),
	})
	if err != nil {
		t.Fatalf("clear failed: %v", err)
	}
	if got.DefaultCategory != 0 || got.DefaultSubCategory != 0 || got.DefaultCost != 0 {
		t.Fatalf("cleared preferences should read as unset: %#v", got)
	}
	if got.Signature != "旧签名" || got.DefaultDurationMinutes != 120 {
		t.Fatalf("unrelated preferences changed: %#v", got)
	}

	values := store.activeValues(1)
	for _, key := range []int16{
		model.UserSettingDefaultCategory,
		model.UserSettingDefaultSubCategory,
		model.UserSettingDefaultCost,
	} {
		if _, ok := values[key]; ok {
			t.Fatalf("key %d should have no active row, got %q", key, values[key])
		}
	}
	if values[model.UserSettingSignature] != "旧签名" || values[model.UserSettingDefaultDurationMinutes] != "120" {
		t.Fatalf("unrelated keys modified: %#v", values)
	}
	if store.applyCalls != 1 || len(store.lastUpdates) != 0 {
		t.Fatalf("clear should only delete, calls=%d updates=%#v", store.applyCalls, store.lastUpdates)
	}
	deleted := keySet(store.lastDeleteKeys)
	for _, key := range []int16{
		model.UserSettingDefaultCategory,
		model.UserSettingDefaultSubCategory,
		model.UserSettingDefaultCost,
	} {
		if !deleted[key] {
			t.Fatalf("key %d should be scheduled for deletion: %#v", key, store.lastDeleteKeys)
		}
	}
}

func TestUpdateUserSettingsCleansLegacyPreferencesOnNextUpdate(t *testing.T) {
	resolver := newTestSessionCategoryResolver(t)

	t.Run("replace stale type and cost", func(t *testing.T) {
		store := newFakeUserSettingStore()
		store.seed(1, map[int16]string{
			model.UserSettingDefaultCategory:    "0",
			model.UserSettingDefaultSubCategory: "0",
			model.UserSettingDefaultCost:        "12.345",
		})
		svc := newTestUserSettingsServiceWithStore(store, resolver)

		before, err := svc.Get(context.Background(), 1)
		if err != nil || before.DefaultCategory != 0 || before.DefaultSubCategory != 0 || before.DefaultCost != 0 {
			t.Fatalf("legacy rows should read as unset: %#v err=%v", before, err)
		}

		got, err := svc.Update(context.Background(), 1, model.UpdateUserSettingsRequest{
			DefaultCategory:    intPtr(int(model.SessionCategoryMatch)),
			DefaultSubCategory: intPtr(int(model.SessionSubCategorySingles)),
			DefaultCost:        floatPtr(80.5),
		})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got.DefaultCategory != 3 || got.DefaultSubCategory != 1 || got.DefaultCost != 80.5 {
			t.Fatalf("unexpected response: %#v", got)
		}
		values := store.activeValues(1)
		if len(values) != 3 ||
			values[model.UserSettingDefaultCategory] != "3" ||
			values[model.UserSettingDefaultSubCategory] != "1" ||
			values[model.UserSettingDefaultCost] != "80.5" {
			t.Fatalf("stale rows not cleaned: %#v", values)
		}
	})

	t.Run("default combination removes stored custom type", func(t *testing.T) {
		store := newFakeUserSettingStore()
		store.seed(1, map[int16]string{
			model.UserSettingDefaultCategory:    "3",
			model.UserSettingDefaultSubCategory: "1",
			model.UserSettingDefaultCost:        "80",
		})
		svc := newTestUserSettingsServiceWithStore(store, resolver)

		got, err := svc.Update(context.Background(), 1, model.UpdateUserSettingsRequest{
			DefaultCategory:    intPtr(int(model.SessionCategoryDaily)),
			DefaultSubCategory: intPtr(int(model.SessionSubCategoryDoubles)),
			DefaultCost:        floatPtr(0),
		})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got.DefaultCategory != 0 || got.DefaultSubCategory != 0 || got.DefaultCost != 0 {
			t.Fatalf("default combination should read as unset: %#v", got)
		}
		if values := store.activeValues(1); len(values) != 0 {
			t.Fatalf("default combination and zero cost should leave no active rows: %#v", values)
		}
		if len(store.lastUpdates) != 0 {
			t.Fatalf("default combination and zero cost must not write rows: %#v", store.lastUpdates)
		}
	})

	t.Run("updating only cost keeps type and cleans stale cost", func(t *testing.T) {
		store := newFakeUserSettingStore()
		store.seed(1, map[int16]string{
			model.UserSettingDefaultCategory:    "3",
			model.UserSettingDefaultSubCategory: "1",
			model.UserSettingDefaultCost:        "0",
		})
		svc := newTestUserSettingsServiceWithStore(store, resolver)

		got, err := svc.Update(context.Background(), 1, model.UpdateUserSettingsRequest{DefaultCost: floatPtr(50)})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got.DefaultCategory != 3 || got.DefaultSubCategory != 1 || got.DefaultCost != 50 {
			t.Fatalf("unexpected response: %#v", got)
		}
		values := store.activeValues(1)
		if len(values) != 3 ||
			values[model.UserSettingDefaultCategory] != "3" ||
			values[model.UserSettingDefaultSubCategory] != "1" ||
			values[model.UserSettingDefaultCost] != "50" {
			t.Fatalf("unexpected rows: %#v", values)
		}
		if deleted := keySet(store.lastDeleteKeys); len(deleted) != 1 || !deleted[model.UserSettingDefaultCost] {
			t.Fatalf("only cost key should be cleaned: %#v", store.lastDeleteKeys)
		}
	})

	t.Run("clearing only type keeps cost", func(t *testing.T) {
		store := newFakeUserSettingStore()
		store.seed(1, map[int16]string{
			model.UserSettingDefaultCategory:    "3",
			model.UserSettingDefaultSubCategory: "1",
			model.UserSettingDefaultCost:        "80",
		})
		svc := newTestUserSettingsServiceWithStore(store, resolver)

		got, err := svc.Update(context.Background(), 1, model.UpdateUserSettingsRequest{
			DefaultCategory:    intPtr(0),
			DefaultSubCategory: intPtr(0),
		})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got.DefaultCategory != 0 || got.DefaultSubCategory != 0 || got.DefaultCost != 80 {
			t.Fatalf("unexpected response: %#v", got)
		}
		values := store.activeValues(1)
		if len(values) != 1 || values[model.UserSettingDefaultCost] != "80" {
			t.Fatalf("cost should be preserved: %#v", values)
		}
	})

	t.Run("updating unrelated fields does not touch legacy preference rows", func(t *testing.T) {
		store := newFakeUserSettingStore()
		store.seed(1, map[int16]string{
			model.UserSettingDefaultCategory:    "0",
			model.UserSettingDefaultSubCategory: "0",
			model.UserSettingDefaultCost:        "0",
		})
		svc := newTestUserSettingsServiceWithStore(store, resolver)

		got, err := svc.Update(context.Background(), 1, model.UpdateUserSettingsRequest{Signature: strPtr("新签名")})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got.Signature != "新签名" || got.DefaultCategory != 0 || got.DefaultSubCategory != 0 || got.DefaultCost != 0 {
			t.Fatalf("unexpected response: %#v", got)
		}
		if len(store.lastDeleteKeys) != 0 {
			t.Fatalf("unrelated update must not delete preference rows: %#v", store.lastDeleteKeys)
		}
		values := store.activeValues(1)
		if len(values) != 4 || values[model.UserSettingSignature] != "新签名" {
			t.Fatalf("legacy preference rows should stay untouched until their own update: %#v", values)
		}
	})
}
