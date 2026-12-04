// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package postgres

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dedyf5/resik/ctx"
	"github.com/dedyf5/resik/entities/groupperiod"
	trxEntity "github.com/dedyf5/resik/entities/transaction"
	paramTrx "github.com/dedyf5/resik/entities/transaction/param"
	"github.com/dedyf5/resik/pkg/goku"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	resikHD     = "Resik HD"
	mainBranch  = "Main Branch"
	orgName     = "organization_name"
	branchName  = "branch_name"
	asiaJakarta = "Asia/Jakarta"
)

func newMockGormDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(gormpostgres.New(gormpostgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}))

	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("failed to open gorm db: %v", err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()
		if err := sqlDB.Close(); err != nil {
			t.Errorf("failed to close sqlmock db: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	return gormDB, mock
}

func TestTransactionRepo_TransactionInsert(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Return true when insert succeeds", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		trx := &trxEntity.Transaction{
			OrganizationName: resikHD,
			BranchName:       mainBranch,
			BillTotal:        15000,
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "`+trxEntity.TABLE_NAME+`"`)).
			WithArgs(
				sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
				sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
				sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
				sqlmock.AnyArg(), sqlmock.AnyArg(),
			).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uint64(1)))
		mock.ExpectCommit()

		ok, statusErr := repo.TransactionInsert(testCtx, trx)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if !ok {
			t.Error("expected ok = true, got false")
		}
	})

	t.Run("Return internal server error when insert fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		trx := &trxEntity.Transaction{
			OrganizationName: resikHD,
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "` + trxEntity.TABLE_NAME + `"`)).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		ok, statusErr := repo.TransactionInsert(testCtx, trx)
		if ok {
			t.Error("expected ok = false, got true")
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestTransactionRepo_TransactionUpdate(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	pubID := uuidPkg.NewUUIDV7()
	orgPubID := uuidPkg.NewUUIDV7()
	branchPubID := uuidPkg.NewUUIDV7()
	userPubID := uuidPkg.NewUUIDV7()
	now := time.Now().UTC()

	t.Run("Return true when update succeeds", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		trx := &trxEntity.Transaction{
			PublicID:             pubID,
			OrganizationPublicID: orgPubID,
			OrganizationName:     resikHD,
			BranchPublicID:       branchPubID,
			BranchName:           mainBranch,
			BillTotal:            20000,
			TransactedAt:         now,
			UpdatedAt:            now,
			UpdatedByPublicID:    userPubID,
		}

		mock.ExpectExec(regexp.QuoteMeta("UPDATE "+trxEntity.TABLE_NAME)).
			WithArgs(
				trx.OrganizationPublicID, trx.OrganizationName,
				trx.BranchPublicID, trx.BranchName,
				trx.BillTotal, trx.TransactedAt,
				trx.UpdatedAt, trx.UpdatedByPublicID,
				trx.PublicID,
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		ok, statusErr := repo.TransactionUpdate(testCtx, trx)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if !ok {
			t.Error("expected ok = true, got false")
		}
	})

	t.Run("Return internal server error when update fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		trx := &trxEntity.Transaction{PublicID: pubID}

		mock.ExpectExec(regexp.QuoteMeta("UPDATE " + trxEntity.TABLE_NAME)).
			WillReturnError(errors.New("update failed"))

		ok, statusErr := repo.TransactionUpdate(testCtx, trx)
		if ok {
			t.Error("expected ok = false, got true")
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestTransactionRepo_TransactionGetByPublicID(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	pubID := uuidPkg.NewUUIDV7()
	branchPubID := uuidPkg.NewUUIDV7()

	t.Run("Return transaction when record is found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionPublicID{
			Ctx:             testCtx,
			PublicID:        &pubID,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
		}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+trxEntity.TABLE_NAME+`" `+
				`WHERE public_id = $1 AND branch_public_id IN ($2) `+
				`ORDER BY "`+trxEntity.TABLE_NAME+`"."id" `+
				`LIMIT $3`),
		).WithArgs(pubID, branchPubID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", orgName}).
				AddRow(uint64(1), resikHD))

		trx, statusErr := repo.TransactionGetByPublicID(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if trx == nil {
			t.Fatal("expected non-nil transaction, got nil")
		}
		if trx.OrganizationName != resikHD {
			t.Errorf("OrganizationName = %q, want %q", trx.OrganizationName, resikHD)
		}
	})

	t.Run("Return nil when record is not found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionPublicID{
			Ctx:             testCtx,
			PublicID:        &pubID,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
		}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+trxEntity.TABLE_NAME+`" `+
				`WHERE public_id = $1 AND branch_public_id IN ($2) `+
				`ORDER BY "`+trxEntity.TABLE_NAME+`"."id" `+
				`LIMIT $3`),
		).WithArgs(pubID, branchPubID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id"}))

		trx, statusErr := repo.TransactionGetByPublicID(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if trx != nil {
			t.Errorf("expected nil transaction, got %+v", trx)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionPublicID{
			Ctx:             testCtx,
			PublicID:        &pubID,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
		}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+trxEntity.TABLE_NAME+`" `+
				`WHERE public_id = $1 AND branch_public_id IN ($2) `+
				`ORDER BY "`+trxEntity.TABLE_NAME+`"."id" `+
				`LIMIT $3`),
		).WithArgs(pubID, branchPubID, 1).
			WillReturnError(errors.New("db failure"))

		trx, statusErr := repo.TransactionGetByPublicID(param)
		if trx != nil {
			t.Errorf("expected nil transaction, got %+v", trx)
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestTransactionRepo_TransactionsGetData(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	branchPubID := uuidPkg.NewUUIDV7()

	t.Run("Return transactions list with filter and order", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionsGet{
			Ctx:             testCtx,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
			Orders: []goku.Order{
				{Column: "transacted_at", Method: goku.OrderMethodDESC},
			},
		}
		param.Filter.Search = "Main"

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+trxEntity.TABLE_NAME+`" `+
				`WHERE branch_public_id = $1 AND (organization_name ILIKE $2 OR branch_name ILIKE $3) `+
				`ORDER BY transacted_at DESC `+
				`LIMIT $4`),
		).WithArgs(branchPubID,
			"%"+param.Filter.Search+"%", "%"+param.Filter.Search+"%",
			param.Filter.LimitOrDefault(),
		).WillReturnRows(sqlmock.NewRows([]string{"id", branchName}).
			AddRow(uint64(1), mainBranch))

		list, statusErr := repo.TransactionsGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(list) != 1 || list[0].BranchName != mainBranch {
			t.Errorf("unexpected transactions list: %+v", list)
		}
	})

	t.Run("Return internal server error when order builder fails", func(t *testing.T) {
		gormDB, _ := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionsGet{
			Ctx: testCtx,
			Orders: []goku.Order{
				{Column: "invalid_column", Method: goku.OrderMethodASC},
			},
		}

		list, statusErr := repo.TransactionsGetData(param)
		if list != nil {
			t.Errorf("expected nil transactions, got %+v", list)
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionsGet{
			Ctx:             testCtx,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
			Orders: []goku.Order{
				{Column: "transacted_at", Method: goku.OrderMethodDESC},
			},
		}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+trxEntity.TABLE_NAME+`" `+
				`WHERE branch_public_id = $1 `+
				`ORDER BY transacted_at DESC `+
				`LIMIT $2`),
		).WithArgs(branchPubID, param.Filter.LimitOrDefault()).
			WillReturnError(errors.New("db failure"))

		list, statusErr := repo.TransactionsGetData(param)
		if list != nil {
			t.Errorf("expected nil transactions, got %+v", list)
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})

	t.Run("Return transacations filtered by datetime range", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		dtStart := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		dtEnd := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

		param := &paramTrx.TransactionsGet{
			Ctx:             testCtx,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
			DatetimeStart:   &dtStart,
			DatetimeEnd:     &dtEnd,
		}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+trxEntity.TABLE_NAME+`" `+
				`WHERE branch_public_id = $1 AND transacted_at >= $2 AND transacted_at < $3 `+
				`LIMIT $4`),
		).WithArgs(branchPubID, &dtStart, &dtEnd, param.Filter.LimitOrDefault()).
			WillReturnRows(sqlmock.NewRows([]string{"id", branchName}).
				AddRow(uint64(1), mainBranch))

		list, statusErr := repo.TransactionsGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(list) != 1 || list[0].BranchName != mainBranch {
			t.Errorf("unexpected transactions list: %+v", list)
		}
	})
}

