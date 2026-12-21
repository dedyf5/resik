// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package response

import (
	"time"

	commonCore "github.com/dedyf5/resik/core/common"
	dtoTrx "github.com/dedyf5/resik/core/transaction/dto"
)

// TransactionDetailFromDTO converts a transaction DTO into a TransactionDetail response,
// returning nil when src is nil and formatting timestamps as RFC3339.
func TransactionDetailFromDTO(src *dtoTrx.Transaction) *TransactionDetail {
	if src == nil {
		return nil
	}

	return &TransactionDetail{
		Id:           src.PublicID.String32(),
		BillTotal:    src.BillTotal,
		TransactedAt: src.TransactedAt.Format(time.RFC3339),
		Branch: &commonCore.Branch{
			Id:   src.BranchPublicID.String32(),
			Name: src.BranchName,
			Organization: &commonCore.Organization{
				Id:   src.OrganizationPublicID.String32(),
				Name: src.OrganizationName,
			},
		},
		CreatedAt: src.CreatedAt.Format(time.RFC3339),
		Creator:   commonCore.UserFromUserEntity(src.Creator),
		UpdatedAt: src.UpdatedAt.Format(time.RFC3339),
		Updater:   commonCore.UserFromUserEntity(src.Updater),
	}
}
