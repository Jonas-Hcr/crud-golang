package models

type Vehicles struct {
	ID     int    `json:"id"`
	Marca  string `json:"marca"`
	Modelo string `json:"modelo"`
	Ano    string `json:"ano"`
}
