package handlers

import (
	// "database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"gerenciador_pecas/database"
	"gerenciador_pecas/utils"
)

// ServicoVeiculoDetalhe é uma struct usada para retornar dados detalhados para o front-end.
// AJUSTE: Incluir os novos campos
type ServicoVeiculoDetalhe struct {
	Placa             string `json:"placa"`
	ServicoID         int    `json:"servico_id"`
	DescricaoServico  string `json:"descricao_servico"`
	KMUltimoServico   int    `json:"km_ultimo_servico"`
	DataUltimoServico string `json:"data_ultimo_servico"`
	Status            string `json:"status"`
	KMServicoAtivo    int    `json:"km_servico_ativo"`
	DataServicoAtivo  string `json:"data_servico_ativo"`
}

// GetServicosDesativadosHandler busca todos os serviços com status 'desativo'.
func GetServicosDesativadosHandler(w http.ResponseWriter, r *http.Request) {
	query := `
        SELECT
            sv.placa,
            sv.servico_id,
            s.descricao_do_servico,
            sv.km_ultimo_servico,
            sv.data_ultimo_servico,
            sv.km_servico_ativo,  -- AJUSTE: Inclui o novo campo
            sv.data_servico_ativo, -- AJUSTE: Inclui o novo campo
            sv.status
        FROM
            servico_veiculos sv
        JOIN
            veiculos v ON sv.placa = v.placa
        JOIN
            servicos s ON sv.servico_id = s.id
        WHERE
            sv.status = 'desativo'
        ORDER BY
            sv.placa;
    `

	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("Erro ao buscar serviços desativados: %v", err)
		utils.SendJSONError(w, "Erro interno ao buscar serviços.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	servicos := []ServicoVeiculoDetalhe{}
	for rows.Next() {
		var s ServicoVeiculoDetalhe
		var data_str string
		// AJUSTE: Adicionar as novas variáveis para o Scan
		var km_ativo int
		var data_ativo_str string

		if err := rows.Scan(&s.Placa, &s.ServicoID, &s.DescricaoServico, &s.KMUltimoServico, &data_str, &km_ativo, &data_ativo_str, &s.Status); err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			continue
		}

		// Lógica de "truca data"
		if data_str == "0001-01-01" {
			s.DataUltimoServico = ""
		} else {
			s.DataUltimoServico = data_str
		}

		// Atribui os novos campos ao struct de retorno
		s.KMServicoAtivo = km_ativo
		if data_ativo_str == "0001-01-01" {
			s.DataServicoAtivo = ""
		} else {
			s.DataServicoAtivo = data_ativo_str
		}

		servicos = append(servicos, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servicos)
}

// AtivarServicoPayload representa o corpo da requisição para ativar um serviço.
type AtivarServicoPayload struct {
	Placa        string `json:"placa"`
	ServicoID    int    `json:"servico_id"`
	KMAtivacao   int    `json:"km_ativacao"`
	DataAtivacao string `json:"data_ativacao"`
}

// AtivarServicoHandler atualiza o status de um serviço para 'ativo' e define os campos de monitoramento.
func AtivarServicoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		utils.SendJSONError(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var payload AtivarServicoPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendJSONError(w, "Corpo da requisição inválido", http.StatusBadRequest)
		return
	}

	if payload.Placa == "" || payload.ServicoID == 0 {
		utils.SendJSONError(w, "Placa e ID do serviço são obrigatórios", http.StatusBadRequest)
		return
	}

	// Valida o formato da data do usuário (dd/MM/yyyy)
	parsedDate, err := time.Parse("02/01/2006", payload.DataAtivacao)
	if err != nil {
		log.Printf("Data de ativação inválida: %v", payload.DataAtivacao)
		utils.SendJSONError(w, "Formato de data inválido. Use dd/MM/yyyy.", http.StatusBadRequest)
		return
	}
	dataAtivacaoDB := parsedDate.Format("2006-01-02")

	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("Erro ao iniciar transação: %v", err)
		utils.SendJSONError(w, "Erro interno ao ativar o serviço.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Consulta SQL para ativar o serviço e definir os campos conforme a sua lógica.
	_, err = tx.Exec(`
		UPDATE servico_veiculos
		SET
			status = ?,
			km_ultimo_servico = ?,
			data_ultimo_servico = ?,
			km_servico_ativo = ?,
			data_servico_ativo = ?,
			km_servico_atual = ?,
			data_servico_atual = ?
		WHERE placa = ? AND servico_id = ?`,
		"ativo",
		payload.KMAtivacao,
		dataAtivacaoDB,
		payload.KMAtivacao,
		dataAtivacaoDB,
		0,
		"0001-01-01",
		payload.Placa,
		payload.ServicoID)

	if err != nil {
		log.Printf("Erro ao atualizar serviço: %v", err)
		utils.SendJSONError(w, "Erro interno ao ativar o serviço.", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		log.Printf("Erro ao commitar transação: %v", err)
		utils.SendJSONError(w, "Erro interno ao ativar o serviço.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Serviço ativado com sucesso.",
	})
}
