// Package model holds the types shared by every layer.
package model

import "time"

type Status string

const (
	StatusPending    Status = "PENDING"
	StatusSuccessful Status = "SUCCESSFUL"
	StatusFailed     Status = "FAILED"
)

// Transaction is one school-fee payment attempt. It is stored as-is in Firestore
// (collection "transactions", document id = ReferenceID) or in the local JSON file.
type Transaction struct {
	ReferenceID            string    `json:"referenceId" firestore:"referenceId"`
	StudentName            string    `json:"studentName" firestore:"studentName"`
	Email                  string    `json:"email" firestore:"email"`
	FeeIDs                 []string  `json:"feeIds" firestore:"feeIds"`
	PhoneNumber            string    `json:"phoneNumber" firestore:"phoneNumber"`
	AmountXAF              int64     `json:"amountXAF" firestore:"amountXAF"`
	Status                 Status    `json:"status" firestore:"status"`
	FinancialTransactionID string    `json:"financialTransactionId" firestore:"financialTransactionId"`
	Reason                 string    `json:"reason" firestore:"reason"`
	Currency               string    `json:"currency" firestore:"currency"` // currency actually sent to MTN (EUR in sandbox)
	CreatedAt              time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt" firestore:"updatedAt"`
}
