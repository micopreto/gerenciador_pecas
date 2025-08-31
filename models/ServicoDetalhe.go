package models

// ServicoDetalhe reflete a tabela 'servicos'.
type ServicoDetalhe struct {
	ID                int    `json:"id"`
	Descricao         string `json:"descricao"`
	Placa             string `json:"placa"`
	ServicoID         int    `json:"servico_id"`
	DescricaoServico  string `json:"descricao_servico"`
	KMUltimoServico   int    `json:"km_ultimo_servico"`
	DataUltimoServico string `json:"data_ultimo_servico"`
	Status            string `json:"status"`
}
