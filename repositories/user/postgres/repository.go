// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package postgres provides the PostgreSQL implementation of the user repository.
package postgres

import (
	"gorm.io/gorm"
)

// UserRepo provides the PostgreSQL persistence operations for user records.
type UserRepo struct {
	DB *gorm.DB
}

// New creates a new UserRepo backed by the given GORM database instance.
func New(db *gorm.DB) *UserRepo {
	return &UserRepo{
		DB: db,
	}
}
