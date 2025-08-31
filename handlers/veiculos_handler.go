package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"gerenciador_pecas/database"
	"gerenciador_pecas/models"
	"gerenciador_pecas/utils"
)

// AddVeiculoHandler adiciona um novo veículo e associa todos os serviços existentes a ele.
func AddVeiculoHandler(w http.ResponseWriter, r *http.Request) {
	var veiculo models.Veiculo
	if err := json.NewDecoder(r.Body).Decode(&veiculo); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	if veiculo.Placa == "" {
		utils.SendJSONError(w, "Placa é um campo obrigatório.", http.StatusBadRequest)
		return
	}

	// Inicia uma transação para garantir que ambas as operações sejam atômicas
	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback() // Se algo der errado, a transação será desfeita

	// 1. Adiciona o novo veículo à tabela 'veiculos'
	_, err = tx.Exec(`
		INSERT INTO veiculos (placa, km_atual, unidade_federativa)
		VALUES (?, ?, ?)`,
		veiculo.Placa, veiculo.KmAtual, veiculo.UnidadeFederativa)
	if err != nil {
		log.Printf("Erro ao adicionar veículo: %v", err)
		utils.SendJSONError(w, "Erro ao adicionar veículo: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Busca todos os IDs da tabela 'servicos'
	rows, err := tx.Query("SELECT id FROM servicos")
	if err != nil {
		log.Printf("Erro ao buscar serviços: %v", err)
		utils.SendJSONError(w, "Erro ao buscar serviços para associação.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var servicoIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			log.Printf("Erro ao escanear ID do serviço: %v", err)
			continue
		}
		servicoIDs = append(servicoIDs, id)
	}

	// 3. Adiciona um registro para cada serviço na tabela 'servico_veiculos'
	stmt, err := tx.Prepare(`
		INSERT INTO servico_veiculos (placa, servico_id, status)
		VALUES (?, ?, ?)`)
	if err != nil {
		log.Printf("Erro ao preparar statement: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	for _, id := range servicoIDs {
		_, err := stmt.Exec(veiculo.Placa, id, "desativo")
		if err != nil {
			log.Printf("Erro ao adicionar registro de serviço para o veículo: %v", err)
			utils.SendJSONError(w, "Erro ao associar serviços ao veículo.", http.StatusInternalServerError)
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
	json.NewEncoder(w).Encode(map[string]string{"message": "Veículo e seus serviços associados adicionados com sucesso."})
}

// GetVeiculosHandler retorna a lista de todos os veículos.
func GetVeiculosHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT placa, km_atual, unidade_federativa FROM veiculos")
	if err != nil {
		log.Printf("Erro ao buscar veículos: %v", err)
		utils.SendJSONError(w, "Erro ao buscar veículos: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var veiculos []models.Veiculo
	for rows.Next() {
		var veiculo models.Veiculo
		if err := rows.Scan(&veiculo.Placa, &veiculo.KmAtual, &veiculo.UnidadeFederativa); err != nil {
			log.Printf("Erro ao ler dados do veículo: %v", err)
			utils.SendJSONError(w, "Erro ao ler dados do veículo: "+err.Error(), http.StatusInternalServerError)
			return
		}
		veiculos = append(veiculos, veiculo)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(veiculos)
}

// EditVeiculoHandler edita um veículo existente.
func EditVeiculoHandler(w http.ResponseWriter, r *http.Request) {
	var veiculo models.Veiculo
	if err := json.NewDecoder(r.Body).Decode(&veiculo); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	if veiculo.Placa == "" {
		utils.SendJSONError(w, "Placa é um campo obrigatório.", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE veiculos SET km_atual=?, unidade_federativa=? WHERE placa=?`,
		veiculo.KmAtual, veiculo.UnidadeFederativa, veiculo.Placa)

	if err != nil {
		log.Printf("Erro ao editar veículo: %v", err)
		utils.SendJSONError(w, "Erro ao editar veículo: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Veículo editado com sucesso."})
}

// DeleteVeiculoHandler exclui um veículo e todos os seus serviços associados.
func DeleteVeiculoHandler(w http.ResponseWriter, r *http.Request) {
	var veiculo models.Veiculo
	if err := json.NewDecoder(r.Body).Decode(&veiculo); err != nil {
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
	defer tx.Rollback() // Se algo der errado, a transação será desfeita

	// 1. Exclui os registros associados na tabela 'servico_veiculos'
	_, err = tx.Exec(`DELETE FROM servico_veiculos WHERE placa=?`, veiculo.Placa)
	if err != nil {
		log.Printf("Erro ao excluir serviços do veículo: %v", err)
		utils.SendJSONError(w, "Erro ao excluir serviços associados.", http.StatusInternalServerError)
		return
	}

	// 2. Exclui o veículo da tabela 'veiculos'
	_, err = tx.Exec(`DELETE FROM veiculos WHERE placa=?`, veiculo.Placa)
	if err != nil {
		log.Printf("Erro ao excluir veículo: %v", err)
		utils.SendJSONError(w, "Erro ao excluir veículo: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Se tudo deu certo, 'commita' a transação
	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao commitar transação: %v", err)
		utils.SendJSONError(w, "Erro interno.", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Veículo e seus serviços associados excluídos com sucesso."})
}

// As funções Get, Edit, Delete e Add de ServicoVeiculoHandler não precisam ser alteradas.
// Elas funcionam independentemente da lógica de exclusão/adição de veículos.
