package models

import "time"

type LogApi struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	Name         string `json:"name" gorm:"type:varchar(100);not null;index"`
	Url          string `json:"url" gorm:"type:varchar(250);not null;index"`
	Method       string `json:"method" gorm:"type:varchar(50);not null;index"`
	Header       string `json:"header" gorm:"type:text"`
	RequestParam string `json:"request_param" gorm:"type:text"`
	RequestBody  string `json:"request_body" gorm:"type:text"`
	Response     string `json:"response" gorm:"type:text;null"`

	CreatedBy string       `json:"created_by" gorm:"index"`
	Creator   *OauthClient `gorm:"foreignKey:CreatedBy;references:client_id"`

	UpdatedBy *string      `json:"updated_by" gorm:"index;type:varchar(255);null"`
	Updater   *OauthClient `gorm:"foreignKey:UpdatedBy;references:client_id"`

	CreatedAt *time.Time `json:"created_at" gorm:"index"`
	UpdatedAt *time.Time `json:"updated_at" gorm:"index"`
}
