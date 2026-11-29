// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package check defines the health check repository contract and factory for
// instantinating driver-specific health check implementations.
package check

import (
	"database/sql"

	"github.com/dedyf5/resik/config"
	"github.com/dedyf5/resik/drivers"
	checkEntity "github.com/dedyf5/resik/entities/check"
	"github.com/dedyf5/resik/repositories/check/mysql"
	"github.com/dedyf5/resik/repositories/check/postgres"
)

//go:generate mockgen -source check.go -package mock -destination ./mock/check.go

// ICheck defines the interface for checking dependency health status.
type ICheck interface {
	Check() checkEntity.CheckDetail
}

// New returns an ICheck implementation for the configured database engine,
// or nil if the engine is unsupported.
func New(db *sql.DB, config config.Config) ICheck {
	switch config.Database.Engine {
	case drivers.MySQL:
		return mysql.New(db, config)
	case drivers.PostgreSQL:
		return postgres.New(db, config)
	}
	return nil
}
