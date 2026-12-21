// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"testing"
	"time"

	"github.com/dedyf5/resik/entities/groupperiod"
	"github.com/dedyf5/resik/pkg/goku"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

func TestOrganizationOmzetGet_ToParam(t *testing.T) {
	t.Run("Return error when DatetimeStart is invalid", func(t *testing.T) {
		testCtx := newCtx()
		orgID := uuidPkg.NewUUIDV7()
		req := &OrganizationOmzetGet{
			DatetimeStart: "invalid-time",
			DatetimeEnd:   datetimeEndStr,
		}

		gotParam, gotErr := req.ToParam(testCtx, orgID)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Error("expected non-nil error status, got nil")
		}
	})

	t.Run("Return error when DatetimeEnd is invalid", func(t *testing.T) {
		testCtx := newCtx()
		orgID := uuidPkg.NewUUIDV7()
		req := &OrganizationOmzetGet{
			DatetimeStart: datetimeStartStr,
			DatetimeEnd:   "invalid-time",
		}

		gotParam, gotErr := req.ToParam(testCtx, orgID)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Error("expected non-nil error status, got nil")
		}
	})

	t.Run("Default order to period when Order is nil", func(t *testing.T) {
		testCtx := newCtx()
		orgID := uuidPkg.NewUUIDV7()
		tz := "Asia/Jakarta"
		mode := groupperiod.ModeMonth
		search := "hd"
		page := int32(1)
		limit := int32(20)

		req := &OrganizationOmzetGet{
			DatetimeStart: datetimeStartStr,
			DatetimeEnd:   datetimeEndStr,
			Timezone:      tz,
			Mode:          string(mode),
			Search:        search,
			Page:          &page,
			Limit:         &limit,
		}

		gotParam, gotErr := req.ToParam(testCtx, orgID)
		if gotErr != nil {
			t.Fatalf("expected nil error, got %v", gotErr)
		}
		if gotParam == nil {
			t.Error("expected non-nil param, got nil")
		}

		wantStart, _ := time.Parse(time.RFC3339, datetimeStartStr)
		wantEnd, _ := time.Parse(time.RFC3339, datetimeEndStr)
		wantOrders := goku.OrdersBuilder("period")

		if gotParam.Ctx != testCtx {
			t.Errorf("Ctx = %v, want %v", gotParam.Ctx, testCtx)
		}
		if !gotParam.OrganizationPublicID.Equal(orgID.String()) {
			t.Errorf("OrganizationPublicID = %v, want %v", gotParam.OrganizationPublicID, orgID)
		}
		if gotParam.GroupPeriod.Mode != mode {
			t.Errorf("GroupPeriod.Mode = %v, want %v", gotParam.GroupPeriod.Mode, mode)
		}
		if gotParam.GroupPeriod.Timezone != tz {
			t.Errorf("GroupPeriod.Timezone = %v, want %v", gotParam.GroupPeriod.Timezone, tz)
		}
		if start := gotParam.GroupPeriod.DatetimeStart; start == nil || !start.Equal(wantStart) {
			t.Errorf("GroupPeriod.DatetimeStart = %v, want %v", start, wantStart)
		}
		if end := gotParam.GroupPeriod.DatetimeEnd; end == nil || !end.Equal(wantEnd) {
			t.Errorf("GroupPeriod.DatetimeEnd = %v, want %v", end, wantEnd)
		}
		if filter := gotParam.Filter; filter.Search != search ||
			filter.PageOrDefault() != int(page) ||
			filter.LimitOrDefault() != int(limit) {
			t.Errorf("Filter = %+v, want Search=%q Page=%d Limit=%d", filter, search, page, limit)
		}
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Order length = %d, want %d", gotLength, wantLength)
		}
	})

	t.Run("Use custom order when provided", func(t *testing.T) {
		testCtx := newCtx()
		orgID := uuidPkg.NewUUIDV7()
		order := "-period"
		req := &OrganizationOmzetGet{
			DatetimeStart: datetimeStartStr,
			DatetimeEnd:   datetimeEndStr,
			Order:         &order,
		}

		gotParam, gotErr := req.ToParam(testCtx, orgID)
		if gotErr != nil {
			t.Fatalf("expected nil error, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Error("expected non-nil param, got nil")
		}

		wantOrders := goku.OrdersBuilder(order)
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Order length = %d, want %d", gotLength, wantLength)
		}
	})
}
