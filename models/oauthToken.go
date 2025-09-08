package models

import (
	"time"
)

type OauthToken struct {
	ID                      uint      `json:"id" gorm:"primaryKey"`
	AccessToken             string    `json:"access_token" gorm:"type:text;not null"`
	ExpiresIn               int       `json:"expires_in" gorm:"type:int"`
	Scope                   string    `json:"scope" gorm:"type:varchar(10);not null"`
	TokenType               string    `json:"token_type" gorm:"type:varchar(20);not null"`
	ExpiredTimestamp        time.Time `json:"expired_timestamp" gorm:"type:timestamp;not null"`
	ClientId                string    `json:"client_id" gorm:"type:varchar(100);not null"`
	ClientSecret            string    `json:"client_secret" gorm:"type:varchar(100);not null"`
	RefreshToken            string    `json:"refresh_token" gorm:"type:text"`
	RefreshExpiredTimestamp time.Time `json:"refresh_expired_timestamp" gorm:"type:timestamp"`
}
