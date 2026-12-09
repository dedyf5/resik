// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package mysql provides the MySQL implementation of the user repository.
package mysql

import (
	"gorm.io/gorm"
)

// UserRepo provides MySQL persistence operations for user records.
type UserRepo struct {
	DB *gorm.DB
}

// New creates a new UserRepo backed by the given GORM database instance.
func New(db *gorm.DB) *UserRepo {
	return &UserRepo{
		DB: db,
	}
}
