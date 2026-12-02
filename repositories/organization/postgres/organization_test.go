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
	orgEntity "github.com/dedyf5/resik/entities/organization"
	paramOrganization "github.com/dedyf5/resik/entities/organization/param"
	"github.com/dedyf5/resik/pkg/goku"
)

func TestOrganizationRepo_OrganizationGetByID(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	orgID := uint64(10)

	t.Run("Return organization when record is found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `"+orgEntity.TABLE_NAME+"` "+
				"WHERE id = ? "+
				"ORDER BY `"+orgEntity.TABLE_NAME+"`.`id` "+
				"LIMIT ?")).
			WithArgs(orgID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", name}).
				AddRow(orgID, "Resik HD"))

		org, statusErr := repo.OrganizationGetByID(testCtx, orgID)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if org == nil {
			t.Fatalf("expected non-nil organization, got nil")
		}
		if expected := "Resik HD"; org.Name != expected {
			t.Errorf("Name = %q, want = %q", org.Name, expected)
		}
	})

	t.Run("Return nil when record is not found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `"+orgEntity.TABLE_NAME+"` "+
				"WHERE id = ? "+
				"ORDER BY `"+orgEntity.TABLE_NAME+"`.`id` "+
				"LIMIT ?")).
			WithArgs(orgID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", name}))

		org, statusErr := repo.OrganizationGetByID(testCtx, orgID)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if org != nil {
			t.Fatalf("expected nil organization, got %+v", org)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `"+orgEntity.TABLE_NAME+"` "+
				"WHERE id = ? "+
				"ORDER BY `"+orgEntity.TABLE_NAME+"`.`id` "+
				"LIMIT ?")).
			WithArgs(orgID, 1).
			WillReturnError(errors.New("db failure"))

		org, statusErr := repo.OrganizationGetByID(testCtx, orgID)
		if org != nil {
			t.Fatalf("expected nil organization, got %+v", org)
		}
		if statusErr == nil {
			t.Fatal("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want = %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestOrganizationRepo_OrganizationsGetData(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Return organizations list with filter and order", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramOrganization.OrganizationsGet{
			Ctx:             testCtx,
			OrganizationIDs: []uint64{10},
			Orders: []goku.Order{
				{Column: name, Method: goku.OrderMethodASC},
			},
		}
		param.Filter.Search = "Resik"

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `"+orgEntity.TABLE_NAME+"` "+
				"WHERE id = ? AND name ILIKE ? "+
				"ORDER BY name ASC "+
				"LIMIT ?"),
		).WithArgs(
			uint64(10),
			"%"+param.Filter.Search+"%",
			param.Filter.LimitOrDefault(),
		).WillReturnRows(sqlmock.NewRows([]string{"id", name}).
			AddRow(uint64(10), "Resik HD"))

		orgs, statusErr := repo.OrganizationsGetData(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if length := len(orgs); length != 1 {
			t.Fatalf("length = %d, want 1", length)
		}
	})

	t.Run("Return internal server error when order builder fails", func(t *testing.T) {
		gormDB, _ := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramOrganization.OrganizationsGet{
			Ctx: testCtx,
			Orders: []goku.Order{
				{Column: "invalid_column", Method: goku.OrderMethodASC},
			},
		}

		orgs, statusErr := repo.OrganizationsGetData(param)
		if orgs != nil {
			t.Errorf("expected nil organizations, got %+v", orgs)
		}
		if statusErr == nil {
			t.Error("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want = %d", statusErr.Code, http.StatusInternalServerError)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramOrganization.OrganizationsGet{
			Ctx: testCtx,
		}

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `" + orgEntity.TABLE_NAME + "` " +
				"WHERE id IN (NULL) " +
				"LIMIT ?"),
		).WithArgs(param.Filter.LimitOrDefault()).
			WillReturnError(errors.New("query failed"))

		orgs, statusErr := repo.OrganizationsGetData(param)
		if orgs != nil {
			t.Errorf("expected nil organizations, got %+v", orgs)
		}
		if statusErr == nil {
			t.Error("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want = %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestOrganizationRepo_OrganizationsGetTotal(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Return total count when query succeeds", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramOrganization.OrganizationsGet{
			Ctx: testCtx,
		}

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT COUNT(id) AS total " +
				"FROM `" + orgEntity.TABLE_NAME + "` " +
				"WHERE id IN (NULL) LIMIT ?"),
		).WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(int64(5)))

		total, statusErr := repo.OrganizationsGetTotal(param)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if expected := int64(5); total != expected {
			t.Errorf("total = %d, want = %d", total, expected)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := &paramOrganization.OrganizationsGet{
			Ctx: testCtx,
		}

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT COUNT(id) AS total " +
				"FROM `" + orgEntity.TABLE_NAME + "` " +
				"WHERE id IN (NULL) LIMIT ?"),
		).WithArgs(1).WillReturnError(errors.New("count failed"))

		total, statusErr := repo.OrganizationsGetTotal(param)
		if total != 0 {
			t.Errorf("total = %d, want 0", total)
		}
		if statusErr == nil {
			t.Error("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want = %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestOrganizationRepo_OrganizationsBaseQuery(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Build query with single organization ID and search", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := paramOrganization.OrganizationsGet{
			Ctx:             testCtx,
			OrganizationIDs: []uint64{7},
		}
		param.Filter.Search = "Acme"

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `"+orgEntity.TABLE_NAME+"` "+
				"WHERE id = ? AND name ILIKE ?"),
		).WithArgs(uint64(7), "%"+param.Filter.Search+"%").
			WillReturnRows(sqlmock.NewRows([]string{"id", name}).
				AddRow(uint64(7), param.Filter.Search))

		var list orgEntity.Organizations
		if err := repo.OrganizationsBaseQuery(&param).Find(&list).Error; err != nil {
			t.Fatalf("unexpected query error: %v", err)
		}
		if len(list) != 1 || list[0].Name != param.Filter.Search {
			t.Errorf("unexpected result: %+v", list)
		}
	})

	t.Run("Build query with multiple organization IDs", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		param := paramOrganization.OrganizationsGet{
			Ctx:             testCtx,
			OrganizationIDs: []uint64{1, 2},
		}

		mock.ExpectQuery(
			regexp.QuoteMeta("SELECT * FROM `"+orgEntity.TABLE_NAME+"` "+
				"WHERE id IN (?,?)"),
		).WithArgs(uint64(1), uint64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"id", name}))

		var list orgEntity.Organizations
		if err := repo.OrganizationsBaseQuery(&param).Find(&list).Error; err != nil {
			t.Fatalf("unexpected query error: %v", err)
		}
	})
}
