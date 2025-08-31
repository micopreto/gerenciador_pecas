package handlers

import (
	"encoding/json"
	"gerenciador_pecas/database"
	"log"
	"net/http"
)

// Estrutura para receber os dados da requisição PUT.
type DesativarServicoPayload struct {
	Placa     string `json:"placa"`
	ServicoID int    `json:"servico_id"`
}

// DesativarServicoHandler desativa um serviço de veículo,
// revertendo todos os seus campos de monitoramento para o estado inicial.
func DesativarServicoHandler(w http.ResponseWriter, r *http.Request) {
	var payload DesativarServicoPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		log.Printf("Erro ao decodificar JSON: %v", err)
		http.Error(w, "Dados inválidos", http.StatusBadRequest)
		return
	}

	// Consulta SQL para desativar o serviço e reverter todos os campos para os valores iniciais.
	// Nota: a sua tabela não tem status_servico_monitorado, e sim apenas 'status'.
	// O valor booleano '0' ou 'false' será entendido como '0' ou 'false' no SQL, o que é um comportamento esperado.
	// Vamos usar 'inativo' na coluna status para ser mais claro.
	query := `
        UPDATE servico_veiculos 
        SET 
            km_ultimo_servico = 0,
            km_servico_atual = 0,
            data_ultimo_servico = '0001-01-01',
            data_servico_atual = '0001-01-01',
            km_servico_ativo = 0, 
            data_servico_ativo = '0001-01-01', 
            status = 'desativo' 
        WHERE placa = ? AND servico_id = ?
    `

	result, err := database.DB.Exec(query, payload.Placa, payload.ServicoID)
	if err != nil {
		log.Printf("Erro ao desativar serviço no DB: %v", err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Nenhum serviço foi encontrado ou desativado. Verifique os dados.", http.StatusNotFound)
		return
	}

	// Retorna uma resposta JSON de sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço desativado com sucesso!"})
}
