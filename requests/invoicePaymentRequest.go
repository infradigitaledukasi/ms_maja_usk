package requests

type InvoicePaymentRequest struct {
	Address         *string  `json:"address"`
	Amount          float64  `json:"amount"`
	BankCode        string   `json:"bankCode"`
	BankName        string   `json:"bankName"`
	Channel         string   `json:"channel"`
	Code            string   `json:"code"`
	Date            string   `json:"date"`
	Email           string   `json:"email"`
	ID              string   `json:"id"`
	InvoiceAmount   float64  `json:"invoiceAmount"`
	Message         string   `json:"message"`
	Name            string   `json:"name"`
	Number          string   `json:"number"`
	Phone           *string  `json:"phone"`
	Ref             string   `json:"ref"`
	RemainingAmount float64  `json:"remainingAmount"`
	TotalPaidAmount float64  `json:"totalPaidAmount"`
	Type            string   `json:"type"`
	VA              string   `json:"va"`
	VirtualAccount  string   `json:"virtualAccount"`
	Fee             *float64 `json:"fee"`
}
