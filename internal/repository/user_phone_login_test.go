package repository

import (
	"errors"
	"testing"

	"tennisdaily-backend/internal/model"
)

func TestDecidePhoneLogin(t *testing.T) {
	oldUser := model.User{ID: 10, OpenID: "openid-old", Nickname: "老用户"}
	phoneUser := model.User{ID: 20, Phone: "13800138000", OpenID: "openid-phone", Nickname: "手机号账号"}

	cases := []struct {
		name          string
		openIDUsers   []model.User
		phoneUser     *model.User
		wantTargetID  int64
		wantCreateNew bool
		wantConflict  bool
	}{
		{
			name:          "no match creates new user",
			wantCreateNew: true,
		},
		{
			name:         "legacy openid user is reused",
			openIDUsers:  []model.User{oldUser},
			wantTargetID: oldUser.ID,
		},
		{
			name:         "same openid and phone user is idempotent",
			openIDUsers:  []model.User{oldUser},
			phoneUser:    &oldUser,
			wantTargetID: oldUser.ID,
		},
		{
			name:         "duplicate identities pointing to same user are idempotent",
			openIDUsers:  []model.User{oldUser, oldUser},
			phoneUser:    &oldUser,
			wantTargetID: oldUser.ID,
		},
		{
			name:         "openid user conflicts with another phone account",
			openIDUsers:  []model.User{oldUser},
			phoneUser:    &phoneUser,
			wantConflict: true,
		},
		{
			name:         "phone account is reused for a new openid",
			phoneUser:    &phoneUser,
			wantTargetID: phoneUser.ID,
		},
		{
			name:         "dual openid accounts conflict",
			openIDUsers:  []model.User{oldUser, phoneUser},
			phoneUser:    &phoneUser,
			wantConflict: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision, err := decidePhoneLogin(tc.openIDUsers, tc.phoneUser)
			if tc.wantConflict {
				if !errors.Is(err, ErrAccountConflict) {
					t.Fatalf("want conflict error, got %v", err)
				}
				if decision.createNew || decision.target != nil {
					t.Fatalf("conflict must not select a target: %+v", decision)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if decision.createNew != tc.wantCreateNew {
				t.Fatalf("createNew = %t, want %t", decision.createNew, tc.wantCreateNew)
			}
			if tc.wantCreateNew {
				if decision.target != nil {
					t.Fatalf("new user decision must not have target: %+v", decision)
				}
				return
			}
			if decision.target == nil || decision.target.ID != tc.wantTargetID {
				t.Fatalf("target = %+v, want ID %d", decision.target, tc.wantTargetID)
			}
		})
	}
}
