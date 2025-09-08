package models

type OauthClient struct {
	ClientId     string `json:"client_id" gorm:"type:varchar(100);primaryKey"`
	ClientSecret string `json:"client_secret" gorm:"type:varchar(100);not null"`
}
