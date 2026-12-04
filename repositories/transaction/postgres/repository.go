// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package postgres provides a GORM PostgreSQL implementation of the Transaction repository.
package postgres

import (
	"gorm.io/gorm"
)

// TransactionRepo accesses transaction records and omzet aggregations in PostgreSQL using GORM.
type TransactionRepo struct {
	DB *gorm.DB
}

// New creates a new TransactionRepo backed by the provided GORM database connection.
func New(db *gorm.DB) *TransactionRepo {
	return &TransactionRepo{
		DB: db,
	}
}
