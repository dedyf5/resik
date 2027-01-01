// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package user

import (
	"reflect"
	"testing"

	mockUser "github.com/dedyf5/resik/core/user/mock"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
	validatorUtil "github.com/dedyf5/resik/utils/validator"
	"go.uber.org/mock/gomock"
)

func TestNew(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logger := &logCtx.Log{}
	validator := &validatorUtil.Validate{}
	userSvc := mockUser.NewMockIService(ctrl)

	h := New(logger, validator, userSvc)
	if h == nil {
		t.Fatal("expected non-nil UserHandler, got nil")
	}
	if h.log != logger {
		t.Errorf("log = %p, want %p", h.log, logger)
	}
	if h.validator != validator {
		t.Errorf("validator = %p, want %p", h.validator, validator)
	}
	if h.userService != userSvc {
		t.Errorf("userService = %p, want %p", h.userService, userSvc)
	}
	if h.newCtx == nil {
		t.Fatal("expected default newCtx to be non-nil")
	}

	gotNewCtxPtr := reflect.ValueOf(h.newCtx).Pointer()
	wantNewCtxPtr := reflect.ValueOf(ctx.NewCtx).Pointer()
	if gotNewCtxPtr != wantNewCtxPtr {
		t.Errorf("newCtx pointer = %#x, want %#x", gotNewCtxPtr, wantNewCtxPtr)
	}
}
