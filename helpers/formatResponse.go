package helpers

type Response struct {
	Code          bool        `json:"responseCode"`
	Message       string      `json:"responseMessage"`
	SystemMessage string      `json:"responseSystemMessage"`
	Data          interface{} `json:"responseData"`
}

func FormatResponse(code bool, message string, systemMessage string, data interface{}) Response {
	response := Response{
		Code:          code,
		Message:       message,
		SystemMessage: systemMessage,
		Data:          data,
	}
	return response
}
