package models

import "time"

type InvoiceRegistration struct {
	ID                     uint        `json:"id" gorm:"primary_key"`
	ClientID               *string     `gorm:"index;type:varchar(100);not null" json:"client_id"`
	Client                 OauthClient `gorm:"foreignKey:ClientID;references:client_id"`
	Name                   string      `json:"name" validate:"required"`
	Email                  string      `json:"email" validate:"required"`
	Type                   string      `json:"type" validate:"required"`
	Version                string      `json:"version,omitempty"`
	Attribute1             string      `json:"attribute1,omitempty"`
	Attribute2             string      `json:"attribute2,omitempty"`
	Amount                 float64     `json:"amount" validate:"required,min=1"`
	AmountDescription      string      `json:"amount_description" validate:"required"`
	AdminFee               float64     `json:"admin_fee" validate:"required,min=0"`
	AdminFeeDescription    string      `json:"admin_fee_description" validate:"required"`
	ShippingFee            float64     `json:"shipping_fee,omitempty"`
	ShippingFeeDescription string      `json:"shipping_fee_description,omitempty"`
	AmountTotal            *float64    `json:"amount_total,omitempty"`
	VaNumber               string      `json:"va_number,omitempty" gorm:"index"`
	InvoiceNumber          string      `json:"invoice_number,omitempty" gorm:"uniqueIndex"`
	PaymentMethod          string      `json:"payment_method,omitempty"`
	LastPaymentDate        string      `json:"last_payment_date,omitempty"`
	UrlCC                  string      `json:"url_cc,omitempty"`
	DataInquiry            string      `json:"data_inquiry,omitempty" gorm:"type:text"`
	CallbackCode           string      `json:"callback_code,omitempty"`
	CallbackMessage        string      `json:"callback_message,omitempty"`

	CreatedBy string       `json:"created_by" gorm:"index"`
	Creator   *OauthClient `gorm:"foreignKey:CreatedBy;references:client_id"`

	UpdatedBy *string      `json:"updated_by" gorm:"index;type:varchar(255);null"`
	Updater   *OauthClient `gorm:"foreignKey:UpdatedBy;references:client_id"`

	CreatedAt *time.Time `json:"created_at" gorm:"index"`
	UpdatedAt *time.Time `json:"updated_at" gorm:"index"`
}
