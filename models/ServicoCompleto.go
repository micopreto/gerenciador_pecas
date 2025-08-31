package models

import "time"

// ServicoCompleto é uma struct que agrupa dados de múltiplas tabelas para
// serem enviados ao frontend.
type ServicoCompleto struct {
	ID                int       `json:"id"`
	Placa             string    `json:"placa"`
	ServicoID         int       `json:"servico_id"`
	DescricaoServico  string    `json:"descricao_servico"` // Campo da tabela 'servicos'
	KmUltimoServico   int       `json:"km_ultimo_servico"`
	DataUltimoServico time.Time `json:"data_ultimo_servico"`
	KmServicoAtual    int       `json:"km_servico_atual"`
	DataServicoAtual  time.Time `json:"data_servico_atual"`
	Status            string    `json:"status"`
	VeiculoID         int       `json:"veiculo_id"`
	DataServicoAtivo  time.Time `json:"data_servico_ativo"`

	// Você pode adicionar campos de outras tabelas aqui, como do veículo
	// KmVeiculo int `json:"km_veiculo"`
}
