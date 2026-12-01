package models

// InitiatePaymentRequest is the client's request to buy a recipe. Price, buyer and
// reference are all decided server-side.
type InitiatePaymentRequest struct {
	RecipeID int `json:"recipe_id" binding:"required,gt=0"`
}

// ChapaInitRequest is the outbound payload for Chapa's initialize endpoint.
type ChapaInitRequest struct {
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name,omitempty"`
	TxRef       string `json:"tx_ref"`
	CallbackURL string `json:"callback_url,omitempty"`
	ReturnURL   string `json:"return_url"`
}

type ChapaInitResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		CheckoutURL string `json:"checkout_url"`
	} `json:"data"`
}

type ChapaVerifyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		TxRef    string `json:"tx_ref"`
		Status   string `json:"status"`
		Currency string `json:"currency"`
		Amount   any    `json:"amount"` // Chapa sends a string or a number
	} `json:"data"`
}

type Purchase struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Amount   string `json:"amount"`
	Status   string `json:"status"` // pending | success | failed
	RecipeID int64  `json:"recipe_id"`
	TxRef    string `json:"tx_ref"`
}
