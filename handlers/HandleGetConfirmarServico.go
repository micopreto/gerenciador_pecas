package handlers

import (
	"gerenciador_pecas/database"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

func HandleGetConfirmarServico(w http.ResponseWriter, r *http.Request) {
	placa := r.URL.Query().Get("placa")
	servicoIDStr := r.URL.Query().Get("servico_id")

	servicoID, err := strconv.Atoi(servicoIDStr)
	if err != nil || placa == "" {
		http.Error(w, "Parâmetros inválidos", http.StatusBadRequest)
		return
	}

	tmpl, err := template.ParseFiles("templates/confirmar_servico.html")
	if err != nil {
		http.Error(w, "Erro ao carregar template", http.StatusInternalServerError)
		return
	}

	data := struct {
		Placa     string
		ServicoID int
	}{
		Placa:     placa,
		ServicoID: servicoID,
	}

	tmpl.Execute(w, data)
}
func ConfirmarServicoPageHandler(w http.ResponseWriter, r *http.Request) {
	placa := r.URL.Query().Get("placa")
	servicoIDStr := r.URL.Query().Get("servico_id")

	servicoID, err := strconv.Atoi(servicoIDStr)
	if err != nil || placa == "" {
		http.Error(w, "Parâmetros inválidos", http.StatusBadRequest)
		return
	}

	// Buscar dados do serviço no banco
	var descricao string
	var kmUltimo int
	var dataUltimoStr string

	err = database.DB.QueryRow(`
        SELECT s.descricao_do_servico, sv.km_ultimo_servico, sv.data_ultimo_servico
        FROM servico_veiculos sv
        JOIN servicos s ON sv.servico_id = s.id
        WHERE sv.placa = ? AND sv.servico_id = ?`,
		placa, servicoID).Scan(&descricao, &kmUltimo, &dataUltimoStr)

	if err != nil {
		http.Error(w, "Serviço não encontrado", http.StatusNotFound)
		return
	}

	var dataUltimo time.Time
	if dataUltimoStr != "" && dataUltimoStr != "0001-01-01" {
		dataUltimo, _ = time.Parse("2006-01-02", dataUltimoStr)
	}

	// Montar dados para o template
	tmplData := struct {
		Placa             string
		ServicoID         int
		DescricaoServico  string
		KmUltimoServico   int
		DataUltimoServico time.Time
	}{
		Placa:             placa,
		ServicoID:         servicoID,
		DescricaoServico:  descricao,
		KmUltimoServico:   kmUltimo,
		DataUltimoServico: dataUltimo,
	}

	tmpl, err := template.ParseFiles("templates/confirmar_servico.html")
	if err != nil {
		http.Error(w, "Erro ao carregar template", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, tmplData)
}
