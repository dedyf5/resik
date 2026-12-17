// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package request

import (
	"github.com/dedyf5/resik/ctx"
	paramOrganization "github.com/dedyf5/resik/entities/organization/param"
	permisEntity "github.com/dedyf5/resik/entities/permission"
	"github.com/dedyf5/resik/internal/identity"
	"github.com/dedyf5/resik/pkg/goku"
	resPkg "github.com/dedyf5/resik/pkg/response"
)

// ToParam converts an OrganizationListGet protobuf request into an OrganizationsGet
// query parameter, resolving permitted organization IDs for the caller and
// defaulting sort order to "name" when unspecified.
func (m *OrganizationListGet) ToParam(c *ctx.Ctx, resolver identity.IdentityResolver) (result *paramOrganization.OrganizationsGet, err *resPkg.Status) {
	orderStr := "name"
	if m.Order != nil {
		orderStr = m.GetOrder()
	}

	organizationIDs, errRes := resolver.GetOrganizationIDsByPermission(c.Context, c.UserClaims().UserID(), permisEntity.PERMISSION_CODE_ORG_READ)
	if errRes != nil {
		return nil, errRes
	}

	return &paramOrganization.OrganizationsGet{
		Ctx:             c,
		OrganizationIDs: organizationIDs,
		Filter:          *goku.NewFilter(m.GetSearch(), m.GetPage(), m.GetLimit()),
		Orders:          goku.OrdersBuilder(orderStr),
	}, nil
}
