// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package postgres

import (
	"errors"
	"net/http"

	"github.com/dedyf5/resik/ctx"
	organizationEntity "github.com/dedyf5/resik/entities/organization"
	paramOrganization "github.com/dedyf5/resik/entities/organization/param"
	"github.com/dedyf5/resik/pkg/goku"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"gorm.io/gorm"
)

// OrganizationGetByID retrieves an organization by its internal ID.
// It returns nil without an error status when no matching record is found.
func (r *OrganizationRepo) OrganizationGetByID(ctx *ctx.Ctx, organizationID uint64) (organization *organizationEntity.Organization, err *resPkg.Status) {
	errDB := r.DB.WithContext(ctx.Context).Where("id = ?", organizationID).First(&organization).Error
	if errDB != nil {
		if errors.Is(errDB, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, resPkg.NewStatusError(http.StatusInternalServerError, errDB)
	}
	return
}

// OrganizationsGetData retrieves a paginated and optionally ordered list of organizations
// matching the given query parameters.
func (r *OrganizationRepo) OrganizationsGetData(param *paramOrganization.OrganizationsGet) (organizations organizationEntity.Organizations, err *resPkg.Status) {
	query := r.OrganizationsBaseQuery(param)

	query = query.Select("*").
		Limit(param.Filter.LimitOrDefault()).
		Offset(param.Filter.Offset())

	if len(param.Orders) > 0 {
		orderMap := map[string]string{
			"name":       "name",
			"created_at": "created_at",
			"updated_at": "updated_at",
		}
		order, err := goku.OrdersQueryBuilder(param.Orders, orderMap)
		if err != nil {
			return nil, resPkg.NewStatusError(http.StatusInternalServerError, err)
		}
		query = query.Order(order)
	}

	errQuery := query.Find(&organizations).Error
	if errQuery != nil {
		return nil, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// OrganizationsGetTotal retrieves the total count of organizations matching
// the given query parameters.
func (r *OrganizationRepo) OrganizationsGetTotal(param *paramOrganization.OrganizationsGet) (total int64, err *resPkg.Status) {
	query := r.OrganizationsBaseQuery(param).Select("COUNT(id) AS total")
	errQuery := query.Take(&total).Error
	if errQuery != nil {
		return 0, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// OrganizationsBaseQuery constructs the base GORM query for filtering
// organizations by IDs and search keyword.
func (r *OrganizationRepo) OrganizationsBaseQuery(param *paramOrganization.OrganizationsGet) (query *gorm.DB) {
	query = r.DB.WithContext(param.Ctx.Context).
		Table(organizationEntity.TABLE_NAME)

	if len(param.OrganizationIDs) == 1 {
		query = query.Where("id = ?", param.OrganizationIDs[0])
	} else {
		query = query.Where("id IN ?", param.OrganizationIDs)
	}

	if param.Filter.Search != "" {
		query = query.Where("name ILIKE ?", "%"+param.Filter.Search+"%")
	}
	return
}
