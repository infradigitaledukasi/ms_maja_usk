package helpers

// func PushNotifTopUpDoku(idUserApplication uint) (string, error) {
// 	fireBaseAuthKey := os.Getenv("FIREBASE_AUTH_KEY")
// 	decodedKey, err := Base64Decode(fireBaseAuthKey)
// 	if err != nil {
// 		return "Failed process push notification - service key decode process", err
// 	}

// 	opts := []option.ClientOption{option.WithCredentialsJSON(decodedKey)}

// 	// Initialize firebase app
// 	app, err := firebase.NewApp(context.Background(), nil, opts...)

// 	if err != nil {
// 		return "Failed process push notification - firebase initialization process", err
// 	}

// 	fcmClient, err := app.Messaging(context.Background())

// 	if err != nil {
// 		return "Failed push notification process - Firebase client initialization process", err
// 	}

// 	var deviceTokens []string
// 	if err = database.Gorm.
// 		Model(&model.UserDevice{}).
// 		Where("user_application_id = ?", idUserApplication).
// 		Pluck("fcm_token", &deviceTokens).Error; err != nil {
// 		return "Failed prosess push notification - process of getting the user's fcm token", err
// 	}

// 	_, err = fcmClient.SendMulticast(context.Background(), &messaging.MulticastMessage{
// 		Notification: &messaging.Notification{
// 			Title: "Top up ui pay Notification",
// 			Body:  "You have new top up ui pay notification",
// 		},
// 		Tokens: deviceTokens,
// 		Data: map[string]string{
// 			"id_user_application": fmt.Sprint(idUserApplication),
// 			"page":                "top-up-doku-pay-page",
// 		},
// 	})

// 	if err != nil {
// 		return "Failed the push notification process - the process of sending notifications", err
// 	}

// 	return "Succeed", nil
// }

// func PushNotifBNI(idUserApplication uint, title string, body string) (string, error) {
// 	fireBaseAuthKey := os.Getenv("FIREBASE_AUTH_KEY")
// 	decodedKey, err := Base64Decode(fireBaseAuthKey)
// 	if err != nil {
// 		return "Failed process push notification - service key decode process", err
// 	}

// 	opts := []option.ClientOption{option.WithCredentialsJSON(decodedKey)}

// 	// Initialize firebase app
// 	app, err := firebase.NewApp(context.Background(), nil, opts...)

// 	if err != nil {
// 		return "Failed process push notification - firebase initialization process", err
// 	}

// 	fcmClient, err := app.Messaging(context.Background())

// 	if err != nil {
// 		return "Failed push notification process - Firebase client initialization process", err
// 	}

// 	var deviceTokens []string
// 	if err = database.Gorm.
// 		Model(&model.UserDevice{}).
// 		Where("user_application_id = ?", idUserApplication).
// 		Pluck("fcm_token", &deviceTokens).Error; err != nil {
// 		fmt.Print("Error decoding 4")
// 		return "Failed prosess push notification - process of getting the user's fcm token", err
// 	}

// 	_, err = fcmClient.SendMulticast(context.Background(), &messaging.MulticastMessage{
// 		Notification: &messaging.Notification{
// 			Title: title,
// 			Body:  body,
// 		},
// 		Tokens: deviceTokens,
// 		Data: map[string]string{
// 			"id_user_application": fmt.Sprint(idUserApplication),
// 			"page":                "notify-bni-page",
// 		},
// 	})

// 	if err != nil {
// 		return "Failed the push notification process - the process of sending notifications", err
// 	}

// 	return "Succeed", nil
// }

// func PushNotifPaymentSahabatMakara(idUser uint, idPayment uint) (string, error) {
// 	fireBaseAuthKey := os.Getenv("FIREBASE_AUTH_KEY")
// 	decodedKey, err := Base64Decode(fireBaseAuthKey)
// 	if err != nil {
// 		return "Gagal proses push notifikasi - proses decode service key", err
// 	}

// 	opts := []option.ClientOption{option.WithCredentialsJSON(decodedKey)}

// 	// Initialize firebase app
// 	app, err := firebase.NewApp(context.Background(), nil, opts...)

// 	if err != nil {
// 		return "Gagal proses push notifikasi - proses inisialisasi firebase", err
// 	}

// 	fcmClient, err := app.Messaging(context.Background())

// 	if err != nil {
// 		return "Gagal proses push notifikasi - proses inisialisasi firebase klien", err
// 	}

// 	var deviceTokens []string
// 	if err = database.Gorm.
// 		Model(&model.UserDevice{}).
// 		Where("user_application_id = ?", idUser).
// 		Pluck("fcm_token", &deviceTokens).Error; err != nil {
// 		return "Gagal proses push notifikasi - proses mendapatkan fcm token pengguna", err
// 	}

// 	_, err = fcmClient.SendMulticast(context.Background(), &messaging.MulticastMessage{
// 		Notification: &messaging.Notification{
// 			Title: "Sahabat Makara Payment Notification",
// 			Body:  "You have new payment notification",
// 		},
// 		Tokens: deviceTokens,
// 		Data: map[string]string{
// 			"id_sahabat_makara_payment": fmt.Sprint(idPayment),
// 			"page":                      "sahabat-makara-pay-page",
// 		},
// 	})

// 	if err != nil {
// 		return "Gagal proses push notifikasi - proses kirim notifikasi", err
// 	}

// 	return "Berhasil", nil
// }

// func PushNotifTransferDoku(idUserApplication uint) (string, error) {
// 	fireBaseAuthKey := os.Getenv("FIREBASE_AUTH_KEY")
// 	decodedKey, err := Base64Decode(fireBaseAuthKey)
// 	if err != nil {
// 		return "Failed process push notification - service key decode process", err
// 	}

// 	opts := []option.ClientOption{option.WithCredentialsJSON(decodedKey)}

// 	// Initialize firebase app
// 	app, err := firebase.NewApp(context.Background(), nil, opts...)

// 	if err != nil {
// 		return "Failed process push notification - firebase initialization process", err
// 	}

// 	fcmClient, err := app.Messaging(context.Background())

// 	if err != nil {
// 		return "Failed push notification process - Firebase client initialization process", err
// 	}

// 	var deviceTokens []string
// 	if err = database.Gorm.
// 		Model(&model.UserDevice{}).
// 		Where("user_application_id = ?", idUserApplication).
// 		Pluck("fcm_token", &deviceTokens).Error; err != nil {
// 		return "Failed prosess push notification - process of getting the user's fcm token", err
// 	}

// 	_, err = fcmClient.SendMulticast(context.Background(), &messaging.MulticastMessage{
// 		Notification: &messaging.Notification{
// 			Title: "Transfer e-wallet Notification",
// 			Body:  "You have new Transfer e-wallet ui pay notification",
// 		},
// 		Tokens: deviceTokens,
// 		Data: map[string]string{
// 			"id_user_application": fmt.Sprint(idUserApplication),
// 			"page":                "transfer-e-wallet-ui-pay-page",
// 		},
// 	})

// 	if err != nil {
// 		return "Failed the push notification process - the process of sending notifications", err
// 	}

// 	return "Succeed", nil
// }
