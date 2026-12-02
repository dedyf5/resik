// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

// Package postgres provides a GORM PostgreSQL implementation of the organization and branch repository.
package postgres

import "gorm.io/gorm"

// OrganizationRepo accesses organization and branch records in PostgreSQL using GORM.
type OrganizationRepo struct {
	DB *gorm.DB
}

// New creates a new OrganizationRepo backed by the provided GORM database connection
func New(db *gorm.DB) *OrganizationRepo {
	return &OrganizationRepo{
		DB: db,
	}
}
