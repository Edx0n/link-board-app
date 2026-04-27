package models

type Status string

const (
	ToRead  Status = "to-read"
	Reading Status = "reading"
	Done    Status = "done"
)

type Link struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Status Status `json:"status"`
	Tags   []string `json:"tags"`
}

type CreateLinkRequest struct {
	URL  string   `json:"url"`
	Tags []string `json:"tags"`
}

type StatsResponse struct {
	TotalCount int `json:"total_count"`
	ByStatus   map[string]int `json:"by_status"`
}