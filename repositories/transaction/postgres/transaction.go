// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package postgres

import (
	"errors"
	"net/http"

	"github.com/dedyf5/resik/ctx"
	trxEntity "github.com/dedyf5/resik/entities/transaction"
	paramTrx "github.com/dedyf5/resik/entities/transaction/param"
	"github.com/dedyf5/resik/pkg/goku"
	resPkg "github.com/dedyf5/resik/pkg/response"
	"gorm.io/gorm"
)

const (
	orderPeriodKey = "period"
	orderOmzetKey  = "omzet"
)

// TransactionInsert inserts a new transaction record into PostgreSQL.
func (r *TransactionRepo) TransactionInsert(ctx *ctx.Ctx, transaction *trxEntity.Transaction) (ok bool, err *resPkg.Status) {
	result := r.DB.WithContext(ctx.Context).Create(transaction)
	if result.Error != nil {
		return false, resPkg.NewStatusError(http.StatusInternalServerError, result.Error)
	}
	return true, nil
}

// TransactionUpdate updates an existing transaction record matched by public ID.
func (r *TransactionRepo) TransactionUpdate(ctx *ctx.Ctx, trx *trxEntity.Transaction) (ok bool, err *resPkg.Status) {
	sql := "UPDATE " + trxEntity.TABLE_NAME + `
		SET 
			organization_public_id = ?, organization_name = ?,
			branch_public_id = ?, branch_name = ?,
			bill_total = ?, transacted_at = ?,
			updated_at = ?, updated_by_public_id = ?
		WHERE public_id = ?`
	result := r.DB.WithContext(ctx.Context).
		Exec(sql,
			trx.OrganizationPublicID, trx.OrganizationName,
			trx.BranchPublicID, trx.BranchName,
			trx.BillTotal, trx.TransactedAt,
			trx.UpdatedAt, trx.UpdatedByPublicID,
			trx.PublicID)
	if result.Error != nil {
		return false, resPkg.NewStatusError(http.StatusInternalServerError, result.Error)
	}
	return true, nil
}

