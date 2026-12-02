// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package postgres

import (
	"errors"
	"net/http"

	"github.com/dedyf5/resik/ctx"
	branchEntity "github.com/dedyf5/resik/entities/branch"
	resPkg "github.com/dedyf5/resik/pkg/response"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
	"gorm.io/gorm"
)

// BranchGetByPublicID retrieves a branch along with its preloaded organization
// by public ID. It returns nil without an error status when no matching record
// is found.
func (r *OrganizationRepo) BranchGetByPublicID(ctx *ctx.Ctx, branchPublicID *uuidPkg.UUIDV7) (branch *branchEntity.Branch, err *resPkg.Status) {
	query := r.DB.WithContext(ctx.Context).
		Table(branchEntity.TABLE_NAME).
		Preload("Organization").
		Where("public_id = ?", branchPublicID).
		First(&branch)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, resPkg.NewStatusError(http.StatusInternalServerError, query.Error)
	}
	return
}
