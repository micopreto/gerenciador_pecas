package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"sort"
	"time"

	"gerenciador_pecas/database"
	"gerenciador_pecas/utils"
)

// ServicoAtivoDetalhe representa a informação detalhada para o front-end.
type ServicoAtivoDetalhe struct {
	Placa                      string `json:"placa"`
	ServicoID                  int    `json:"servico_id"`
	DescricaoServico           string `json:"descricao_servico"`
	PrazoEmKM                  int    `json:"prazo_em_km"`
	PrazoEmMeses               int    `json:"prazo_em_meses"`
	KMUltimoServico            int    `json:"km_ultimo_servico"`
	DataUltimoServicoFormatada string `json:"data_ultimo_servico"`
	KMServicoAtivo             int    `json:"km_servico_ativo"`
	DataServicoAtivoFormatada  string `json:"data_servico_ativo"`
	KMAtual                    int    `json:"km_atual"`
	Status                     string `json:"status"`
	StatusAlerta               string `json:"status_alerta"`
	KMparaAlerta               int    `json:"km_para_alerta"`
	DiasParaAlerta             int    `json:"dias_para_alerta"`
}

// ServicosAtivosHandler busca todos os serviços com status 'ativo', calcula o alerta e ordena.
func ServicosAtivosHandler(w http.ResponseWriter, r *http.Request) {
	query := `
        SELECT
            sv.placa,
            sv.servico_id,
            s.descricao_do_servico,
            s.prazo_em_km,
            s.prazo_em_meses,
            sv.km_ultimo_servico,
            sv.data_ultimo_servico,
            sv.km_servico_ativo,
            sv.data_servico_ativo,
            v.km_atual,
            sv.status
        FROM
            servico_veiculos sv
        JOIN
            servicos s ON sv.servico_id = s.id
        JOIN
            veiculos v ON sv.placa = v.placa
        WHERE
            sv.status = 'ativo'
        ORDER BY
            sv.placa;
    `
	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("Erro ao buscar serviços ativos: %v", err)
		utils.SendJSONError(w, "Erro interno ao buscar serviços ativos.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var servicosAtivos []ServicoAtivoDetalhe
	for rows.Next() {
		var s ServicoAtivoDetalhe
		var kmUltimo, kmAtivo sql.NullInt64
		var dataUltimo, dataAtivo sql.NullString
		var prazoKM, prazoMeses sql.NullInt64

		if err := rows.Scan(
			&s.Placa,
			&s.ServicoID,
			&s.DescricaoServico,
			&prazoKM,
			&prazoMeses,
			&kmUltimo,
			&dataUltimo,
			&kmAtivo,
			&dataAtivo,
			&s.KMAtual,
			&s.Status,
		); err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			utils.SendJSONError(w, "Erro ao processar dados do serviço.", http.StatusInternalServerError)
			return
		}

		s.KMUltimoServico = int(kmUltimo.Int64)
		s.KMServicoAtivo = int(kmAtivo.Int64)
		s.PrazoEmKM = int(prazoKM.Int64)
		s.PrazoEmMeses = int(prazoMeses.Int64)

		var dataUltimoTime, dataAtivoTime time.Time
		if dataUltimo.Valid {
			t, err := time.Parse(time.RFC3339, dataUltimo.String)
			if err != nil {
				t, _ = time.Parse("2006-01-02", dataUltimo.String)
			}
			dataUltimoTime = t
			s.DataUltimoServicoFormatada = t.Format("02/01/2006")
		}
		if dataAtivo.Valid {
			t, err := time.Parse(time.RFC3339, dataAtivo.String)
			if err != nil {
				t, _ = time.Parse("2006-01-02", dataAtivo.String)
			}
			dataAtivoTime = t
			s.DataServicoAtivoFormatada = t.Format("02/01/2006")
		}

		var kmBase int
		var dataBase time.Time
		if dataAtivo.Valid && dataAtivo.String != "" {
			dataBase = dataAtivoTime
			kmBase = s.KMServicoAtivo
		} else if dataUltimo.Valid && dataUltimo.String != "" {
			dataBase = dataUltimoTime
			kmBase = s.KMUltimoServico
		} else {
			s.StatusAlerta = "verde"
			s.KMparaAlerta = 0
			s.DiasParaAlerta = 0
			servicosAtivos = append(servicosAtivos, s)
			continue
		}

		s.StatusAlerta, s.KMparaAlerta, s.DiasParaAlerta = utils.CalcularAlerta(
			int64(s.KMAtual),
			int64(kmBase),
			int64(s.PrazoEmKM),
			dataBase,
			int64(s.PrazoEmMeses),
		)

		servicosAtivos = append(servicosAtivos, s)
	}

	sort.Slice(servicosAtivos, func(i, j int) bool {
		ordemAlerta := map[string]int{"vermelho": 1, "amarelo": 2, "verde": 3}
		alertaA := ordemAlerta[servicosAtivos[i].StatusAlerta]
		alertaB := ordemAlerta[servicosAtivos[j].StatusAlerta]

		if alertaA != alertaB {
			return alertaA < alertaB
		}
		return servicosAtivos[i].Placa < servicosAtivos[j].Placa
	})

	utils.SendJSONResponse(w, servicosAtivos)
}
