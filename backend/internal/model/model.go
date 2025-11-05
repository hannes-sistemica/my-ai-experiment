package model

type Model struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

type ModelsResponse struct {
	Models []Model `json:"models"`
}
