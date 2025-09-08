package models

import "time"

type PaymentType struct {
	ID          uint        `gorm:"primaryKey"`
	ClientID    string      `gorm:"index;type:varchar(100);not null"`
	Client      OauthClient `gorm:"foreignKey:ClientID;references:client_id"`
	Description string      `json:"description" gorm:"type:text;"`
	Domain      string      `json:"domain" gorm:"type:text;index"`
	Method      string      `json:"method" gorm:"type:varchar(10);index"`
	Path        string      `json:"path" gorm:"type:text;"`
	IsActive    bool        `json:"is_active" gorm:"index"`

	CreatedBy string       `json:"created_by" gorm:"index"`
	Creator   *OauthClient `gorm:"foreignKey:CreatedBy;references:client_id"`

	UpdatedBy *string      `json:"updated_by" gorm:"index;type:varchar(255);null"`
	Updater   *OauthClient `gorm:"foreignKey:UpdatedBy;references:client_id"`

	CreatedAt *time.Time `json:"created_at" gorm:"index"`
	UpdatedAt *time.Time `json:"updated_at" gorm:"index"`
}
