// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dedyf5/resik/ctx"
	langCtx "github.com/dedyf5/resik/ctx/lang"
	"github.com/dedyf5/resik/ctx/log"
	"github.com/dedyf5/resik/entities/groupperiod"
	"github.com/dedyf5/resik/pkg/goku"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	"golang.org/x/text/language"
)

const (
	datetimeStartStr = "2026-12-01T00:00:00Z"
	datetimeEndStr   = "2026-12-31T23:59:59Z"
)

func newCtx() *ctx.Ctx {
	context := context.WithValue(
		context.Background(),
		langCtx.ContextKey,
		langCtx.NewLangLocaleDir(
			language.English,
			&language.Indonesian,
			"id",
			fmt.Sprintf("%s%s", "../../../", langCtx.LocaleDir),
		),
	)
	c, _ := ctx.NewCtx(context, &log.Log{})
	return c
}

func TestBranchOmzetGet_ToParam(t *testing.T) {
	t.Run("Return error when DatetimeStart is invalid", func(t *testing.T) {
		testCtx := newCtx()
		branchID := uuidPkg.NewUUIDV7()
		req := &BranchOmzetGet{
			DatetimeStart: "not-a-timestamp",
			DatetimeEnd:   datetimeEndStr,
		}

		gotParam, gotErr := req.ToParam(testCtx, branchID)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Errorf("expected non-nil error status, got nil")
		}
	})

	t.Run("Return error when DatetimeEnd is invalid", func(t *testing.T) {
		testCtx := newCtx()
		branchID := uuidPkg.NewUUIDV7()
		req := &BranchOmzetGet{
			DatetimeStart: datetimeEndStr,
			DatetimeEnd:   "not-a-timestamp",
		}

		gotParam, gotErr := req.ToParam(testCtx, branchID)
		if gotParam != nil {
			t.Errorf("expected nil param, got %+v", gotParam)
		}
		if gotErr == nil {
			t.Errorf("expected non-nil error status, got nil")
		}
	})

	t.Run("Default order to period when Order is nil", func(t *testing.T) {
		testCtx := newCtx()
		branchID := uuidPkg.NewUUIDV7()
		startStr := datetimeStartStr
		endStr := datetimeEndStr
		tz := "Asia/Jakarta"
		mode := "day"
		search := "outlet-a"
		page := int32(1)
		limit := int32(10)

		req := &BranchOmzetGet{
			DatetimeStart: startStr,
			DatetimeEnd:   endStr,
			Timezone:      tz,
			Mode:          mode,
			Search:        search,
			Page:          &page,
			Limit:         &limit,
		}

		gotParam, gotErr := req.ToParam(testCtx, branchID)
		if gotErr != nil {
			t.Fatalf("expected nil error, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Fatal("expected non-nil param, got nil")
		}

		wantStart, _ := time.Parse(time.RFC3339, startStr)
		wantEnd, _ := time.Parse(time.RFC3339, endStr)
		wantOrders := goku.OrdersBuilder("period")

		if gotParam.Ctx != testCtx {
			t.Errorf("Ctx = %v, want %v", gotParam.Ctx, testCtx)
		}
		if gotParam.BranchPublicID != branchID {
			t.Errorf("BranchPublicID = %s, want %s", gotParam.BranchPublicID, branchID)
		}
		if gotParam.GroupPeriod.Mode != groupperiod.ModeDay {
			t.Errorf("GroupPeriod.Mode = %q, want %q", gotParam.GroupPeriod.Mode, groupperiod.ModeDay)
		}
		if gotParam.GroupPeriod.Timezone != tz {
			t.Errorf("GroupPeriod.Timezone = %q, want %q", gotParam.GroupPeriod.Timezone, tz)
		}
		if gotParam.GroupPeriod.DatetimeStart == nil || !gotParam.GroupPeriod.DatetimeStart.Equal(wantStart) {
			t.Errorf("GroupPeriod.DatetimeStart = %v, want %v", gotParam.GroupPeriod.DatetimeStart, wantStart)
		}
		if gotParam.GroupPeriod.DatetimeEnd == nil || !gotParam.GroupPeriod.DatetimeEnd.Equal(wantEnd) {
			t.Errorf("GroupPeriod.DatetimeEnd = %v, want %v", gotParam.GroupPeriod.DatetimeEnd, wantEnd)
		}
		if filter := gotParam.Filter; filter.Search != search ||
			filter.PageOrDefault() != int(page) || filter.LimitOrDefault() != int(limit) {
			t.Errorf("Filter = %+v, want Search=%q Page=%d Limit=%d", gotParam.Filter, search, page, limit)
		}
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Orders length = %d, want %d", gotLength, wantLength)
		}
	})

	t.Run("Use custom order when provided", func(t *testing.T) {
		testCtx := newCtx()
		branchID := uuidPkg.NewUUIDV7()
		order := "-period"
		req := &BranchOmzetGet{
			DatetimeStart: datetimeStartStr,
			DatetimeEnd:   datetimeEndStr,
			Order:         &order,
		}

		gotParam, gotErr := req.ToParam(testCtx, branchID)
		if gotErr != nil {
			t.Fatalf("expected non-nil error, got %+v", gotErr)
		}
		if gotParam == nil {
			t.Fatal("expected non-nil param, got nil")
		}

		wantOrders := goku.OrdersBuilder(order)
		if gotLength, wantLength := len(gotParam.Orders), len(wantOrders); gotLength != wantLength {
			t.Errorf("Orders length = %d, want %d", gotLength, wantLength)
		}
	})
}
