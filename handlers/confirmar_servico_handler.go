package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"gerenciador_pecas/database"
	"gerenciador_pecas/utils"
	"log"
	"net/http"
	"time"
)

func HandlePostConfirmarServico(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Placa     string `json:"placa"`
		ServicoID int    `json:"servico_id"`
		KmAtual   int    `json:"km_atual"`
		Data      string `json:"data_servico"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		log.Printf("Erro ao decodificar JSON: %v", err)
		utils.SendJSONError(w, "Dados de entrada inválidos.", http.StatusBadRequest)
		return
	}

	dataRealizacao, err := time.Parse("2006-01-02", data.Data)
	if err != nil {
		utils.SendJSONError(w, "Formato de data inválido. Use AAAA-MM-DD.", http.StatusBadRequest)
		return
	}
	dataRealizacaoStr := dataRealizacao.Format("2006-01-02")

	var kmAtualBanco int
	var dataAtualBanco string
	var statusAlerta string

	err = database.DB.QueryRow(`
        SELECT km_servico_atual, data_servico_atual, status
        FROM servico_veiculos
        WHERE placa = ? AND servico_id = ?`,
		data.Placa, data.ServicoID).Scan(&kmAtualBanco, &dataAtualBanco, &statusAlerta)

	if err == sql.ErrNoRows {
		utils.SendJSONError(w, "Serviço não encontrado.", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Erro ao buscar serviço: %v", err)
		utils.SendJSONError(w, "Erro interno ao buscar serviço.", http.StatusInternalServerError)
		return
	}

	isDefault := kmAtualBanco == 0 || dataAtualBanco == "0001-01-01"
	if statusAlerta == "verde" && !isDefault {
		utils.SendJSONError(w, "Serviço já confirmado. Aguarde o momento certo para nova atualização.", http.StatusForbidden)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		utils.SendJSONError(w, "Erro interno do servidor.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
        UPDATE servico_veiculos
        SET 
            km_servico_atual = ?, 
            data_servico_atual = ?, 
            km_servico_ativo = ?, 
            data_servico_ativo = ?, 
            status = 'ativo'
        WHERE placa = ? AND servico_id = ?`,
		data.KmAtual, dataRealizacaoStr, data.KmAtual, dataRealizacaoStr, data.Placa, data.ServicoID)

	if err != nil {
		log.Printf("Erro ao atualizar serviço: %v", err)
		utils.SendJSONError(w, "Erro ao confirmar serviço.", http.StatusInternalServerError)
		return
	}

	// Verifica o KM atual do veículo
	var kmVeiculoAtual int
	err = tx.QueryRow(`SELECT km_atual FROM veiculos WHERE placa = ?`, data.Placa).Scan(&kmVeiculoAtual)
	if err != nil {
		log.Printf("Erro ao buscar KM do veículo: %v", err)
		utils.SendJSONError(w, "Erro ao verificar KM do veículo.", http.StatusInternalServerError)
		return
	}

	// Atualiza o KM do veículo se o novo KM for maior
	if data.KmAtual > kmVeiculoAtual {
		_, err = tx.Exec(`UPDATE veiculos SET km_atual = ? WHERE placa = ?`, data.KmAtual, data.Placa)
		if err != nil {
			log.Printf("Erro ao atualizar KM do veículo: %v", err)
			utils.SendJSONError(w, "Erro ao atualizar KM do veículo.", http.StatusInternalServerError)
			return
		}
	}

	// Comita a transação após todas as operações
	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao comitar transação: %v", err)
		utils.SendJSONError(w, "Erro ao finalizar confirmação.", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"message": fmt.Sprintf("Serviço #%d confirmado com sucesso!", data.ServicoID),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
