package models

import "time"

type TransactionType string

const (
	Deposit  TransactionType = "DEPOSIT"
	Withdraw TransactionType = "WITHDRAW"
	Transfer TransactionType = "TRANSFER"
)

type Transaction struct {
	Id              string          `json:"id"`
	AccountId       string          `json:"account_id"`
	ReceiverAccount string          `json:"receiver_account,omitempty"`
	Type            TransactionType `json:"type"`
	Amount          float64         `json:"amount"`
	CreatedAt       time.Time       `json:"created_at"`
}
