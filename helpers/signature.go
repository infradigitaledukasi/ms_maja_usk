package helpers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func GetIDESignature(param map[string]string) string {
	payload := fmt.Sprintf("path=%s&verb=%s&token=%s&timestamp=%s&body=%s",
		param["path"], param["verb"], param["token"], param["timestamp"], param["body"])

	hmacHash := hmac.New(sha256.New, []byte(param["client_secret"]))
	hmacHash.Write([]byte(payload))
	signature := base64.StdEncoding.EncodeToString(hmacHash.Sum(nil))

	return signature
}
