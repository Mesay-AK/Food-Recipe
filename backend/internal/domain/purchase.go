package domain

// PurchaseStatus is the lifecycle of a purchase: pending -> success | failed.
type PurchaseStatus string

const (
	PurchasePending PurchaseStatus = "pending"
	PurchaseSuccess PurchaseStatus = "success"
	PurchaseFailed  PurchaseStatus = "failed"
)

// Purchase records that a user is buying (or bought) a recipe. Amount is a decimal
// string in ETB; TxRef is the unique payment reference shared with the gateway.
type Purchase struct {
	ID       string
	UserID   string
	RecipeID int
	Amount   string
	Status   PurchaseStatus
	TxRef    string
}

// Checkout is what a payment gateway needs to start a payment.
type Checkout struct {
	Amount      string // decimal string
	Currency    string
	Email       string
	FirstName   string
	TxRef       string
	CallbackURL string // optional
	ReturnURL   string
}

// TransactionStatus is the gateway's verdict on a payment, in our own vocabulary.
type TransactionStatus string

const (
	TransactionPending TransactionStatus = "pending" // not finished (or unknown)
	TransactionPaid    TransactionStatus = "paid"
	TransactionFailed  TransactionStatus = "failed" // failed or cancelled
)

// Transaction is the authoritative state of a payment as reported by the gateway.
type Transaction struct {
	Status   TransactionStatus
	Amount   string // decimal string
	Currency string
}
