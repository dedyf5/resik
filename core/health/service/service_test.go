// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package service

import (
	"testing"

	checkRepo "github.com/dedyf5/resik/repositories/check"
	checkMock "github.com/dedyf5/resik/repositories/check/mock"
	"go.uber.org/mock/gomock"
)

func TestNew(t *testing.T) {
	t.Run("Initialize service with nil checkers", func(t *testing.T) {
		svc := New(nil)
		if svc == nil {
			t.Fatal("expected non-nil Service, got nil")
		}
		if svc.checkers != nil {
			t.Errorf("checkers = %+v, want nil", svc.checkers)
		}
	})

	t.Run("Initialize service with empty checkers slice", func(t *testing.T) {
		checkers := []checkRepo.ICheck{}
		svc := New(checkers)
		if svc == nil {
			t.Fatal("expected non-nil Service, got nil")
		}
		if length := len(svc.checkers); length != 0 {
			t.Errorf("length = %d, want 0", length)
		}
	})

	t.Run("Initialize service with provided checkers", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		chk1 := checkMock.NewMockICheck(ctrl)
		chk2 := checkMock.NewMockICheck(ctrl)
		checkers := []checkRepo.ICheck{chk1, chk2}

		svc := New(checkers)
		if svc == nil {
			t.Fatal("expected non-nil Service, got nil")
		}
		if length := len(svc.checkers); length != 2 {
			t.Errorf("length = %d, want 2", length)
		}
		if svc.checkers[0] != chk1 || svc.checkers[1] != chk2 {
			t.Errorf("checkers = %+v, want [%+v, %+v]", svc.checkers, chk1, chk2)
		}
	})
}
