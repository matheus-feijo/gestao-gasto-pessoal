package gasto

type GastoRequest struct {
	Name        string  `json:"name"`
	Value       float64 `json:"value"`
	Observation *string `json:"observation"`
}