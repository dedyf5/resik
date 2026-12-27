// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package transaction

import (
	"reflect"
	"testing"

	"github.com/dedyf5/resik/config"
	mockTrx "github.com/dedyf5/resik/core/transaction/mock"
	"github.com/dedyf5/resik/ctx"
	logCtx "github.com/dedyf5/resik/ctx/log"
	mockIdentity "github.com/dedyf5/resik/internal/identity/mock"
	validatorUtil "github.com/dedyf5/resik/utils/validator"
	"go.uber.org/mock/gomock"
)

func TestNew(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := config.Config{}
	logger := &logCtx.Log{}
	validator := &validatorUtil.Validate{}
	resolver := mockIdentity.NewMockIdentityResolver(ctrl)
	trxSvc := mockTrx.NewMockIService(ctrl)

	h := New(cfg, logger, validator, resolver, trxSvc)
	if h == nil {
		t.Fatal("expected non-nil TransactionHandler, got nil")
	}
	if !reflect.DeepEqual(h.config, cfg) {
		t.Errorf("config = %+v, want %+v", h.config, cfg)
	}
	if h.log != logger {
		t.Errorf("log = %p, want %p", h.log, logger)
	}
	if h.validator != validator {
		t.Errorf("validator = %p, want %p", h.validator, validator)
	}
	if h.resolver != resolver {
		t.Errorf("resolver = %p, want %p", h.resolver, resolver)
	}
	if h.trxService != trxSvc {
		t.Errorf("trxService = %p, want %p", h.trxService, trxSvc)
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
