package models

import "time"

// ServicoVeiculo representa a tabela de associação entre serviços e veículos.
type ServicoVeiculo struct {
	// Campos necessários para o servicos_ativos_handler.go
	ID               int       `json:"id"`
	VeiculoID        int       `json:"veiculo_id"`
	DataServicoAtivo time.Time `json:"data_servico_ativo"`

	// Campos necessários para o servico_veiculo_handler.go
	Placa             string    `json:"placa"`
	ServicoID         int       `json:"servico_id"`
	KMUltimoServico   int       `json:"km_ultimo_servico"`
	DataUltimoServico time.Time `json:"data_ultimo_servico"`
	DescricaoServico  string    `json:"descricao_servico"`
	KMServicoAtual    int       `json:"km_servico_atual"`
	DataServicoAtual  time.Time `json:"data_servico_atual"`
	Status            string    `json:"status"`
}
