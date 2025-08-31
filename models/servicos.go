package models

// Service representa a tabela de serviços.
type Servico struct {
	ID                 int    `json:"id"`
	DescricaoDoServico string `json:"descricao_do_servico"`
	PrazoEmKM          int    `json:"prazo_em_km"`
	PrazoEmMeses       int    `json:"prazo_em_meses"`
}
