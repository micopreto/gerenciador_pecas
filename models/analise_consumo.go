package models

import "time"

// ConsumoVeiculo representa os dados de consumo processados para um veículo.
type ConsumoVeiculo struct {
	Placa       string    `json:"placa"`
	Combustivel string    `json:"combustivel"`
	Media       float64   `json:"media"`
	Litros      float64   `json:"litros"`
	DataHora    time.Time `json:"data_hora"`
}
