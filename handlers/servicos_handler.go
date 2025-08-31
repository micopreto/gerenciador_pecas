package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"gerenciador_pecas/database"
	"gerenciador_pecas/models"
	"gerenciador_pecas/utils"
)

// AddServicoHandler adiciona um novo serviço e o associa a todas as placas de veículos existentes.
func AddServicoHandler(w http.ResponseWriter, r *http.Request) {
	var servico models.Servico
	if err := json.NewDecoder(r.Body).Decode(&servico); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	if servico.DescricaoDoServico == "" {
		utils.SendJSONError(w, "Descrição do serviço é um campo obrigatório.", http.StatusBadRequest)
		return
	}

	// Inicia uma transação para garantir que ambas as operações sejam atômicas
	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// 1. Adiciona o novo serviço à tabela 'servicos' e obtém o ID gerado
	result, err := tx.Exec(`
		INSERT INTO servicos (descricao_do_servico, prazo_em_km, prazo_em_meses)
		VALUES (?, ?, ?)`,
		servico.DescricaoDoServico, servico.PrazoEmKM, servico.PrazoEmMeses)
	if err != nil {
		log.Printf("Erro ao adicionar serviço: %v", err)
		utils.SendJSONError(w, "Erro ao adicionar serviço: "+err.Error(), http.StatusInternalServerError)
		return
	}

	servicoID, err := result.LastInsertId()
	if err != nil {
		log.Printf("Erro ao obter o ID do novo serviço: %v", err)
		utils.SendJSONError(w, "Erro ao obter ID do serviço.", http.StatusInternalServerError)
		return
	}

	// 2. Busca todas as placas existentes na tabela 'veiculos'
	rows, err := tx.Query("SELECT placa FROM veiculos")
	if err != nil {
		log.Printf("Erro ao buscar veículos: %v", err)
		utils.SendJSONError(w, "Erro ao buscar veículos para associação.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var placas []string
	for rows.Next() {
		var placa string
		if err := rows.Scan(&placa); err != nil {
			log.Printf("Erro ao escanear placa do veículo: %v", err)
			continue
		}
		placas = append(placas, placa)
	}

	// 3. Adiciona um registro para o novo serviço em cada placa na tabela 'servico_veiculos'
	stmt, err := tx.Prepare(`
		INSERT INTO servico_veiculos (placa, servico_id, status)
		VALUES (?, ?, ?)`)
	if err != nil {
		log.Printf("Erro ao preparar statement: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	for _, placa := range placas {
		_, err := stmt.Exec(placa, servicoID, "desativo")
		if err != nil {
			log.Printf("Erro ao adicionar registro de serviço para o veículo %s: %v", placa, err)
			utils.SendJSONError(w, "Erro ao associar serviço aos veículos.", http.StatusInternalServerError)
			return
		}
	}

	// 4. Se tudo deu certo, 'commita' a transação
	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao commitar transação: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço adicionado e associado a todos os veículos com sucesso."})
}

// GetServicosHandler retorna a lista de todos os serviços.
func GetServicosHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT id, descricao_do_servico, prazo_em_km, prazo_em_meses FROM servicos")
	if err != nil {
		utils.SendJSONError(w, "Erro ao buscar serviços: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var servicos []models.Servico
	for rows.Next() {
		var servico models.Servico
		if err := rows.Scan(&servico.ID, &servico.DescricaoDoServico, &servico.PrazoEmKM, &servico.PrazoEmMeses); err != nil {
			utils.SendJSONError(w, "Erro ao ler dados do serviço: "+err.Error(), http.StatusInternalServerError)
			return
		}
		servicos = append(servicos, servico)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servicos)
}

// EditServicoHandler edita um serviço existente.
func EditServicoHandler(w http.ResponseWriter, r *http.Request) {
	var servico models.Servico
	if err := json.NewDecoder(r.Body).Decode(&servico); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	if servico.DescricaoDoServico == "" {
		utils.SendJSONError(w, "Descrição do serviço é um campo obrigatório.", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE servicos SET descricao_do_servico=?, prazo_em_km=?, prazo_em_meses=? WHERE id=?`,
		servico.DescricaoDoServico, servico.PrazoEmKM, servico.PrazoEmMeses, servico.ID)

	if err != nil {
		utils.SendJSONError(w, "Erro ao editar serviço: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço editado com sucesso."})
}

// DeleteServicoHandler exclui um serviço e todos os seus registros associados na tabela 'servico_veiculos'.
func DeleteServicoHandler(w http.ResponseWriter, r *http.Request) {
	var servico models.Servico
	if err := json.NewDecoder(r.Body).Decode(&servico); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Inicia uma transação para garantir que ambas as operações sejam atômicas
	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// 1. Exclui os registros associados na tabela 'servico_veiculos'
	_, err = tx.Exec(`DELETE FROM servico_veiculos WHERE servico_id=?`, servico.ID)
	if err != nil {
		log.Printf("Erro ao excluir registros de serviço para o ID %d: %v", servico.ID, err)
		utils.SendJSONError(w, "Erro ao excluir registros associados.", http.StatusInternalServerError)
		return
	}

	// 2. Exclui o próprio serviço da tabela 'servicos'
	_, err = tx.Exec(`DELETE FROM servicos WHERE id=?`, servico.ID)
	if err != nil {
		log.Printf("Erro ao excluir serviço: %v", err)
		utils.SendJSONError(w, "Erro ao excluir serviço: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Se tudo deu certo, 'commita' a transação
	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao commitar transação: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Serviço e seus registros associados excluídos com sucesso."})
}
