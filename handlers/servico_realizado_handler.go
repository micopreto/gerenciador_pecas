package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"gerenciador_pecas/database"
)

type RealizarServicoPayload struct {
	Placa       string `json:"placa"`
	ServicoID   int    `json:"servico_id"`
	KMAtual     int    `json:"km_atual"`
	DataServico string `json:"data_servico"`
}

// RealizarServicoHandler processa a conclusão de um serviço
func RealizarServicoHandler(w http.ResponseWriter, r *http.Request) {
	var payload RealizarServicoPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Dados inválidos", http.StatusBadRequest)
		return
	}

	// Converta a data do formato brasileiro (dd/MM/yyyy) para o formato do banco de dados (YYYY-MM-DD)
	parsedDate, err := time.Parse("02/01/2006", payload.DataServico)
	if err != nil {
		log.Printf("Erro ao converter data: %v", err)
		http.Error(w, "Formato de data inválido. Use dd/MM/yyyy.", http.StatusBadRequest)
		return
	}
	dataServicoDB := parsedDate.Format("2006-01-02")

	// 1. Obter os dados atuais do banco de dados
	var kmServicoAtual, kmServicoAtivo sql.NullInt64
	var dataServicoAtual, dataServicoAtivo sql.NullString
	query := `SELECT km_servico_atual, data_servico_atual, km_servico_ativo, data_servico_ativo FROM servico_veiculos WHERE placa = ? AND servico_id = ?`

	err = database.DB.QueryRow(query, payload.Placa, payload.ServicoID).Scan(&kmServicoAtual, &dataServicoAtual, &kmServicoAtivo, &dataServicoAtivo)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Serviço não encontrado", http.StatusNotFound)
			return
		}
		log.Printf("Erro ao buscar serviço no DB: %v", err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback() // Rollback em caso de erro

	// 2. Aplicar a lógica com base nas suas regras

	// Verifica se é o primeiro serviço (km_servico_atual == 0 ou data_servico_atual == '0001-01-01')
	if !kmServicoAtual.Valid || kmServicoAtual.Int64 == 0 || !dataServicoAtual.Valid || dataServicoAtual.String == "0001-01-01" {
		// Regra 1: Primeiro serviço sendo realizado
		log.Printf("Aplicando regra para o primeiro serviço: Placa %s, Serviço %d", payload.Placa, payload.ServicoID)

		updateQuery := `UPDATE servico_veiculos SET 
			km_servico_atual = ?, 
			data_servico_atual = ?, 
			km_servico_ativo = ?, 
			data_servico_ativo = ? 
			WHERE placa = ? AND servico_id = ?`

		_, err := tx.Exec(updateQuery, payload.KMAtual, dataServicoDB, payload.KMAtual, dataServicoDB, payload.Placa, payload.ServicoID)
		if err != nil {
			log.Printf("Erro ao atualizar DB (primeiro serviço): %v", err)
			http.Error(w, "Erro ao atualizar o serviço", http.StatusInternalServerError)
			return
		}
	} else {
		// Regra 2: Serviço subsequente em alerta
		log.Printf("Aplicando regra para serviço subsequente: Placa %s, Serviço %d", payload.Placa, payload.ServicoID)

		updateQuery := `UPDATE servico_veiculos SET 
			km_ultimo_servico = km_servico_ativo, 
			data_ultimo_servico = data_servico_ativo, 
			km_servico_atual = ?, 
			data_servico_atual = ?, 
			km_servico_ativo = ?, 
			data_servico_ativo = ? 
			WHERE placa = ? AND servico_id = ?`

		_, err := tx.Exec(updateQuery, payload.KMAtual, dataServicoDB, payload.KMAtual, dataServicoDB, payload.Placa, payload.ServicoID)
		if err != nil {
			log.Printf("Erro ao atualizar DB (serviço subsequente): %v", err)
			http.Error(w, "Erro ao atualizar o serviço", http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao commitar transação: %v", err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço realizado com sucesso!"})
}
