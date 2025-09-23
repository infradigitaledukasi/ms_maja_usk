package helpers

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// EmptyObject represents an empty object with no fields.
type EmptyObject struct {
}

type ApiResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RequestBody struct {
	GrantType    string `json:"grant_type"`
	ClientId     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	UserName     string `json:"username"`
	Password     string `json:"password"`
	Scope        string `json:"scope"`
}

func SetEmptyObject() EmptyObject {
	return EmptyObject{}
}

func SetEmptyArray() []interface{} {
	return []interface{}{}
}

func FormatDateTime(param time.Time) string {
	desiredFormat := "2006-01-02 15:04:05"
	t := param.Format(desiredFormat)
	return t
}

func GetStringPointer(s string) *string {
	return &s
}

func GenerateRandomHexadecimal(length int) string {
	randomBytes := make([]byte, length/2)
	_, err := rand.Read(randomBytes)
	if err != nil {
		panic(err) // handle error here, if any
	}
	return hex.EncodeToString(randomBytes)
}

func GenerateRandomAlphanumeric(length int) string {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seededRand := rand.Reader

	b := make([]byte, length)
	for i := range b {
		randomIndex, err := rand.Int(seededRand, big.NewInt(int64(len(charset))))
		if err != nil {
			panic(err)
		}
		b[i] = charset[randomIndex.Int64()]
	}
	return string(b)
}

func GenerateRandomNumeric(length int) string {
	const numberBytes = "0123456789"
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		panic(err)
	}
	for i := 0; i < length; i++ {
		randomBytes[i] = numberBytes[int(randomBytes[i])%len(numberBytes)]
	}
	return string(randomBytes)
}

func AddXMonths(month int) time.Time {
	return time.Now().AddDate(0, month, 0)
}

func FormatIndonesianDate(date time.Time) string {
	layoutISO := "2006-01-02T15:04:05Z"
	layoutOutput := "02-01-2006"
	t, err := time.Parse(layoutISO, (date).Format(time.RFC3339))
	if err != nil {
		fmt.Println("Error parsing time:", err)
		return ""
	}
	return t.Format(layoutOutput)
}

func FormatIndonesianDate2(date time.Time) string {
	layoutISO := "2006-01-02T15:04:05Z"
	layoutOutput := "02 Jan 2006"
	t, err := time.Parse(layoutISO, (date).Format(time.RFC3339))
	if err != nil {
		fmt.Println("Error parsing time:", err)
		return ""
	}
	return t.Format(layoutOutput)
}

func FormatIndonesianDateTime(date time.Time) string {
	layoutISO := "2006-01-02T15:04:05Z"
	layoutOutput := "02 Jan 2006 15:04:05"
	t, err := time.Parse(layoutISO, (date).Format(layoutISO))
	if err != nil {
		fmt.Println("Error parsing time:", err)
		return ""
	}
	return t.Format(layoutOutput)
}

func FormatStandardDateTime(date time.Time) string {
	layoutISO := "2006-01-02T15:04:05Z"
	layoutOutput := "2006-01-02 15:04:05"
	t, err := time.Parse(layoutISO, (date).Format(layoutISO))
	if err != nil {
		fmt.Println("Error parsing time:", err)
		return ""
	}
	return t.Format(layoutOutput)
}

func FormatStandardDate(date time.Time) string {
	layoutISO := "2006-01-02"
	layoutOutput := "2006-01-02"
	t, err := time.Parse(layoutISO, (date).Format(layoutISO))
	if err != nil {
		fmt.Println("Error parsing date:", err)
		return ""
	}
	return t.Format(layoutOutput)
}

func FormatCurrency(n int) string {
	str := strconv.Itoa(n)
	if len(str) < 4 {
		return str
	}
	var result string
	for i, v := range str {
		if (len(str)-i)%3 == 0 && i != 0 {
			result += "."
		}
		result += string(v)
	}
	return "Rp" + result
}

func StrToFloat64(str string) float64 {
	value, _ := strconv.ParseFloat(str, 64)
	return value
}

func DegToRad(deg float64) float64 {
	return deg * (math.Pi / 180.0)
}

func CreateQueryString(params interface{}) (string, error) {
	values := make(url.Values)

	// Menggunakan reflect untuk mendapatkan nilai dari struktur parameter atau map
	v := reflect.ValueOf(params)
	switch v.Kind() {
	case reflect.Struct:
		// Handle struct
		for i := 0; i < v.NumField(); i++ {
			fieldName := v.Type().Field(i).Tag.Get("json") // Menggunakan tag json untuk mendapatkan nama field
			fieldValue := fmt.Sprintf("%v", v.Field(i).Interface())
			values.Add(fieldName, fieldValue)
		}
	case reflect.Map:
		// Handle map
		for _, key := range v.MapKeys() {
			fieldName := key.String()
			fieldValue := fmt.Sprintf("%v", v.MapIndex(key).Interface())
			values.Add(fieldName, fieldValue)
		}
	default:
		return "", fmt.Errorf("unsupported type: %v", v.Kind())
	}

	return values.Encode(), nil
}

func StringToUint(str string) (uint, error) {
	value, err := strconv.ParseUint(str, 10, 0)
	if err != nil {
		return 0, err
	}
	return uint(value), nil
}

func Base64Decode(str string) ([]byte, error) {
	decodedKey, err := base64.StdEncoding.DecodeString(str)
	if err != nil {
		return nil, err
	}
	return decodedKey, nil
}

func PerformRequestThirdParty(url string, requestData map[string]interface{}, method string) (map[string]interface{}, error) {
	// Convert the request data to a JSON string
	jsonBody, err := json.Marshal(requestData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	req = req.WithContext(ctx)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var responseBody map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		return nil, err
	}

	return responseBody, nil
}

func TruncateString(str string, length int) string {
	if length <= 0 {
		return ""
	}

	truncated := ""
	count := 0
	for _, char := range str {
		truncated += string(char)
		count++
		if count >= length {
			break
		}
	}
	return truncated
}

func GetStringValue(m map[string]interface{}, key string) string {
	if value, ok := m[key].(string); ok {
		return value
	}
	return ""
}

func ChunkSplit(str string, length int, separator string) string {
	var result string
	for i := 0; i < len(str); i += length {
		end := i + length
		if end > len(str) {
			end = len(str)
		}
		result += str[i:end] + separator
	}
	return result[:len(result)-len(separator)] // Remove trailing separator
}

func Trim(s string) string {
	return strings.TrimSpace(s)
}

func GenerateRandomVA(length int) (string, error) {
	va := ""
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(10)) // angka 0-9
		if err != nil {
			return "", err
		}
		va += fmt.Sprintf("%d", num.Int64())
	}
	return va, nil
}
