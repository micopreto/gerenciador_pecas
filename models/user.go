package models

// User representa a estrutura de um usuário na aplicação
type User struct {
	ID                int    `json:"id"`
	Nome              string `json:"nome"`
	TipoDeAcesso      string `json:"tipo_de_acesso"`
	Email             string `json:"email"`
	WhatsUp           string `json:"whats_up"`
	Senha             string `json:"senha"`
	UnidadeFederativa string `json:"unidade_federativa"`
}
