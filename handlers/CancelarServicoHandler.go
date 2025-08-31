package handlers

import (
	"encoding/json"
	"gerenciador_pecas/database"
	"log"
	"net/http"
)

// Estrutura para receber os dados da requisição PUT.
type CancelarServicoPayload struct {
	Placa     string `json:"placa"`
	ServicoID int    `json:"servico_id"`
}

// CancelarServicoHandler reseta os campos de um serviço para seus valores padrão,
// mas só se ainda não estiver cancelado.
func CancelarServicoHandler(w http.ResponseWriter, r *http.Request) {
	var payload CancelarServicoPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		log.Printf("Erro ao decodificar JSON: %v", err)
		http.Error(w, "Dados inválidos", http.StatusBadRequest)
		return
	}

	// Verifica se o serviço já está cancelado
	var kmAtual int
	var dataAtual string

	err := database.DB.QueryRow(`
        SELECT km_servico_atual, data_servico_atual 
        FROM servico_veiculos 
        WHERE placa = ? AND servico_id = ?`,
		payload.Placa, payload.ServicoID).Scan(&kmAtual, &dataAtual)

	if err != nil {
		log.Printf("Erro ao verificar estado atual do serviço: %v", err)
		http.Error(w, "Erro ao verificar serviço", http.StatusInternalServerError)
		return
	}

	if kmAtual == 0 || dataAtual == "0001-01-01" {
		// Já está cancelado, não faz nada
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Serviço já está cancelado. Nenhuma ação necessária."})
		return
	}

	// Executa o cancelamento
	query := `
        UPDATE servico_veiculos 
        SET 
            km_servico_atual = 0,
            data_servico_atual = '0001-01-01',
            km_servico_ativo = km_ultimo_servico,
            data_servico_ativo = data_ultimo_servico
        WHERE placa = ? AND servico_id = ?`

	result, err := database.DB.Exec(query, payload.Placa, payload.ServicoID)
	if err != nil {
		log.Printf("Erro ao executar a atualização no DB: %v", err)
		http.Error(w, "Erro interno ao atualizar o serviço", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Nenhum serviço foi encontrado ou atualizado.", http.StatusNotFound)
		return
	}

	// Retorna uma resposta JSON de sucesso.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço cancelado com sucesso!"})
}
