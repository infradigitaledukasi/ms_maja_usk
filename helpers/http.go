package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

func SendJsonRequest(method string, url, token string, data map[string]interface{}, deviceCode string) (map[string]interface{}, int, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequest(method, url, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Device-Code", deviceCode)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	responseBody := make(map[string]interface{})
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseBody, resp.StatusCode, fmt.Errorf("Response error for url %v: %v", url, responseBody)
	}

	return responseBody, resp.StatusCode, nil
}

// Helper function to send FormData requests
func SendFormDataRequest(method, url, token string, data map[string]interface{}, fileHeader *multipart.FileHeader, deviceCode string) (map[string]interface{}, int, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	responseBody := make(map[string]interface{})

	// Add form fields
	for key, val := range data {
		if err := writer.WriteField(key, fmt.Sprint(val)); err != nil {
			return responseBody, 500, fmt.Errorf("error writing field %s: %v", key, err)
		}
	}

	// Add file part if file is not nil
	if fileHeader != nil {
		part, err := writer.CreateFormFile("file", fileHeader.Filename)
		if err != nil {
			return responseBody, 500, fmt.Errorf("error creating form file: %v", err)
		}

		fmt.Println(fileHeader.Filename)

		file, err := fileHeader.Open()
		if err != nil {
			return responseBody, 500, fmt.Errorf("error opening file: %v", err)
		}
		defer file.Close()

		if _, err = io.Copy(part, file); err != nil {
			return responseBody, 500, fmt.Errorf("error copying file: %v", err)
		}
	}

	// Close the writer to terminate the multipart message
	if err := writer.Close(); err != nil {
		return responseBody, 500, fmt.Errorf("error closing writer: %v", err)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return responseBody, 500, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-token", token)
	req.Header.Set("Device-Code", deviceCode)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return responseBody, 500, fmt.Errorf("error performing request: %v", err)
	}
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	// Check the response status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseBody, resp.StatusCode, fmt.Errorf("Response error for url %v: %v", url, responseBody)
		// bodyBytes, _ := io.ReadAll(resp.Body)
		// var apiError struct {
		// 	ResponseCode          bool        `json:"responseCode"`
		// 	ResponseMessage       string      `json:"responseMessage"`
		// 	ResponseSystemMessage string      `json:"responseSystemMessage"`
		// 	ResponseData          interface{} `json:"responseData"`
		// }
		// if err := json.Unmarshal(bodyBytes, &apiError); err != nil {
		// 	return fmt.Errorf("error unmarshaling error response: %v", err)
		// }
		// return fmt.Errorf("error: %s, system message: %s", apiError.ResponseMessage, apiError.ResponseSystemMessage)
	}

	return responseBody, resp.StatusCode, nil
}

func SendJsonRequestArray(method string, url, token string, data map[string]interface{}, deviceCode string) ([]interface{}, int, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequest(method, url, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Device-Code", deviceCode)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	var responseBody []interface{}
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseBody, resp.StatusCode, fmt.Errorf("Response error for url %v: %v", url, responseBody)
	}

	return responseBody, resp.StatusCode, nil
}
