// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package organization

import (
	"reflect"
	"testing"

	mockOrg "github.com/dedyf5/resik/core/organization/mock"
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
	orgSvc := mockOrg.NewMockIService(ctrl)

	h := New(logger, validator, nil, orgSvc)
	if h == nil {
		t.Fatal("expected non-nil OrganizationHandler, got nil")
	}
	if h.log != logger {
		t.Errorf("log = %v, want %v", h.log, logger)
	}
	if h.validator != validator {
		t.Errorf("validator = %v, want %v", h.validator, validator)
	}
	if h.resolver != nil {
		t.Errorf("resolver = %v, want nil", h.resolver)
	}
	if h.organizationService != orgSvc {
		t.Errorf("organizationService = %v, want %v", h.organizationService, orgSvc)
	}
	if h.newCtx == nil {
		t.Fatal("expected non-nil newCtx, got nil")
	}
	if reflect.ValueOf(h.newCtx).Pointer() != reflect.ValueOf(ctx.NewCtx).Pointer() {
		t.Error("expected newCtx to default to ctx.NewCtx")
	}
}
