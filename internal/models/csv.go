package models

type CSVData struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Content []map[string]interface{} `json:"content"`
}

type CreateRequest struct {
	Name    string                   `json:"name"`
	Content []map[string]interface{} `json:"content"`
}