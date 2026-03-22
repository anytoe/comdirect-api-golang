package comdirect

import (
	"strconv"

	"github.com/anytoe/comdirect-api-golang/internal/generated/models"
)

// mapAccountBalance converts generated AccountBalance to domain Account
func mapAccountBalance(ab *models.AccountBalance) *Account {
	if ab == nil {
		return nil
	}

	account := &Account{
		ID: ab.AccountID,
	}

	// Map account master data
	if ab.Account != nil {
		account.DisplayID = ab.Account.AccountDisplayID
		account.IBAN = ab.Account.Iban

		if ab.Account.AccountType != nil {
			account.AccountType = ab.Account.AccountType.Text
		}

		if ab.Account.Currency != nil {
			account.Currency = ab.Account.Currency.Currency
		}
	}

	// Map balance
	if ab.Balance != nil {
		value, _ := strconv.ParseFloat(ab.Balance.Value, 64)
		account.Balance = Money{
			Value:    value,
			Currency: ab.Balance.Unit,
		}
	}

	// Map available cash
	if ab.AvailableCashAmount != nil {
		value, _ := strconv.ParseFloat(ab.AvailableCashAmount.Value, 64)
		account.Available = Money{
			Value:    value,
			Currency: ab.AvailableCashAmount.Unit,
		}
	}

	return account
}

// mapAccountBalances converts a slice of AccountBalance to Account slice
func mapAccountBalances(balances []*models.AccountBalance) []*Account {
	accounts := make([]*Account, 0, len(balances))
	for _, balance := range balances {
		if account := mapAccountBalance(balance); account != nil {
			accounts = append(accounts, account)
		}
	}
	return accounts
}

// mapTransaction converts a generated AccountTransaction to domain Transaction
func mapTransaction(t *models.AccountTransaction) *Transaction {
	if t == nil {
		return nil
	}

	tx := &Transaction{
		Reference:     t.Reference,
		BookingStatus: t.BookingStatus,
		RemittanceInfo: t.RemittanceInfo,
		ValutaDate:    t.ValutaDate,
	}

	if t.BookingDate != nil {
		tx.BookingDate = t.BookingDate.Date.String()
	}

	if t.Amount != nil {
		value, _ := strconv.ParseFloat(t.Amount.Value, 64)
		tx.Amount = Money{
			Value:    value,
			Currency: t.Amount.Unit,
		}
	}

	if t.TransactionType != nil {
		tx.TransactionType = t.TransactionType.Text
	}

	tx.Creditor = mapAccountInfo(t.Creditor)
	tx.Debtor = mapAccountInfo(t.Deptor)
	tx.Remitter = mapAccountInfo(t.Remitter)

	return tx
}

// mapTransactions converts a slice of AccountTransaction to Transaction slice
func mapTransactions(transactions []*models.AccountTransaction) []*Transaction {
	result := make([]*Transaction, 0, len(transactions))
	for _, t := range transactions {
		if tx := mapTransaction(t); tx != nil {
			result = append(result, tx)
		}
	}
	return result
}

// mapProductBalance converts a raw JSON map to a domain ProductBalance.
// The primary balance value is extracted based on productType.
func mapProductBalance(item map[string]interface{}) *ProductBalance {
	if item == nil {
		return nil
	}
	pb := &ProductBalance{}
	if val, ok := item["productId"].(string); ok {
		pb.ProductID = val
	}
	if val, ok := item["productType"].(string); ok {
		pb.ProductType = val
	}
	if val, ok := item["clientConnectionType"].(string); ok {
		pb.ClientConnectionType = val
	}

	// Extract the primary balance amount depending on product type
	if balance, ok := item["balance"].(map[string]interface{}); ok {
		pb.Balance = extractPrimaryBalance(pb.ProductType, balance)
	}

	return pb
}

// extractPrimaryBalance picks the relevant AmountValue from the union Balance object.
func extractPrimaryBalance(productType string, balance map[string]interface{}) Money {
	var src map[string]interface{}
	var key string

	switch productType {
	case "ACCOUNT":
		key = "accountBalance"
	case "CARD":
		key = "cardBalance"
	case "DEPOT":
		key = "depotAggregation"
	case "LOAN":
		key = "installmentLoanBalance"
	case "SAVINGS":
		key = "fixedTermSavings"
	}

	if key != "" {
		src, _ = balance[key].(map[string]interface{})
	}

	// Each sub-type uses a different field name for the primary amount
	var amountKey string
	switch productType {
	case "ACCOUNT", "CARD", "LOAN":
		amountKey = "balance"
	case "DEPOT":
		amountKey = "currentValue"
	case "SAVINGS":
		amountKey = "savingsAmount"
	}

	if src != nil {
		if amount, ok := src[amountKey].(map[string]interface{}); ok {
			return parseAmountValue(amount)
		}
	}
	return Money{}
}

func parseAmountValue(m map[string]interface{}) Money {
	var money Money
	if val, ok := m["value"].(string); ok {
		value, _ := strconv.ParseFloat(val, 64)
		money.Value = value
	}
	if val, ok := m["unit"].(string); ok {
		money.Currency = val
	}
	return money
}

// mapProductBalances converts a slice of raw JSON maps to ProductBalance slice
func mapProductBalances(items []map[string]interface{}) []*ProductBalance {
	result := make([]*ProductBalance, 0, len(items))
	for _, item := range items {
		if pb := mapProductBalance(item); pb != nil {
			result = append(result, pb)
		}
	}
	return result
}

// mapDocument converts a raw JSON map to a domain Document
func mapDocument(item map[string]interface{}) *Document {
	if item == nil {
		return nil
	}
	doc := &Document{}
	if val, ok := item["documentId"].(string); ok {
		doc.ID = val
	}
	if val, ok := item["name"].(string); ok {
		doc.Name = val
	}
	if val, ok := item["dateCreation"].(string); ok {
		doc.DateCreated = val
	}
	if val, ok := item["mimeType"].(string); ok {
		doc.MimeType = val
	}
	if val, ok := item["deletable"].(bool); ok {
		doc.Deletable = val
	}
	if val, ok := item["advertisement"].(bool); ok {
		doc.Advertisement = val
	}
	if meta, ok := item["documentMetaData"].(map[string]interface{}); ok {
		if val, ok := meta["archived"].(bool); ok {
			doc.Archived = val
		}
		if val, ok := meta["alreadyRead"].(bool); ok {
			doc.AlreadyRead = val
		}
		if val, ok := meta["dateRead"].(string); ok {
			doc.DateRead = val
		}
	}
	return doc
}

// mapDocuments converts a slice of raw JSON maps to Document slice
func mapDocuments(items []map[string]interface{}) []*Document {
	result := make([]*Document, 0, len(items))
	for _, item := range items {
		if doc := mapDocument(item); doc != nil {
			result = append(result, doc)
		}
	}
	return result
}

func mapAccountInfo(info *models.AccountInformation) *AccountInfo {
	if info == nil {
		return nil
	}
	return &AccountInfo{
		Name: info.HolderName,
		IBAN: info.Iban,
		BIC:  info.Bic,
	}
}
