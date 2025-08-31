package handlers

import (
	"encoding/json"
	"gerenciador_pecas/database"
	"gerenciador_pecas/models"
	"gerenciador_pecas/utils"
	"net/http"
)

// AddServicoVeiculoHandler adiciona um novo registro de serviço-veículo.
func AddServicoVeiculoHandler(w http.ResponseWriter, r *http.Request) {
	var sv models.ServicoVeiculo
	if err := json.NewDecoder(r.Body).Decode(&sv); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	if sv.Placa == "" || sv.ServicoID == 0 {
		utils.SendJSONError(w, "Placa e ServicoID são campos obrigatórios.", http.StatusBadRequest)
		return
	}

	// A coluna status já tem um valor padrão 'desativo' no banco de dados,
	// então não precisamos definir aqui, a menos que o usuário queira um valor específico.
	// Vamos permitir que o usuário defina o status na requisição.

	_, err := database.DB.Exec(`
		INSERT INTO servico_veiculos (placa, servico_id, km_ultimo_servico, data_ultimo_servico, km_servico_atual, data_servico_atual, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sv.Placa, sv.ServicoID, sv.KMUltimoServico, sv.DataUltimoServico, sv.KMServicoAtual, sv.DataServicoAtual, sv.Status)

	if err != nil {
		utils.SendJSONError(w, "Erro ao adicionar o registro: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Registro de serviço-veículo adicionado com sucesso."})
}

// GetServicoVeiculosHandler retorna a lista de todos os registros de serviço-veículo.
func GetServicoVeiculosHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT placa, servico_id, km_ultimo_servico, data_ultimo_servico, km_servico_atual, data_servico_atual, status
		FROM servico_veiculos`)
	if err != nil {
		utils.SendJSONError(w, "Erro ao buscar registros: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var servicosVeiculos []models.ServicoVeiculo
	for rows.Next() {
		var sv models.ServicoVeiculo
		if err := rows.Scan(&sv.Placa, &sv.ServicoID, &sv.KMUltimoServico, &sv.DataUltimoServico, &sv.KMServicoAtual, &sv.DataServicoAtual, &sv.Status); err != nil {
			utils.SendJSONError(w, "Erro ao ler dados do registro: "+err.Error(), http.StatusInternalServerError)
			return
		}
		servicosVeiculos = append(servicosVeiculos, sv)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servicosVeiculos)
}

// EditServicoVeiculoHandler edita um registro de serviço-veículo existente.
func EditServicoVeiculoHandler(w http.ResponseWriter, r *http.Request) {
	var sv models.ServicoVeiculo
	if err := json.NewDecoder(r.Body).Decode(&sv); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	if sv.Placa == "" || sv.ServicoID == 0 {
		utils.SendJSONError(w, "Placa e ServicoID são campos obrigatórios.", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE servico_veiculos SET km_ultimo_servico=?, data_ultimo_servico=?, km_servico_atual=?, data_servico_atual=?, status=?
		WHERE placa=? AND servico_id=?`,
		sv.KMUltimoServico, sv.DataUltimoServico, sv.KMServicoAtual, sv.DataServicoAtual, sv.Status, sv.Placa, sv.ServicoID)

	if err != nil {
		utils.SendJSONError(w, "Erro ao editar o registro: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Registro de serviço-veículo editado com sucesso."})
}

// DeleteServicoVeiculoHandler muda o status de um registro para 'desativo'.
func DeleteServicoVeiculoHandler(w http.ResponseWriter, r *http.Request) {
	var sv models.ServicoVeiculo
	if err := json.NewDecoder(r.Body).Decode(&sv); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE servico_veiculos SET status = 'desativo' WHERE placa=? AND servico_id=?`,
		sv.Placa, sv.ServicoID)

	if err != nil {
		utils.SendJSONError(w, "Erro ao desativar o serviço: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço desativado com sucesso."})
}
