// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mockEcho "github.com/dedyf5/resik/app/rest/fw/echo/mock"
	mockHealth "github.com/dedyf5/resik/core/health/mock"
	resHealth "github.com/dedyf5/resik/core/health/response"
	logCtx "github.com/dedyf5/resik/ctx/log"
	checkEntity "github.com/dedyf5/resik/entities/check"
	configEntity "github.com/dedyf5/resik/entities/config"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"github.com/labstack/echo/v5"
	"go.uber.org/mock/gomock"
	"golang.org/x/text/language"
)

func newEchoFW(t *testing.T, ctrl *gomock.Controller, target string) (echoCtx *echo.Context, fw *mockEcho.MockIEcho) {
	t.Helper()

	e := echo.New()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	echoCtx = e.NewContext(req, rec)

	fw = mockEcho.NewMockIEcho(ctrl)

	return
}

func newLogger() *logCtx.Log {
	moduleConfig := configEntity.Module{
		Name:        "REST",
		NameKey:     "rest",
		LangDefault: language.English,
		Host:        "0.0.0.0",
		Port:        8081,
	}

	return logCtx.Get(configEntity.Log{}, moduleConfig)
}

func TestHealthHandler_HealthHealthzGet(t *testing.T) {
	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(t, ctrl, "/healthz")
		healthSvc := mockHealth.NewMockIService(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(newLogger(), fw, healthSvc)
		err := h.HealthHealthzGet(echoCtx)
		if err == nil {
			t.Fatal("expected validation error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want = %v", err, wantErr)
		}
	})

	t.Run("Return service unavailable when liveness check fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(t, ctrl, "/healthz")
		healthSvc := mockHealth.NewMockIService(ctrl)

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(nil)
		healthSvc.EXPECT().LivenessCheck(gomock.Any()).Return(false, "UNAVAILABLE")

		h := New(newLogger(), fw, healthSvc)
		err := h.HealthHealthzGet(echoCtx)
		if err == nil {
			t.Fatal("expected service unavailable error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusServiceUnavailable; got != want {
			t.Errorf("Status.Code = %d, want = %d", got, want)
		}
		if got, want := gotStatus.Message, "NOT_SERVING"; got != want {
			t.Errorf("Status.Message = %q, want = %q", got, want)
		}

		data, ok := gotStatus.Data.(*resHealth.HealthHealthz)
		if !ok || data == nil {
			t.Fatalf("data type = %T, want *resHealth.HealthHealthz", gotStatus.Data)
		}
		if data.GetAccessedAt() == "" {
			t.Error("expected non-nil Data.AccessedAt")
		}
	})

	t.Run("Return ok when liveness check succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(t, ctrl, "/healthz")
		healthSvc := mockHealth.NewMockIService(ctrl)

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(nil)
		healthSvc.EXPECT().LivenessCheck(gomock.Any()).Return(true, "SERVING")

		h := New(newLogger(), fw, healthSvc)
		err := h.HealthHealthzGet(echoCtx)
		if err == nil {
			t.Fatal("expected non-nil *resPkg.Status, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusOK; got != want {
			t.Errorf("Status.Code = %d, want = %d", got, want)
		}
		if got, want := gotStatus.Message, "SERVING"; got != want {
			t.Errorf("Status.Message = %q, want = %q", got, want)
		}

		data, ok := gotStatus.Data.(*resHealth.HealthHealthz)
		if !ok || data == nil {
			t.Fatalf("data type = %T, want *resHealth.HealthHealthz", gotStatus.Data)
		}
		if data.GetAccessedAt() == "" {
			t.Error("expected non-nil Data.AccessedAt")
		}
		if _, err := time.Parse(time.RFC3339, data.GetAccessedAt()); err != nil {
			t.Errorf("Data.AccessedAt %q, is not RFC3339: %v", data.GetAccessedAt(), err)
		}
	})
}

func TestHealthHandler_HealthReadyzGet(t *testing.T) {
	t.Run("Return error when validation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(t, ctrl, "/readyz")
		healthSvc := mockHealth.NewMockIService(ctrl)
		wantErr := resPkg.NewStatusCode(http.StatusBadRequest)

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(wantErr)

		h := New(newLogger(), fw, healthSvc)
		err := h.HealthReadyzGet(echoCtx)
		if err == nil {
			t.Fatal("expected validation error, got nil")
		}
		if !errors.Is(err, wantErr) {
			t.Errorf("error = %v, want = %v", err, wantErr)
		}
	})

	t.Run("Return no healthy message when unhealthy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(t, ctrl, "/readyz")
		healthSvc := mockHealth.NewMockIService(ctrl)

		now := time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC)
		dbErr := errors.New("database unreachable")
		status := &checkEntity.OverallHealthStatus{
			OverallStatus: checkEntity.StatusDown,
			Timestamp:     now,
			Checks: []checkEntity.CheckDetail{
				{
					Name:   "database",
					Status: checkEntity.StatusDown,
					Error:  dbErr,
				},
			},
		}

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(nil)
		healthSvc.EXPECT().ReadinessCheck(gomock.Any()).Return(status)

		h := New(newLogger(), fw, healthSvc)
		err := h.HealthReadyzGet(echoCtx)
		if err == nil {
			t.Fatal("expected non-nil *resPkg.Status, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, status.HTTPStatusCode(); got != want {
			t.Errorf("Status.Code = %d, want = %d", got, want)
		}
		if gotStatus.Message == "" {
			t.Errorf("expected non-empty status message")
		}
	})

	t.Run("Return readiness status when healthy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		echoCtx, fw := newEchoFW(t, ctrl, "/readyz")
		healthSvc := mockHealth.NewMockIService(ctrl)

		now := time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC)
		status := &checkEntity.OverallHealthStatus{
			OverallStatus: checkEntity.StatusUp,
			Timestamp:     now,
			Checks: []checkEntity.CheckDetail{
				{
					Name:   "database",
					Status: checkEntity.StatusUp,
				},
			},
		}

		fw.EXPECT().StructValidator(gomock.Any(), gomock.Any()).Return(nil)
		healthSvc.EXPECT().ReadinessCheck(gomock.Any()).Return(status)

		h := New(newLogger(), fw, healthSvc)
		err := h.HealthReadyzGet(echoCtx)
		if err == nil {
			t.Fatal("expected non-nil *resPkg.Status, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("err type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, status.HTTPStatusCode(); got != want {
			t.Errorf("Status.Code = %d, want = %d", got, want)
		}
		upStr := string(checkEntity.StatusUp)
		if got, want := gotStatus.Message, upStr; got != want {
			t.Errorf("Status.Message = %q, want = %q", got, want)
		}

		data, ok := gotStatus.Data.(*resHealth.HealthReadyz)
		if !ok || data == nil {
			t.Fatalf("data type = %T, want *resHealth.HealthReadyz", gotStatus.Data)
		}
		if got, want := data.GetOverallStatus(), upStr; got != want {
			t.Errorf("Data.OverallStatus = %q, want = %q", got, want)
		}
		if got, want := data.GetAccessedAt(), now.Format(time.RFC3339); got != want {
			t.Errorf("Data.AccessedAt = %q, want = %q", got, want)
		}
	})
}
