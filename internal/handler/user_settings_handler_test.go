package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tennisdaily-backend/internal/config"
	"tennisdaily-backend/internal/middleware"
	"tennisdaily-backend/internal/model"
	"tennisdaily-backend/internal/service"

	"github.com/gin-gonic/gin"
)

func newTestUserSettingsResolver(t *testing.T) *config.SessionCategoryResolver {
	t.Helper()
	resolver, err := config.NewSessionCategoryResolver(config.SessionEnumsConfig{
		Categories: []config.SessionCategoryConfig{
			{
				Value: int16(model.SessionCategoryDaily),
				Label: "日常球局",
				SubCategories: []config.SessionSubCategoryConfig{
					{Value: int16(model.SessionSubCategorySingles), Label: "打单"},
					{Value: int16(model.SessionSubCategoryDoubles), Label: "双打"},
				},
			},
			{
				Value: int16(model.SessionCategoryMatch),
				Label: "比赛",
				SubCategories: []config.SessionSubCategoryConfig{
					{Value: int16(model.SessionSubCategorySingles), Label: "单打"},
					{Value: int16(model.SessionSubCategoryDoubles), Label: "双打"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	return resolver
}

type handlerFakeSettingsStore struct {
	rows map[int64]map[int16]model.UserSetting
}

func newHandlerFakeSettingsStore() *handlerFakeSettingsStore {
	return &handlerFakeSettingsStore{rows: make(map[int64]map[int16]model.UserSetting)}
}

func (f *handlerFakeSettingsStore) seed(userID int64, values map[int16]string) {
	if f.rows[userID] == nil {
		f.rows[userID] = make(map[int16]model.UserSetting, len(values))
	}
	var id int64
	for _, row := range f.rows[userID] {
		if row.ID > id {
			id = row.ID
		}
	}
	for key, value := range values {
		id++
		f.rows[userID][key] = model.UserSetting{ID: id, UserID: userID, SettingKey: key, SettingValue: value}
	}
}

func (f *handlerFakeSettingsStore) ListByUser(ctx context.Context, userID int64) ([]model.UserSetting, error) {
	rows := make([]model.UserSetting, 0, len(f.rows[userID]))
	for _, row := range f.rows[userID] {
		rows = append(rows, row)
	}
	return rows, nil
}

func (f *handlerFakeSettingsStore) Apply(ctx context.Context, userID int64, updates []model.UserSetting, deleteKeys []int16, validate func([]model.UserSetting) error) error {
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
		f.rows[userID][update.SettingKey] = update
	}
	rows := make([]model.UserSetting, 0, len(f.rows[userID]))
	for _, row := range f.rows[userID] {
		rows = append(rows, row)
	}
	return validate(rows)
}

func (f *handlerFakeSettingsStore) activeValues(userID int64) map[int16]string {
	result := make(map[int16]string, len(f.rows[userID]))
	for key, row := range f.rows[userID] {
		result[key] = row.SettingValue
	}
	return result
}

type handlerFakeUserLookup struct{}

func (handlerFakeUserLookup) FindByID(id int64) (*model.User, error) {
	return &model.User{ID: id, OpenID: "test-openid"}, nil
}

func newUserSettingsTestRouter(t *testing.T, store service.UserSettingStore, resolver *config.SessionCategoryResolver) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	userSettingsService := service.NewUserSettingsService(store, handlerFakeUserLookup{}, nil, resolver)
	userSettingsHandler := NewUserSettingsHandler(userSettingsService)
	router := gin.New()
	withUser := func(c *gin.Context) {
		c.Set(middleware.CurrentUserIDKey, int64(1))
		c.Next()
	}
	router.GET("/api/user-settings", withUser, userSettingsHandler.Get)
	router.PUT("/api/user-settings", withUser, userSettingsHandler.Update)
	return router
}

func TestUserSettingsHandlerUpdateValidationMessages(t *testing.T) {
	resolver := newTestUserSettingsResolver(t)
	router := newUserSettingsTestRouter(t, nil, resolver)

	cases := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{"only category", `{"defaultCategory":3}`, "默认类型无效"},
		{"only sub category", `{"defaultSubCategory":1}`, "默认类型无效"},
		{"invalid combination", `{"defaultCategory":1,"defaultSubCategory":3}`, "默认类型无效"},
		{"partial clear", `{"defaultCategory":0}`, "默认类型无效"},
		{"cost over max", `{"defaultCost":10000}`, "默认花费需在 0-9999.99 元之间，最多两位小数"},
		{"cost three decimals", `{"defaultCost":12.345}`, "默认花费需在 0-9999.99 元之间，最多两位小数"},
		{"cost negative", `{"defaultCost":-1}`, "默认花费需在 0-9999.99 元之间，最多两位小数"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPut, "/api/user-settings", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400, body=%s", recorder.Code, recorder.Body.String())
			}
			var body struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Code != 40001 || body.Message != tc.wantMsg {
				t.Fatalf("response = %#v, want message %q", body, tc.wantMsg)
			}
		})
	}
}

func TestUserSettingsHandlerGetsLegacyPreferencesAsUnset(t *testing.T) {
	resolver := newTestUserSettingsResolver(t)
	cases := []struct {
		name         string
		values       map[int16]string
		wantCategory int
		wantSub      int
		wantCost     float64
	}{
		{
			name: "legacy zero rows",
			values: map[int16]string{
				model.UserSettingDefaultCategory:    "0",
				model.UserSettingDefaultSubCategory: "0",
				model.UserSettingDefaultCost:        "0",
			},
		},
		{
			name: "default combination row",
			values: map[int16]string{
				model.UserSettingDefaultCategory:    "1",
				model.UserSettingDefaultSubCategory: "2",
			},
		},
		{
			name: "invalid stored combination and cost",
			values: map[int16]string{
				model.UserSettingDefaultCategory:    "2",
				model.UserSettingDefaultSubCategory: "1",
				model.UserSettingDefaultCost:        "12.345",
			},
		},
		{
			name: "valid preferences",
			values: map[int16]string{
				model.UserSettingDefaultCategory:    "3",
				model.UserSettingDefaultSubCategory: "1",
				model.UserSettingDefaultCost:        "80.5",
			},
			wantCategory: 3,
			wantSub:      1,
			wantCost:     80.5,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newHandlerFakeSettingsStore()
			store.seed(1, tc.values)
			router := newUserSettingsTestRouter(t, store, resolver)

			request := httptest.NewRequest(http.MethodGet, "/api/user-settings", nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200, body=%s", recorder.Code, recorder.Body.String())
			}
			var body struct {
				Code int                        `json:"code"`
				Data model.UserSettingsResponse `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Code != 0 || body.Data.DefaultCategory != tc.wantCategory ||
				body.Data.DefaultSubCategory != tc.wantSub || body.Data.DefaultCost != tc.wantCost {
				t.Fatalf("response = %#v, want category=%d sub=%d cost=%v", body, tc.wantCategory, tc.wantSub, tc.wantCost)
			}
		})
	}
}

func TestUserSettingsHandlerUpdateClearsAndPersistsPreferences(t *testing.T) {
	resolver := newTestUserSettingsResolver(t)
	put := func(t *testing.T, router *gin.Engine, body string) (int, model.UserSettingsResponse) {
		t.Helper()
		request := httptest.NewRequest(http.MethodPut, "/api/user-settings", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		var response struct {
			Code    int                        `json:"code"`
			Message string                     `json:"message"`
			Data    model.UserSettingsResponse `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
			t.Fatalf("decode response: %v body=%s", err, recorder.Body.String())
		}
		if recorder.Code != http.StatusOK && response.Message != "" {
			t.Logf("error message: %s", response.Message)
		}
		return recorder.Code, response.Data
	}

	t.Run("clear deletes keys 5/6/7 and keeps other preferences", func(t *testing.T) {
		store := newHandlerFakeSettingsStore()
		store.seed(1, map[int16]string{
			model.UserSettingSignature:              "旧签名",
			model.UserSettingDefaultDurationMinutes: "120",
			model.UserSettingDefaultCategory:        "0",
			model.UserSettingDefaultSubCategory:     "0",
			model.UserSettingDefaultCost:            "0",
		})
		router := newUserSettingsTestRouter(t, store, resolver)

		status, data := put(t, router, `{"defaultCategory":0,"defaultSubCategory":0,"defaultCost":0}`)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		if data.DefaultCategory != 0 || data.DefaultSubCategory != 0 || data.DefaultCost != 0 {
			t.Fatalf("unexpected response: %#v", data)
		}
		if data.Signature != "旧签名" || data.DefaultDurationMinutes != 120 {
			t.Fatalf("unrelated preferences changed: %#v", data)
		}
		values := store.activeValues(1)
		for _, key := range []int16{
			model.UserSettingDefaultCategory,
			model.UserSettingDefaultSubCategory,
			model.UserSettingDefaultCost,
		} {
			if _, ok := values[key]; ok {
				t.Fatalf("key %d should be deleted, got %q", key, values[key])
			}
		}
		if values[model.UserSettingSignature] != "旧签名" || values[model.UserSettingDefaultDurationMinutes] != "120" {
			t.Fatalf("unrelated keys modified: %#v", values)
		}
	})

	t.Run("default combination is normalized to deletion", func(t *testing.T) {
		store := newHandlerFakeSettingsStore()
		store.seed(1, map[int16]string{
			model.UserSettingDefaultCategory:    "3",
			model.UserSettingDefaultSubCategory: "1",
		})
		router := newUserSettingsTestRouter(t, store, resolver)

		status, data := put(t, router, `{"defaultCategory":1,"defaultSubCategory":2}`)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		if data.DefaultCategory != 0 || data.DefaultSubCategory != 0 {
			t.Fatalf("unexpected response: %#v", data)
		}
		if values := store.activeValues(1); len(values) != 0 {
			t.Fatalf("default combination should leave no rows: %#v", values)
		}
	})

	t.Run("valid preferences are stored", func(t *testing.T) {
		store := newHandlerFakeSettingsStore()
		router := newUserSettingsTestRouter(t, store, resolver)

		status, data := put(t, router, `{"defaultCategory":3,"defaultSubCategory":1,"defaultCost":80.5}`)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		if data.DefaultCategory != 3 || data.DefaultSubCategory != 1 || data.DefaultCost != 80.5 {
			t.Fatalf("unexpected response: %#v", data)
		}
		values := store.activeValues(1)
		if values[model.UserSettingDefaultCategory] != "3" ||
			values[model.UserSettingDefaultSubCategory] != "1" ||
			values[model.UserSettingDefaultCost] != "80.5" {
			t.Fatalf("unexpected stored values: %#v", values)
		}
	})
}
