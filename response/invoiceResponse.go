package response

import "time"

type ClientInvoiceResponse struct {
	ClientID             string     `json:"client_id"`
	Name                 string     `json:"name"`
	Email                string     `json:"email"`
	Amount               int        `json:"amount"`
	AmountFormatted      string     `json:"amount_formatted"`
	AdminFee             int        `json:"admin_fee"`
	AdminFeeFormatted    string     `json:"admin_fee_formatted"`
	AmountTotal          int        `json:"amount_total"`
	AmountTotalFormatted string     `json:"amount_total_formatted"`
	InvoiceNumber        string     `json:"invoice_number"`
	PaymentMethod        string     `json:"payment_method"`
	CreatedDate          string     `json:"created_date"`
	LastPaymentDate      *time.Time `json:"last_payment_date"`
	Type                 string     `json:"type"`
	Version              string     `json:"version"`
	DataInquiry          string     `json:"data_inquiry"`
	VANumber             *string    `json:"va_number,omitempty"`
	VANumberFormatted    *string    `json:"va_number_formatted,omitempty"`
	URLCC                *string    `json:"url_cc,omitempty"`
}

type InvoiceResponseFromMaja struct {
	Code      string      `json:"code"`
	Data      InvoiceData `json:"data"`
	Message   string      `json:"message"`
	Success   bool        `json:"success"`
	Timestamp string      `json:"timestamp"`
}

type InvoiceData struct {
	ActiveDate      *time.Time    `json:"activeDate"`
	Address         *string       `json:"address"`
	Amount          int           `json:"amount"`
	Attribute1      string        `json:"attribute1"`
	Attribute2      string        `json:"attribute2"`
	Attribute3      *string       `json:"attribute3"`
	Attribute4      *string       `json:"attribute4"`
	Attribute5      *string       `json:"attribute5"`
	Attributes      []interface{} `json:"attributes"`
	Currency        string        `json:"currency"`
	Customer        CustomerInfo  `json:"customer"`
	Date            string        `json:"date"`
	Email           string        `json:"email"`
	Items           []Item        `json:"items"`
	MaximumPayment  *int          `json:"maximumPayment"`
	Merchant        MerchantInfo  `json:"merchant"`
	MinimumPayment  *int          `json:"minimumPayment"`
	Name            string        `json:"name"`
	Number          string        `json:"number"`
	OpenPayment     bool          `json:"openPayment"`
	Paid            bool          `json:"paid"`
	PartialyPaid    bool          `json:"partialyPaid"`
	PaymentMethod   string        `json:"paymentMethod"`
	Phone           *string       `json:"phone"`
	RemainingAmount int           `json:"remainingAmount"`
	SequenceNumber  int           `json:"sequenceNumber"`
	TotalPayment    int           `json:"totalPayment"`
	TransactionID   string        `json:"transactionId"`
	VA              string        `json:"va"`
}

type CustomerInfo struct {
	Active     bool    `json:"active"`
	Address    *string `json:"address"`
	Attribute1 string  `json:"attribute1"`
	Attribute2 string  `json:"attribute2"`
	Attribute3 *string `json:"attribute3"`
	Attribute4 *string `json:"attribute4"`
	Attribute5 *string `json:"attribute5"`
	Code       string  `json:"code"`
	Email      string  `json:"email"`
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Phone      *string `json:"phone"`
}

type Item struct {
	Amount      int    `json:"amount"`
	Description string `json:"description"`
	Qty         int    `json:"qty"`
	UnitPrice   int    `json:"unitPrice"`
}

type MerchantInfo struct {
	Address                string  `json:"address"`
	Code                   string  `json:"code"`
	Email                  string  `json:"email"`
	EnableInvoicesMail     bool    `json:"enableInvoicesMail"`
	EnableInvoicesSms      bool    `json:"enableInvoicesSms"`
	EnableInvoicesWhatsApp bool    `json:"enableInvoicesWhatsApp"`
	EnablePaymentsMail     bool    `json:"enablePaymentsMail"`
	EnablePaymentsSms      bool    `json:"enablePaymentsSms"`
	EnablePaymentsWhatsApp bool    `json:"enablePaymentsWhatsApp"`
	ID                     string  `json:"id"`
	Logo                   string  `json:"logo"`
	Name                   string  `json:"name"`
	Phone                  *string `json:"phone"`
	Type                   string  `json:"type"`
	WebhookUrl             string  `json:"webhookUrl"`
}
