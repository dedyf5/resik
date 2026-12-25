// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package health implements the gRPC handlers for service liveness and readiness health checks.
package health

import (
	"context"
	"net/http"
	"time"

	commonCore "github.com/dedyf5/resik/core/common"
	healthCore "github.com/dedyf5/resik/core/health"
	"github.com/dedyf5/resik/core/health/response"
	resPkg "github.com/dedyf5/resik/pkg/response"
	codes "google.golang.org/grpc/codes"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

// HealthHandler handles incoming gRPC liveness and readiness probs requests using the configured
// health service.
type HealthHandler struct {
	UnimplementedHealthServiceServer
	healthService healthCore.IService
}

// New creates a new HealthHandler configured with the given health service.
func New(hs healthCore.IService) *HealthHandler {
	return &HealthHandler{
		healthService: hs,
	}
}

// HealthzGet reports the liveness status of the service along with the UTC timestamp when
// the check was accessed. It returns HTTP 503 Service Unavailable with message "NOT_SERVING"
// when the service is not live.
func (h *HealthHandler) HealthzGet(c context.Context, _ *emptypb.Empty) (*HealthHealthzGetRes, error) {
	isLive, statusMsg := h.healthService.LivenessCheck(c)
	if !isLive {
		return nil, resPkg.NewStatusMessage(http.StatusServiceUnavailable, "NOT_SERVING", nil)
	}

	return &HealthHealthzGetRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(codes.OK),
			Message: statusMsg,
		},
		Data: &response.HealthHealthz{
			AccessedAt: time.Now().UTC().Format(time.RFC3339),
		},
	}, nil
}

// ReadyzGet reports the readiness status of the service and its dependency checks. It returns
// an error status constructed from the readiness result when the service is not healthy.
func (h *HealthHandler) ReadyzGet(c context.Context, _ *emptypb.Empty) (*HealthReadyzGetRes, error) {
	readinessStatus := h.healthService.ReadinessCheck(c)

	if msg := readinessStatus.NotHealthyMessage(); msg != nil {
		return nil, resPkg.NewStatusMessage(
			readinessStatus.HTTPStatusCode(),
			*msg,
			readinessStatus.Error(),
		)
	}

	return &HealthReadyzGetRes{
		Status: &commonCore.Status{
			Code:    commonCore.StatusCodePlus(readinessStatus.GRPCStatusCode()),
			Message: string(readinessStatus.OverallStatus),
		},
		Data: &response.HealthReadyz{
			OverallStatus: string(readinessStatus.OverallStatus),
			AccessedAt:    readinessStatus.Timestamp.UTC().Format(time.RFC3339),
			Checks:        response.HealthReadyzCheckFromCheckDetail(readinessStatus.Checks),
		},
	}, nil
}
