package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gerenciador_pecas/database"
	"gerenciador_pecas/utils"

	"github.com/xuri/excelize/v2"
)

// UploadKMHandler processa o arquivo de KM e sincroniza o banco de dados.
func UploadKMHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		utils.SendJSONError(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("kmFile")
	if err != nil {
		log.Printf("Erro ao receber arquivo: %v", err)
		utils.SendJSONError(w, "Erro ao receber arquivo: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	xlsx, err := excelize.OpenReader(file)
	if err != nil {
		log.Printf("Erro ao ler o arquivo XLSX: %v", err)
		utils.SendJSONError(w, "Erro ao ler o arquivo XLSX: "+err.Error(), http.StatusBadRequest)
		return
	}

	sheetName := xlsx.GetSheetName(0)
	if sheetName == "" {
		utils.SendJSONError(w, "O arquivo Excel não possui abas.", http.StatusBadRequest)
		return
	}

	rows, err := xlsx.GetRows(sheetName)
	if err != nil {
		log.Printf("Erro ao obter dados da planilha '%s': %v", sheetName, err)
		utils.SendJSONError(w, "Erro ao ler as linhas da planilha. Verifique a estrutura do arquivo.", http.StatusBadRequest)
		return
	}

	if len(rows) < 1 {
		utils.SendJSONError(w, "O arquivo está vazio.", http.StatusBadRequest)
		return
	}

	placaIndex := -1
	kmIndex := -1
	dataIndex := -1
	headerRowIndex := -1

	for i, row := range rows {
		if i >= 10 {
			break
		}
		for j, header := range row {
			normalizedHeader := strings.TrimSpace(strings.ToLower(header))
			if normalizedHeader == "frota/patrimônio" {
				placaIndex = j
			}
			if normalizedHeader == "marcador" {
				kmIndex = j
			}
			if normalizedHeader == "data e hora" {
				dataIndex = j
			}
		}
		if placaIndex != -1 && kmIndex != -1 && dataIndex != -1 {
			headerRowIndex = i
			break
		}
	}

	if headerRowIndex == -1 {
		utils.SendJSONError(w, "O arquivo deve conter as colunas 'Frota/Patrimônio', 'Marcador' e 'Data e hora'.", http.StatusBadRequest)
		return
	}

	// Passo 1: Processar a planilha para encontrar o KM mais alto para cada placa
	placaKMMap := make(map[string]struct {
		KM   int
		Data time.Time
	})

	dateLayouts := []string{
		"02/01/06 15:04",   // DD/MM/YY hh:mm
		"02/01/06",         // DD/MM/YY
		"02/01/2006 15:04", // DD/MM/YYYY hh:mm
		"02/01/2006",       // DD/MM/YYYY
	}

	for _, row := range rows[headerRowIndex+1:] {
		if len(row) > placaIndex && len(row) > kmIndex && len(row) > dataIndex {
			placa := strings.TrimSpace(row[placaIndex])
			kmStr := strings.TrimSpace(row[kmIndex])
			dataStr := strings.TrimSpace(row[dataIndex])

			if placa == "" || kmStr == "" || dataStr == "" {
				continue
			}

			km, err := strconv.Atoi(kmStr)
			if err != nil {
				log.Printf("Aviso: KM '%s' para a placa '%s' não é um número válido. Ignorando.\n", kmStr, placa)
				continue
			}

			var data time.Time
			var parseErr error
			for _, layout := range dateLayouts {
				data, parseErr = time.Parse(layout, dataStr)
				if parseErr == nil {
					break // Sucesso, pode sair do loop
				}
			}

			if parseErr != nil {
				log.Printf("Aviso: Data '%s' para a placa '%s' não é válida (erro: %v). Ignorando.\n", dataStr, placa, parseErr)
				continue
			}

			if existing, ok := placaKMMap[placa]; !ok || km > existing.KM {
				placaKMMap[placa] = struct {
					KM   int
					Data time.Time
				}{KM: km, Data: data}
			}
		}
	}

	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		utils.SendJSONError(w, "Erro interno do servidor.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Passo 2: Atualizar a tabela 'veiculos' APENAS com o KM mais alto.
	processedCount := 0
	for placa, data := range placaKMMap {
		// --- INÍCIO DA ALTERAÇÃO ---
		// A linha abaixo foi modificada para incluir a coluna `unidade_federativa`
		// com o valor padrão 'RS' apenas na inserção de novos veículos.
		_, err := tx.Exec(`
            INSERT INTO veiculos (placa, km_atual, unidade_federativa)
            VALUES (?, ?, 'RS')
            ON CONFLICT(placa) DO UPDATE SET
            km_atual = EXCLUDED.km_atual
            WHERE veiculos.km_atual < EXCLUDED.km_atual`, placa, data.KM)
		// --- FIM DA ALTERAÇÃO ---

		if err != nil {
			log.Printf("Erro ao atualizar KM na tabela veiculos para a placa %s: %v", placa, err)
			continue
		}

		// NOVO PASSO: Atualizar km_servico_ativo e data_servico_ativo na tabela servico_veiculos
		// para todos os serviços associados a esta placa.
		_, err = tx.Exec(`
            UPDATE servico_veiculos
            SET km_servico_ativo = ?, data_servico_ativo = ?
            WHERE placa = ?`, data.KM, data.Data.Format("2006-01-02"), placa)

		if err != nil {
			log.Printf("Aviso: Erro ao atualizar km e data ativos para a placa %s na tabela servico_veiculos: %v", placa, err)
		}

		processedCount++
	}

	// Passo 3: Sincronizar 'servico_veiculos' com base nas tabelas 'veiculos' e 'servicos'
	servicosRows, err := tx.Query("SELECT id FROM servicos")
	if err != nil {
		log.Printf("Erro ao obter serviços: %v", err)
		utils.SendJSONError(w, "Erro interno do servidor.", http.StatusInternalServerError)
		return
	}
	defer servicosRows.Close()

	var servicoIDs []int
	for servicosRows.Next() {
		var id int
		if err := servicosRows.Scan(&id); err != nil {
			log.Printf("Erro ao escanear ID do serviço: %v", err)
			continue
		}
		servicoIDs = append(servicoIDs, id)
	}

	veiculosRows, err := tx.Query("SELECT placa FROM veiculos")
	if err != nil {
		log.Printf("Erro ao obter placas: %v", err)
		utils.SendJSONError(w, "Erro interno do servidor.", http.StatusInternalServerError)
		return
	}
	defer veiculosRows.Close()

	var placas []string
	for veiculosRows.Next() {
		var placa string
		if err := veiculosRows.Scan(&placa); err != nil {
			log.Printf("Erro ao escanear placa: %v", err)
			continue
		}
		placas = append(placas, placa)
	}

	for _, placa := range placas {
		for _, servicoID := range servicoIDs {
			var exists bool
			err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM servico_veiculos WHERE placa = ? AND servico_id = ?)", placa, servicoID).Scan(&exists)
			if err != nil {
				log.Printf("Erro ao verificar existência do serviço %d para a placa %s: %v", servicoID, placa, err)
				continue
			}

			if !exists {
				_, err = tx.Exec(`
                    INSERT INTO servico_veiculos (placa, servico_id, km_ultimo_servico, data_ultimo_servico, km_servico_atual, data_servico_atual, status)
                    VALUES (?, ?, ?, ?, ?, ?, ?)`, placa, servicoID, 0, "0001-01-01", 0, "0001-01-01", "desativo")
				if err != nil {
					log.Printf("Erro ao inserir novo serviço %d para a placa %s: %v", servicoID, placa, err)
					continue
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao commitar transação: %v", err)
		utils.SendJSONError(w, "Erro ao salvar dados no banco de dados.", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"message": fmt.Sprintf("Dados de KM importados e sincronizados com sucesso. %d veículos foram processados.", processedCount),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
