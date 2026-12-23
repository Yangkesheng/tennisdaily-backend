package handler

import (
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

func TestUserSettingsHandlerUpdateValidationMessages(t *testing.T) {
	gin.SetMode(gin.TestMode)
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
	userSettingsService := service.NewUserSettingsService(nil, nil, nil, resolver)
	userSettingsHandler := NewUserSettingsHandler(userSettingsService)

	router := gin.New()
	router.PUT("/api/user-settings", func(c *gin.Context) {
		c.Set(middleware.CurrentUserIDKey, int64(1))
		userSettingsHandler.Update(c)
	})

	cases := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{"only category", `{"defaultCategory":3}`, "默认类型无效"},
		{"only sub category", `{"defaultSubCategory":1}`, "默认类型无效"},
		{"invalid combination", `{"defaultCategory":1,"defaultSubCategory":3}`, "默认类型无效"},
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