// TransactionGetByPublicID retrieves a transaction by its public ID scoped to
// the allowed branch public IDs. Its returns nil without an error status when
// no matching record is found.
func (r *TransactionRepo) TransactionGetByPublicID(param *paramTrx.TransactionPublicID) (transaction *trxEntity.Transaction, err *resPkg.Status) {
	query := r.DB.WithContext(param.Ctx.Context).Table(trxEntity.TABLE_NAME).
		Where("public_id = ?", param.PublicID).
		Where("branch_public_id IN ?", param.BranchPublicIDs)
	errQuery := query.First(&transaction).Error
	if errQuery != nil {
		if errors.Is(errQuery, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// TransactionsGetData retrieves a paginated and optionally ordered list of
// transactions matching the given query parameters.
func (r *TransactionRepo) TransactionsGetData(param *paramTrx.TransactionsGet) (transactions trxEntity.Transactions, err *resPkg.Status) {
	query := r.TransactionsBaseQuery(param)

	query = query.Select("*").
		Limit(param.Filter.LimitOrDefault()).
		Offset(param.Filter.Offset())

	if len(param.Orders) > 0 {
		orderMap := map[string]string{
			"branch_name":       "branch_name",
			"organization_name": "organization_name",
			"transacted_at":     "transacted_at",
		}
		order, err := goku.OrdersQueryBuilder(param.Orders, orderMap)
		if err != nil {
			return nil, resPkg.NewStatusError(http.StatusInternalServerError, err)
		}
		query = query.Order(order)
	}

	errQuery := query.Find(&transactions).Error
	if errQuery != nil {
		return nil, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// TransactionsGetTotal returns the total count of transactions matching the given
// query parameters.
func (r *TransactionRepo) TransactionsGetTotal(param *paramTrx.TransactionsGet) (total int64, err *resPkg.Status) {
	query := r.TransactionsBaseQuery(param).Select("COUNT(id) AS total")
	errQuery := query.Take(&total).Error
	if errQuery != nil {
		return 0, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// TransactionsBaseQuery constructs the base GORM query for filtering
// transactions by branch public IDs, transaction time range, and search keyword.
func (r *TransactionRepo) TransactionsBaseQuery(param *paramTrx.TransactionsGet) (query *gorm.DB) {
	query = r.DB.WithContext(param.Ctx.Context).Table(trxEntity.TABLE_NAME)

	if len(param.BranchPublicIDs) == 1 {
		query = query.Where("branch_public_id = ?", param.BranchPublicIDs[0])
	} else {
		query = query.Where("branch_public_id IN ?", param.BranchPublicIDs)
	}

	if param.DatetimeStart != nil {
		query = query.Where("transacted_at >= ?", param.DatetimeStart)
	}

	if param.DatetimeEnd != nil {
		query = query.Where("transacted_at < ?", param.DatetimeEnd)
	}

	if param.Filter.Search != "" {
		query = query.Where("organization_name ILIKE ? OR branch_name ILIKE ?", "%"+param.Filter.Search+"%", "%"+param.Filter.Search+"%")
	}

	return
}

// TransactionDelete deletes a transaction by its public ID scoped to the allowed
// branch public IDs.
func (r *TransactionRepo) TransactionDelete(param *paramTrx.TransactionPublicID) (ok bool, err *resPkg.Status) {
	sql := "DELETE FROM " + trxEntity.TABLE_NAME + " WHERE public_id = ? AND branch_public_id IN ?"
	result := r.DB.WithContext(param.Ctx.Context).Exec(sql, param.PublicID, param.BranchPublicIDs)
	if result.Error != nil {
		return false, resPkg.NewStatusError(http.StatusInternalServerError, result.Error)
	}
	return true, nil
}

// OrganizationOmzetGetData retrieves a paginated and optionally ordered list of
// grouped organization omzet records matching the query parameters.
func (r *TransactionRepo) OrganizationOmzetGetData(param *paramTrx.OrganizationOmzetGet) (res []trxEntity.OrganizationOmzet, err *resPkg.Status) {
	query, err := r.OrganizationOmzetGetQuery(param)
	if err != nil {
		return res, err
	}

	query = query.
		Limit(param.Filter.LimitOrDefault()).
		Offset(param.Filter.Offset())

	if len(param.Orders) > 0 {
		orderMap := map[string]string{
			orderPeriodKey: "period",
			orderOmzetKey:  "omzet",
		}
		order, err := goku.OrdersQueryBuilder(param.Orders, orderMap)
		if err != nil {
			return nil, resPkg.NewStatusError(http.StatusInternalServerError, err)
		}
		query = query.Order(order)
	}

	errQuery := query.Find(&res).Error
	if errQuery != nil {
		return res, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// OrganizationOmzetGetTotal returns the total count of grouped organization
// omzet rows matching the query parameters.
func (r *TransactionRepo) OrganizationOmzetGetTotal(param *paramTrx.OrganizationOmzetGet) (total int64, err *resPkg.Status) {
	query, err := r.OrganizationOmzetGetQuery(param)
	if err != nil {
		return 0, err
	}
	query = r.DB.
		WithContext(param.Ctx.Context).
		Select("COUNT(x.organization_public_id)").
		Table("(?) AS x", query)
	errQuery := query.Take(&total).Error
	if errQuery != nil {
		return 0, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// OrganizationOmzetGetQuery builds the grouped GORM query calculating omzet per period
// in the requested timezone for an organization.
func (r *TransactionRepo) OrganizationOmzetGetQuery(param *paramTrx.OrganizationOmzetGet) (query *gorm.DB, err *resPkg.Status) {
	query = r.DB.
		WithContext(param.Ctx.Context).
		Select(`
		t1.organization_public_id,
		t1.organization_name,
		TO_CHAR((t1.transacted_at AT TIME ZONE 'UTC') AT TIME ZONE ?, ?) AS period,
		SUM(t1.bill_total) AS omzet
		`, param.GroupPeriod.Timezone, param.GroupPeriod.Mode.DateFormatPSQL()).
		Table(trxEntity.TABLE_NAME+" AS t1").
		Where("t1.organization_public_id = ?", param.OrganizationPublicID).
		Where("t1.transacted_at >= ? AND t1.transacted_at < ?", param.GroupPeriod.DatetimeStartString(), param.GroupPeriod.DatetimeEndString()).
		Group("t1.organization_public_id, t1.organization_name, period")
	if search := param.Filter.Search; search != "" {
		query = query.Where("t1.organization_name ILIKE ?", "%"+search+"%")
	}
	return
}

// BranchOmzetGetData retrieves a paginated and optionally ordered list of
// grouped branch omzet records matching the query parameters.
func (r *TransactionRepo) BranchOmzetGetData(param *paramTrx.BranchOmzetGet) (res []trxEntity.BranchOmzet, err *resPkg.Status) {
	query, err := r.BranchOmzetGetQuery(param)
	if err != nil {
		return res, err
	}

	query = query.
		Limit(param.Filter.LimitOrDefault()).
		Offset(param.Filter.Offset())

	if len(param.Orders) > 0 {
		orderMap := map[string]string{
			orderPeriodKey: "period",
			orderOmzetKey:  "omzet",
		}
		order, err := goku.OrdersQueryBuilder(param.Orders, orderMap)
		if err != nil {
			return nil, resPkg.NewStatusError(http.StatusInternalServerError, err)
		}
		query = query.Order(order)
	}

	errQuery := query.Find(&res).Error
	if errQuery != nil {
		return res, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// BranchOmzetGetTotal returns the total count of grouped branch omzet rows
// matching the query parameters.
func (r *TransactionRepo) BranchOmzetGetTotal(param *paramTrx.BranchOmzetGet) (total int64, err *resPkg.Status) {
	query, status := r.BranchOmzetGetQuery(param)
	if status != nil {
		return 0, status
	}
	query = r.DB.
		WithContext(param.Ctx.Context).
		Select("COUNT(x.branch_public_id)").
		Table("(?) AS x", query)
	errQuery := query.Take(&total).Error
	if errQuery != nil {
		return 0, resPkg.NewStatusError(http.StatusInternalServerError, errQuery)
	}
	return
}

// BranchOmzetGetQuery builds the grouped GORM query calculating omzet per period
// in the requested timezone for a branch.
func (r *TransactionRepo) BranchOmzetGetQuery(param *paramTrx.BranchOmzetGet) (query *gorm.DB, err *resPkg.Status) {
	query = r.DB.
		WithContext(param.Ctx.Context).
		Select(`
		t1.organization_public_id,
		t1.organization_name,
		t1.branch_public_id,
		t1.branch_name,
		TO_CHAR((t1.transacted_at AT TIME ZONE 'UTC') AT TIME ZONE ?, ?) AS period,
		SUM(t1.bill_total) AS omzet
		`, param.GroupPeriod.Timezone, param.GroupPeriod.Mode.DateFormatPSQL()).
		Table(trxEntity.TABLE_NAME+" AS t1").
		Where("t1.branch_public_id = ?", param.BranchPublicID).
		Where("t1.transacted_at >= ? AND t1.transacted_at < ?", param.GroupPeriod.DatetimeStartString(), param.GroupPeriod.DatetimeEndString()).
		Group("t1.organization_public_id, t1.organization_name, t1.branch_public_id, t1.branch_name, period")
	if search := param.Filter.Search; search != "" {
		query = query.Where("t1.organization_name ILIKE ? OR t1.branch_name ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	return
}
