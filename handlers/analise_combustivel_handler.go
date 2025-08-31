package handlers

import (
	"encoding/json"
	"fmt"
	"gerenciador_pecas/models"
	"gerenciador_pecas/utils"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Struct temporária para a leitura inicial dos dados brutos do Excel
type rawData struct {
	Placa       string
	Combustivel string
	Media       float64
	Marcador    float64
	DataHora    time.Time
}

// parseDate tenta analisar a string em múltiplos formatos de data e hora.
func parseDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)
	formats := []string{
		"02/01/06 15:04:05",   // DD/MM/YY hh:mm:ss
		"02/01/06 15:04",      // DD/MM/YY hh:mm
		"02/01/06",            // DD/MM/YY
		"02/01/2006 15:04:05", // DD/MM/YYYY hh:mm:ss
		"02/01/2006 15:04",    // DD/MM/YYYY hh:mm
		"02/01/2006",          // DD/MM/YYYY
	}
	for _, format := range formats {
		t, err := time.Parse(format, dateStr)
		if err == nil {
			// Retorna apenas a data, ignorando a hora
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()), nil
		}
	}
	return time.Time{}, fmt.Errorf("não foi possível analisar a data '%s' com nenhum dos formatos esperados", dateStr)
}

// AnaliseCombustivelHandler processa o arquivo Excel para análise de consumo
func AnaliseCombustivelHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		utils.SendJSONError(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("excelFile")
	if err != nil {
		utils.SendJSONError(w, "Erro ao receber arquivo: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	xlsx, err := excelize.OpenReader(file)
	if err != nil {
		utils.SendJSONError(w, "Erro ao ler o arquivo XLSX: "+err.Error(), http.StatusBadRequest)
		return
	}

	rows, err := xlsx.GetRows("Sheet1")
	if err != nil {
		utils.SendJSONError(w, "Erro ao ler as linhas da planilha XLSX: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(rows) < 1 {
		utils.SendJSONError(w, "O arquivo está vazio.", http.StatusBadRequest)
		return
	}

	dataHoraIndex, frotaIndex, combustivelIndex, mediaIndex, marcadorIndex := -1, -1, -1, -1, -1
	headerRowIndex := -1

	for i, row := range rows {
		if i >= 10 {
			break
		}
		for j, col := range row {
			switch strings.TrimSpace(col) {
			case "Data e hora":
				dataHoraIndex = j
			case "Frota/Patrimônio":
				frotaIndex = j
			case "Combustível":
				combustivelIndex = j
			case "Média":
				mediaIndex = j
			case "Marcador":
				marcadorIndex = j
			}
		}
		if dataHoraIndex != -1 && frotaIndex != -1 && combustivelIndex != -1 && mediaIndex != -1 && marcadorIndex != -1 {
			headerRowIndex = i
			break
		}
	}

	if headerRowIndex == -1 {
		utils.SendJSONError(w, "O arquivo deve conter as colunas 'Data e hora', 'Frota/Patrimônio', 'Combustível', 'Média' e 'Marcador'.", http.StatusBadRequest)
		return
	}

	rawDataByPlaca := make(map[string][]rawData)
	for _, row := range rows[headerRowIndex+1:] {
		if len(row) <= frotaIndex || len(row) <= mediaIndex || len(row) <= dataHoraIndex || len(row) <= combustivelIndex || len(row) <= marcadorIndex {
			continue
		}

		placa := strings.TrimSpace(row[frotaIndex])
		mediaStr := strings.TrimSpace(row[mediaIndex])
		dataHoraStr := strings.TrimSpace(row[dataHoraIndex])
		combustivel := strings.TrimSpace(row[combustivelIndex])
		marcadorStr := strings.TrimSpace(row[marcadorIndex])

		media, err := strconv.ParseFloat(mediaStr, 64)
		if err != nil {
			log.Printf("Aviso: Média '%s' para a placa '%s' não é um número válido. Ignorando.\n", mediaStr, placa)
			continue
		}

		marcador, err := strconv.ParseFloat(marcadorStr, 64)
		if err != nil {
			log.Printf("Aviso: Marcador '%s' para a placa '%s' não é um número válido. Ignorando.\n", marcadorStr, placa)
			continue
		}

		dataHora, err := parseDate(dataHoraStr)
		if err != nil {
			log.Printf("Aviso: Data '%s' para a placa '%s' não é válida. Ignorando. Detalhes do erro: %v\n", dataHoraStr, placa, err)
			continue
		}

		// Agrupamento dos combustíveis
		if strings.Contains(combustivel, "Diesel") {
			combustivel = "Diesel"
		} else if strings.Contains(strings.ToLower(combustivel), "gasolina") {
			combustivel = "Gasolina"
		} else if strings.Contains(strings.ToLower(combustivel), "arla") {
			combustivel = "Arla"
		}

		rawDataByPlaca[placa] = append(rawDataByPlaca[placa], rawData{
			Placa:       placa,
			Combustivel: combustivel,
			Media:       media,
			Marcador:    marcador,
			DataHora:    dataHora,
		})
	}

	var consumos []models.ConsumoVeiculo
	for _, dataList := range rawDataByPlaca {
		sort.Slice(dataList, func(i, j int) bool {
			return dataList[i].DataHora.Before(dataList[j].DataHora)
		})

		for i := 1; i < len(dataList); i++ {
			viagem := dataList[i].Marcador - dataList[i-1].Marcador
			if viagem > 0 && dataList[i].Media > 0 {
				litros := viagem / dataList[i].Media
				consumos = append(consumos, models.ConsumoVeiculo{
					Placa:       dataList[i].Placa,
					Combustivel: dataList[i].Combustivel,
					Media:       dataList[i].Media,
					Litros:      litros,
					DataHora:    dataList[i].DataHora,
				})
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(consumos)
}
