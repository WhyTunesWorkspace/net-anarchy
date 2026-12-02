package strategy

type Strategy struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Args        []string `json:"args"`
	Tags        []string `json:"tags,omitempty"`
}

type Catalog struct {
	Strategies []Strategy `json:"strategies"`
}
