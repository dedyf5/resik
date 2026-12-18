// Resik
// Author: Dedy Fajar Setyawan
// See: https://github.com/dedyf5/resik

package dto

import (
	trxEntity "github.com/dedyf5/resik/entities/transaction"
	userEntity "github.com/dedyf5/resik/entities/user"
	uuidPkg "github.com/dedyf5/resik/pkg/uuid"
)

// Transaction represents a transaction entity enriched with resolved creator and updater
// user details.
type Transaction struct {
	trxEntity.Transaction
	Creator *userEntity.User
	Updater *userEntity.User
}

// TransactionFromEntity maps a transaction entity into a dto.Transaction and attaches matching
// creator and updater users from users when present.
func TransactionFromEntity(trx trxEntity.Transaction, users map[uuidPkg.UUIDV7]userEntity.User) Transaction {
	var creator, updater *userEntity.User
	if user, ok := users[trx.CreatedByPublicID]; ok {
		creator = &user
	}
	if user, ok := users[trx.UpdatedByPublicID]; ok {
		updater = &user
	}

	return Transaction{
		Transaction: trx,
		Creator:     creator,
		Updater:     updater,
	}
}

// Transactions represents a slice of Transaction DTOs.
type Transactions []Transaction

// TransactionsFromEntity converts a slice of transaction entities into Transactions DTOs,
// returning an empty non-nil slice when trxs is empty.
func TransactionsFromEntity(trxs trxEntity.Transactions, users map[uuidPkg.UUIDV7]userEntity.User) Transactions {
	n := len(trxs)
	if n == 0 {
		return Transactions{}
	}

	res := make(Transactions, n)

	for i, trx := range trxs {
		res[i] = TransactionFromEntity(trx, users)
	}

	return res
}

// TransactionsResult holds a paginated or filtered list of transactions along with the total
// matching record count.
type TransactionsResult struct {
	Data  Transactions
	Total int64
}

var (
	// TransactionsResultEmpty represents an empty TransactionsResult with an initialized
	// empty Data slice and zero Total.
	TransactionsResultEmpty = TransactionsResult{
		Data: Transactions{},
	}
)
