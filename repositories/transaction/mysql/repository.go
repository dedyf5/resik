// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package mysql provides a GORM MySQL implementation of the Transaction repository.
package mysql

import (
	"gorm.io/gorm"
)

// TransactionRepo accesses transaction records and omzet aggregations in MySQL using GORM.
type TransactionRepo struct {
	DB *gorm.DB
}

// New creates a new TransactionRepo backed by the provided GORM database connection.
func New(db *gorm.DB) *TransactionRepo {
	return &TransactionRepo{
		DB: db,
	}
}
