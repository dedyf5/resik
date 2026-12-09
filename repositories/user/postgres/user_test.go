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
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	usernameValue  = "dedy"
	usernameColumn = "username"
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
		t.Fatalf("failed to open gorm: %v", err)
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

func TestUserRepo_UserByID(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Return user when record is found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE id = $1 `+
				`ORDER BY "`+userEntity.TABLE_NAME+`"."id" `+
				`LIMIT $2`),
		).WithArgs(uint64(1), 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", usernameColumn}).
				AddRow(uint64(1), usernameValue))

		user, statusErr := repo.UserByID(testCtx, 1)
		if statusErr != nil {
			t.Errorf("expected nil status error, got %+v", statusErr)
		}
		if user == nil {
			t.Errorf("expected non-nil user, got nil")
		}
		if user.Username != usernameValue {
			t.Errorf("Username = %q, want %q", user.Username, usernameValue)
		}
	})

	t.Run("Return nil when record is not found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE id = $1 `+
				`ORDER BY "`+userEntity.TABLE_NAME+`"."id" `+
				`LIMIT $2`),
		).WithArgs(uint64(99), 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", usernameColumn}))

		user, statusErr := repo.UserByID(testCtx, 99)
		if statusErr != nil {
			t.Errorf("expected nil status error, got %+v", statusErr)
		}
		if user != nil {
			t.Errorf("expected nil user, got %+v", user)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE id = $1 `+
				`ORDER BY "`+userEntity.TABLE_NAME+`"."id" `+
				`LIMIT $2`),
		).WithArgs(uint64(1), 1).WillReturnError(errors.New("db failure"))

		user, statusErr := repo.UserByID(testCtx, 1)
		if user != nil {
			t.Errorf("expected nil user, got %+v", user)
		}
		if statusErr == nil {
			t.Errorf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestUserRepo_UserByUsername(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}

	t.Run("Return user when record is found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE username = $1 `+
				`ORDER BY "`+userEntity.TABLE_NAME+`"."id" `+
				`LIMIT $2`),
		).WithArgs(usernameValue, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", usernameColumn}).
				AddRow(uint64(1), usernameValue))

		user, statusErr := repo.UserByUsername(testCtx, usernameValue)
		if statusErr != nil {
			t.Errorf("expected nil status error, got %+v", statusErr)
		}
		if user == nil {
			t.Errorf("expected non-nil user, got nil")
		}
		if user.Username != usernameValue {
			t.Errorf("Username = %q, want %q", user.Username, usernameValue)
		}
	})

	t.Run("Return nil when record is not found", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE username = $1 `+
				`ORDER BY "`+userEntity.TABLE_NAME+`"."id" `+
				`LIMIT $2`),
		).WithArgs("unknown", 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", usernameColumn}))

		user, statusErr := repo.UserByUsername(testCtx, "unknown")
		if statusErr != nil {
			t.Errorf("expected nil status error, got %+v", statusErr)
		}
		if user != nil {
			t.Errorf("expected nil user, got %+v", user)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE username = $1 `+
				`ORDER BY "`+userEntity.TABLE_NAME+`"."id" `+
				`LIMIT $2`),
		).WithArgs(usernameValue, 1).
			WillReturnError(errors.New("db failure"))

		user, statusErr := repo.UserByUsername(testCtx, usernameValue)
		if user != nil {
			t.Errorf("expected nil user, got %+v", user)
		}
		if statusErr == nil {
			t.Errorf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}

func TestUserRepo_UsersGetByPublicIDs(t *testing.T) {
	testCtx := &ctx.Ctx{Context: context.Background()}
	pubID1 := uuidPkg.NewUUIDV7()
	pubID2 := uuidPkg.NewUUIDV7()

	t.Run("Return empty slice when userIDs is empty", func(t *testing.T) {
		gormDB, _ := newMockGormDB(t)
		repo := New(gormDB)

		users, statusErr := repo.UsersGetByPublicIDs(testCtx, nil)
		if statusErr != nil {
			t.Fatalf("expected nil status error, got %+v", statusErr)
		}
		if len(users) != 0 {
			t.Errorf("expected empty users slice, got %+v", users)
		}
	})

	t.Run("Return users when single public ID is provided", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "` + userEntity.TABLE_NAME + `" ` +
				`WHERE public_id = $1 `),
		).WithArgs(pubID1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "public_id", usernameColumn}).
				AddRow(uint64(1), []byte(pubID1.String()), usernameValue))

		users, statusErr := repo.UsersGetByPublicIDs(testCtx, []uuidPkg.UUIDV7{pubID1})
		if statusErr != nil {
			t.Errorf("expected nil status error, got %+v", statusErr)
		}
		if len(users) != 1 || users[0].Username != usernameValue {
			t.Errorf("unexpected users list: %+v", users)
		}
	})

	t.Run("Return users when multiple public IDs are provided", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "`+userEntity.TABLE_NAME+`" `+
				`WHERE public_id IN ($1,$2) `),
		).WithArgs(pubID1, pubID2).
			WillReturnRows(sqlmock.NewRows([]string{"id", "public_id", usernameColumn}).
				AddRow(uint64(1), []byte(pubID1.String()), usernameValue).
				AddRow(uint64(2), []byte(pubID2.String()), "budi"),
			)

		users, statusErr := repo.UsersGetByPublicIDs(testCtx, []uuidPkg.UUIDV7{pubID1, pubID2})
		if statusErr != nil {
			t.Errorf("expected nil status error, got %+v", statusErr)
		}
		if length := len(users); length != 2 {
			t.Errorf("length = %d, want 2", length)
		}
	})

	t.Run("Return internal server error when query fails", func(t *testing.T) {
		gormDB, mock := newMockGormDB(t)
		repo := New(gormDB)

		mock.ExpectQuery(
			regexp.QuoteMeta(`SELECT * FROM "` + userEntity.TABLE_NAME + `" ` +
				`WHERE public_id = $1 `),
		).WithArgs(pubID1).WillReturnError(errors.New("db failure"))

		users, statusErr := repo.UsersGetByPublicIDs(testCtx, []uuidPkg.UUIDV7{pubID1})
		if len(users) != 0 {
			t.Errorf("expected empty users slice, got %+v", users)
		}
		if statusErr == nil {
			t.Errorf("expected non-nil status error, got nil")
		}
		if statusErr.Code != http.StatusInternalServerError {
			t.Errorf("Code = %d, want %d", statusErr.Code, http.StatusInternalServerError)
		}
	})
}
