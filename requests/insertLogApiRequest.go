package requests

type InsertLogApiRequest struct {
	Name         string `json:"name"`
	Url          string `json:"url"`
	Method       string `json:"method"`
	Header       string `json:"header"`
	RequestParam string `json:"request_param"`
	RequestBody  string `json:"request_body"`
	CreatedBy    string `json:"created_by"`
}