func TestTransactionRepo_TransactionsGetTotal(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Return total count when query succeeds", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionsGet{Ctx: testCtx}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT COUNT(id) AS total ` +
				`FROM "` + trxEntity.TABLE_NAME + `" ` +
				`WHERE branch_public_id IN (NULL)`),
		).WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(int64(3)))

		total, statusErr := repo.TransactionsGetTotal(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if total != 3 {
			t.Errorf("total = %d, want 3", total)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionsGet{Ctx: testCtx}

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT COUNT(id) AS total ` +
				`FROM "` + trxEntity.TABLE_NAME + `" ` +
				`WHERE branch_public_id IN (NULL)`),
		).WillReturnError(errors.New("count failed"))

		total, statusErr := repo.TransactionsGetTotal(param)
		if total != 0 {
			t.Errorf("total = %d, want 0", total)
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestTransactionRepo_TransactionDelete(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	pubID := uuidPkg.NewUUIDV7()
	branchPubID := uuidPkg.NewUUIDV7()

	t.Run("Return true when delete succeeds", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionPublicID{
			Ctx:             testCtx,
			PublicID:        &pubID,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
		}

		mock.ExpectExec(
			regexp.QuoteMeta(`DELETE FROM `+trxEntity.TABLE_NAME+` `+
				`WHERE public_id = $1 AND branch_public_id IN ($2)`),
		).WithArgs(pubID, sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(0, 1))

		ok, statusErr := repo.TransactionDelete(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if !ok {
			t.Errorf("expected ok = true, got false")
		}
	})

	t.Run("Return internal server error when delete fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.TransactionPublicID{
			Ctx:             testCtx,
			PublicID:        &pubID,
			BranchPublicIDs: []uuidPkg.UUIDV7{branchPubID},
		}

		mock.ExpectExec(
			regexp.QuoteMeta(`DELETE FROM `+trxEntity.TABLE_NAME+` `+
				`WHERE public_id = $1 AND branch_public_id IN ($2)`),
		).WithArgs(pubID, sqlmock.AnyArg()).
			WillReturnError(errors.New("delete failed"))

		ok, statusErr := repo.TransactionDelete(param)
		if ok {
			t.Error("expected ok = false, got true")
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestTransactionRepo_OmzetQueries(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	orgPubID := uuidPkg.NewUUIDV7()
	branchPubID := uuidPkg.NewUUIDV7()
	start := time.Now().AddDate(0, 0, -1)
	end := time.Now().AddDate(0, 0, 1)

	t.Run("OrganizationOmzetGetData returns omzet rows", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.OrganizationOmzetGet{
			Ctx:                  testCtx,
			OrganizationPublicID: orgPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT .+ FROM `+trxEntity.TABLE_NAME+` AS t1 WHERE .+ GROUP BY t1\.organization_public_id, t1\.organization_name, period LIMIT \$6`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				orgPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				param.Filter.LimitOrDefault(),
			).
			WillReturnRows(sqlmock.NewRows([]string{orgName, orderPeriodKey, orderOmzetKey}).
				AddRow("Resik Corp", "2026-12", int64(500000)))

		rows, statusErr := repo.OrganizationOmzetGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(rows) != 1 || rows[0].Omzet != 500000 {
			t.Errorf("unexpected omzet rows: %+v", rows)
		}
	})

	t.Run("OrganizationOmzetGetData with search and order", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.OrganizationOmzetGet{
			Ctx:                  testCtx,
			OrganizationPublicID: orgPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
			Orders: []goku.Order{
				{Column: orderOmzetKey, Method: goku.OrderMethodDESC},
			},
		}
		param.Filter.Search = "Resik"

		mock.ExpectQuery(`SELECT .+ FROM `+trxEntity.TABLE_NAME+` AS t1 `+
			`WHERE .+ GROUP BY t1\.organization_public_id, t1\.organization_name, period `+
			`ORDER BY omzet DESC `+
			`LIMIT \$7`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				orgPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				"%"+param.Filter.Search+"%",
				param.Filter.LimitOrDefault(),
			).
			WillReturnRows(sqlmock.NewRows([]string{orgName, orderPeriodKey, orderOmzetKey}).
				AddRow(resikHD, "2026-12", int64(50000)))

		rows, statusErr := repo.OrganizationOmzetGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(rows) != 1 || rows[0].Omzet != 50000 {
			t.Errorf("unexpected omzet rows: %+v", rows)
		}
	})

	t.Run("OrganizationOmzetGetData returns internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.OrganizationOmzetGet{
			Ctx:                  testCtx,
			OrganizationPublicID: orgPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT .+ FROM `+trxEntity.TABLE_NAME+` AS t1 `+
			`WHERE .+ GROUP BY t1\.organization_public_id, t1\.organization_name, period `+
			`LIMIT \$6`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				orgPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				param.Filter.LimitOrDefault(),
			).
			WillReturnError(errors.New("db failure"))

		rows, statusErr := repo.OrganizationOmzetGetData(param)
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
		if len(rows) != 0 {
			t.Errorf("expected empty rows, got %+v", rows)
		}
	})

	t.Run("OrganizationOmzetGetTotal returns count from subquery", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.OrganizationOmzetGet{
			Ctx:                  testCtx,
			OrganizationPublicID: orgPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT COUNT\(x\.organization_public_id\) FROM \(SELECT .+\) AS x`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				orgPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				1,
			).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))

		total, statusErr := repo.OrganizationOmzetGetTotal(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if total != 2 {
			t.Errorf("total = %d, want 2", total)
		}
	})

	t.Run("OrganizationOmzetGetTotal returns internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.OrganizationOmzetGet{
			Ctx:                  testCtx,
			OrganizationPublicID: orgPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT COUNT\(x\.organization_public_id\) FROM \(SELECT .+\) AS x`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				orgPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				1,
			).WillReturnError(errors.New("count failure"))

		total, statusErr := repo.OrganizationOmzetGetTotal(param)
		if total != 0 {
			t.Errorf("total = %d, want 0", total)
		}
		if statusErr == nil {
			t.Fatalf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})

	t.Run("BranchOmzetGetData returns omzet rows", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.BranchOmzetGet{
			Ctx:            testCtx,
			BranchPublicID: branchPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT .+ FROM `+trxEntity.TABLE_NAME+` AS t1 `+
			`WHERE .+ GROUP BY t1\.organization_public_id, t1\.organization_name, t1\.branch_public_id, t1\.branch_name, period `+
			`LIMIT \$6`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				branchPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				param.Filter.LimitOrDefault(),
			).
			WillReturnRows(
				sqlmock.NewRows([]string{branchName, orderPeriodKey, orderOmzetKey}).
					AddRow(mainBranch, "2026-12", int64(250000)),
			)

		rows, statusErr := repo.BranchOmzetGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(rows) != 1 || rows[0].Omzet != 250000 {
			t.Errorf("unexpected branch omzet rows: %+v", rows)
		}
	})

	t.Run("BranchOmzetGetData with search and order", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.BranchOmzetGet{
			Ctx:            testCtx,
			BranchPublicID: branchPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
			Orders: []goku.Order{
				{Column: orderPeriodKey, Method: goku.OrderMethodASC},
			},
		}
		param.Filter.Search = "Main"

		mock.ExpectQuery(`SELECT .+ FROM `+trxEntity.TABLE_NAME+` AS t1 `+
			`WHERE .+ GROUP BY t1\.organization_public_id, t1\.organization_name, t1\.branch_public_id, t1\.branch_name, period `+
			"ORDER BY period ASC "+
			`LIMIT \$8`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				branchPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				"%"+param.Filter.Search+"%",
				"%"+param.Filter.Search+"%",
				param.Filter.LimitOrDefault(),
			).
			WillReturnRows(
				sqlmock.NewRows([]string{branchName, orderPeriodKey, orderOmzetKey}).
					AddRow(mainBranch, "2026-12", int64(250000)),
			)

		rows, statusErr := repo.BranchOmzetGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(rows) != 1 || rows[0].Omzet != 250000 {
			t.Errorf("unexpected branch omzet rows: %+v", rows)
		}
	})

	t.Run("BranchOmzetGetData returns internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.BranchOmzetGet{
			Ctx:            testCtx,
			BranchPublicID: branchPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT .+ FROM `+trxEntity.TABLE_NAME+` AS t1 `+
			`WHERE .+ GROUP BY t1\.organization_public_id, t1\.organization_name, t1\.branch_public_id, t1\.branch_name, period `+
			`LIMIT \$6`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				branchPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				param.Filter.LimitOrDefault(),
			).
			WillReturnError(errors.New("db failure"))

		rows, statusErr := repo.BranchOmzetGetData(param)
		if statusErr == nil {
			t.Fatalf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
		if len(rows) != 0 {
			t.Errorf("expected empty rows, got %+v", rows)
		}
	})

	t.Run("BranchOmzetGetTotal returns count from subquery", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.BranchOmzetGet{
			Ctx:            testCtx,
			BranchPublicID: branchPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT COUNT\(x\.branch_public_id\) FROM \(SELECT .+\) AS x`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				branchPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				1,
			).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

		total, statusErr := repo.BranchOmzetGetTotal(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if total != 1 {
			t.Errorf("total = %d, want 1", total)
		}
	})

	t.Run("BranchOmzetGetTotal returns internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramTrx.BranchOmzetGet{
			Ctx:            testCtx,
			BranchPublicID: branchPubID,
			GroupPeriod: groupperiod.GroupPeriod{
				Mode:          groupperiod.ModeMonth,
				DatetimeStart: &start,
				DatetimeEnd:   &end,
				Timezone:      asiaJakarta,
			},
		}

		mock.ExpectQuery(`SELECT COUNT\(x\.branch_public_id\) FROM \(SELECT .+\) AS x`).
			WithArgs(
				param.GroupPeriod.Timezone,
				param.GroupPeriod.Mode.DateFormatPSQL(),
				branchPubID,
				param.GroupPeriod.DatetimeStartString(),
				param.GroupPeriod.DatetimeEndString(),
				1,
			).WillReturnError(errors.New("count failure"))

		total, statusErr := repo.BranchOmzetGetTotal(param)
		if total != 0 {
			t.Errorf("total = %d, want 0", total)
		}
		if statusErr == nil {
			t.Fatalf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}
