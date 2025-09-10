package migrations

import (
	"fmt"

	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"gorm.io/gorm"
)

func Migrate(gorm *gorm.DB) {
	err := gorm.AutoMigrate(
		&models.OauthClient{},
		&models.OauthToken{},
		&models.LogApi{},
		&models.PaymentType{},
		&models.InvoiceRegistration{},
	)

	if err != nil {
		panic(fmt.Sprintf("AutoMigrate failed: %v", err))
	} else {
		fmt.Println("AutoMigrate success ✅")
	}
}
