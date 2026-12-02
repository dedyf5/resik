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

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dedyf5/resik/ctx"
	branchEntity "github.com/dedyf5/resik/entities/branch"
	orgEntity "github.com/dedyf5/resik/entities/organization"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const (
	name = "name"
)

func newMockGormDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(gormmysql.New(gormmysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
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

func TestOrganizationRepo_BranchGetByPublicID(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	branchID := uuidPkg.NewUUIDV7()

	t.Run("Return branch when record is found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(
				"SELECT * FROM `"+branchEntity.TABLE_NAME+"` "+
					"WHERE public_id = ? "+
					"ORDER BY `"+branchEntity.TABLE_NAME+"`.`id` "+
					"LIMIT ?")).
			WithArgs(branchID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "organization_id", name}).
				AddRow(uint64(1), uint64(10), "Main Branch"))

		mock.ExpectQuery(
			regexp.QuoteMeta(
				"SELECT * FROM `" + orgEntity.TABLE_NAME + "` " +
					"WHERE `" + orgEntity.TABLE_NAME + "`.`id` = ?")).
			WithArgs(uint64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"id", name}).
				AddRow(uint64(10), "Resik HD"))

		branch, statusErr := repo.BranchGetByPublicID(testCtx, &branchID)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if branch == nil {
			t.Fatal("expected non-nil branch, got nil")
		}
		if expected := "Main Branch"; branch.Name != expected {
			t.Errorf("Name = %q, want %q", branch.Name, expected)
		}
	})

	t.Run("Return nil when record is not found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(
				"SELECT * FROM `"+branchEntity.TABLE_NAME+"` "+
					"WHERE public_id = ? "+
					"ORDER BY `"+branchEntity.TABLE_NAME+"`.`id` "+
					"LIMIT ?")).
			WithArgs(branchID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id"}))

		branch, statusErr := repo.BranchGetByPublicID(testCtx, &branchID)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if branch != nil {
			t.Fatalf("expected nil branch, got %+v", branch)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(
				"SELECT * FROM `"+branchEntity.TABLE_NAME+"` "+
					"WHERE public_id = ? "+
					"ORDER BY `"+branchEntity.TABLE_NAME+"`.`id` "+
					"LIMIT ?")).
			WithArgs(branchID, 1).
			WillReturnError(errors.New("db failure"))

		branch, statusErr := repo.BranchGetByPublicID(testCtx, &branchID)
		if branch != nil {
			t.Fatalf("expected nil branch, got %+v", branch)
		}
		if statusErr == nil {
			t.Fatalf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Fatalf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}
