package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tennisdaily-backend/internal/response"
	"tennisdaily-backend/internal/service"

	"github.com/gin-gonic/gin"
)

func TestHandleAuthErrorAccountConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/auth/phone-login", nil)

	handleAuthError(c, service.ErrAccountConflict)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("http status = %d, want %d", recorder.Code, http.StatusConflict)
	}
	var body response.Body
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Code != response.CodeConflict {
		t.Fatalf("response code = %d, want %d", body.Code, response.CodeConflict)
	}
	if body.Message != "账号绑定存在冲突，请联系管理员处理" {
		t.Fatalf("message = %q", body.Message)
	}
}

func TestWechatLoginRejectsMissingCodeWithFriendlyMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/auth/wechat-login", bytes.NewBufferString(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	h := NewAuthHandler(nil, nil)
	h.WechatLogin(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("http status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	var body response.Body
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Code != response.CodeInvalidRequest || body.Message != "登录参数不完整" {
		t.Fatalf("unexpected body = %+v", body)
	}
}

func TestHandleAuthErrorWechatLoginErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   int
		wantMsg    string
	}{
		{
			name:       "invalid wechat login code",
			err:        service.ErrWechatLoginCode,
			wantStatus: http.StatusBadRequest,
			wantCode:   response.CodeInvalidRequest,
			wantMsg:    "微信登录凭证无效，请重试",
		},
		{
			name:       "wechat service unavailable",
			err:        service.ErrWechatService,
			wantStatus: http.StatusBadGateway,
			wantCode:   response.CodeInternalError,
			wantMsg:    "微信服务暂时不可用，请稍后重试",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/auth/wechat-login", nil)

			handleAuthError(c, tc.err)

			if recorder.Code != tc.wantStatus {
				t.Fatalf("http status = %d, want %d", recorder.Code, tc.wantStatus)
			}
			var body response.Body
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Code != tc.wantCode || body.Message != tc.wantMsg {
				t.Fatalf("unexpected body = %+v, want code=%d msg=%q", body, tc.wantCode, tc.wantMsg)
			}
		})
	}
}
