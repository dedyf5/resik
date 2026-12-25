// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package health

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	commonCore "github.com/dedyf5/resik/core/common"
	mockHealth "github.com/dedyf5/resik/core/health/mock"
	"github.com/dedyf5/resik/entities/check"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestNew(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockHealth.NewMockIService(ctrl)
	h := New(mockSvc)
	if h == nil {
		t.Errorf("expected non-nil HealthHandler, got nil")
	}
	if h.healthService != mockSvc {
		t.Errorf("healthService = %v, want %v", h.healthService, mockSvc)
	}
}

func TestHealthHandler_HealthzGet(t *testing.T) {
	t.Run("Return 503 error when service is not live", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mockHealth.NewMockIService(ctrl)
		mockSvc.EXPECT().LivenessCheck(gomock.Any()).Return(false, "")

		h := New(mockSvc)
		res, err := h.HealthzGet(context.Background(), &emptypb.Empty{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected non-nil error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("error type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusServiceUnavailable; got != want {
			t.Errorf("Code = %d, want %d", got, want)
		}
		if got, want := err.Error(), "NOT_SERVING"; got != want {
			t.Errorf("Error = %s, want %s", got, want)
		}
	})

	t.Run("Return 200 OK response with UTC RFC3339 timestamp when live", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mockHealth.NewMockIService(ctrl)
		mockSvc.EXPECT().LivenessCheck(gomock.Any()).Return(true, "SERVING")

		h := New(mockSvc)
		before := time.Now().UTC().Add(-time.Second)
		res, err := h.HealthzGet(context.Background(), &emptypb.Empty{})
		after := time.Now().UTC().Add(time.Second)

		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if res == nil {
			t.Fatalf("expected non-nil HealthHealthzGetRes, got nil")
		}
		if res.GetStatus() == nil {
			t.Fatal("expected non-nil Status, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(codes.OK); got != want {
			t.Errorf("Status.Code = %s, want %s", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), "SERVING"; got != want {
			t.Errorf("Status.Message = %s, want %s", got, want)
		}
		if res.GetData() == nil {
			t.Fatal("expected non-nil Data, got nil")
		}

		paresed, parseErr := time.Parse(time.RFC3339, res.GetData().GetAccessedAt())
		if parseErr != nil {
			t.Fatalf("AccessedAt %q is not valid RFC3339: %v", res.GetData().GetAccessedAt(), parseErr)
		}

		if !paresed.After(before) || !paresed.Before(after) {
			t.Errorf("AccessedAt = %v, expected between %v and %v", paresed, before, after)
		}
	})
}

func TestHealthHandler_ReadyzGet(t *testing.T) {
	t.Run("Return error when readiness is not healthy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		readiness := &check.OverallHealthStatus{
			OverallStatus: check.StatusDown,
			Timestamp:     time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
			Checks: []check.CheckDetail{
				{
					Name:   "database",
					Status: check.StatusDown,
					Error:  errors.New("connection refused"),
				},
			},
		}

		mockSvc := mockHealth.NewMockIService(ctrl)
		mockSvc.EXPECT().ReadinessCheck(gomock.Any()).Return(readiness)

		h := New(mockSvc)
		res, err := h.ReadyzGet(context.Background(), &emptypb.Empty{})
		if res != nil {
			t.Errorf("expected nil response, got %+v", res)
		}
		if err == nil {
			t.Errorf("expected non-nil error, got nil")
		}

		var gotStatus *resPkg.Status
		if !errors.As(err, &gotStatus) {
			t.Fatalf("error type = %T, want *resPkg.Status", err)
		}
		if got, want := gotStatus.Code, http.StatusServiceUnavailable; got != want {
			t.Errorf("Code = %d, want %d", got, want)
		}
		if got, want := err.Error(), readiness.Checks[0].StatusMessage(); got != want {
			t.Errorf("Error = %s, want %s", got, want)
		}
	})

	t.Run("Return ready response with mapped checks", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ts := time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC)
		readiness := &check.OverallHealthStatus{
			OverallStatus: check.StatusUp,
			Timestamp:     ts,
		}

		overallStatusStr := string(readiness.OverallStatus)

		mockSvc := mockHealth.NewMockIService(ctrl)
		mockSvc.EXPECT().ReadinessCheck(gomock.Any()).Return(readiness)

		h := New(mockSvc)
		res, err := h.ReadyzGet(context.Background(), &emptypb.Empty{})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if res == nil {
			t.Fatal("expected non-nil HealthReadyzGetRes, got nil")
		}
		if res.GetStatus() == nil {
			t.Fatal("expected non-nil Status, got nil")
		}
		if got, want := res.GetStatus().GetCode(), commonCore.StatusCodePlus(readiness.GRPCStatusCode()); got != want {
			t.Errorf("Status.Code = %s, want %s", got, want)
		}
		if got, want := res.GetStatus().GetMessage(), overallStatusStr; got != want {
			t.Errorf("Status.Message = %s, want %s", got, want)
		}

		if res.GetData() == nil {
			t.Fatal("expected non-nil Data, got nil")
		}
		if got, want := res.GetData().GetOverallStatus(), overallStatusStr; got != want {
			t.Errorf("Data.Overall.Status = %s, want %s", got, want)
		}
		if got, want := res.GetData().GetAccessedAt(), ts.UTC().Format(time.RFC3339); got != want {
			t.Errorf("Data.Overall.Timestamp = %s, want %s", got, want)
		}
	})
}
