package models

// Veiculo representa a tabela de veículos.
type Veiculo struct {
	Placa             string `json:"placa"`
	KmAtual           int    `json:"km_atual"`
	UnidadeFederativa string `json:"unidade_federativa"`
}
