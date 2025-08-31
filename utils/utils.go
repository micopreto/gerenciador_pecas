package utils

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"log"
	"math"
	"net/http"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Mapa de tokens válidos com suas datas de expiração
var validTokens = make(map[string]time.Time)

// SendJSONError envia uma resposta de erro JSON com o status HTTP fornecido.
func SendJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// NormalizePhoneNumber formata um número de telefone para o padrão DDXXXXXXXX.
func NormalizePhoneNumber(phone string) string {
	re := regexp.MustCompile("[^0-9]+")
	normalized := re.ReplaceAllString(phone, "")
	if len(normalized) > 10 {
		return normalized[len(normalized)-10:]
	}
	return normalized
}

// SendJSONResponse envia uma resposta JSON com status 200 OK.
func SendJSONResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Erro ao codificar resposta JSON", http.StatusInternalServerError)
	}
}

// CalcularAlerta determina o status de alerta com base em km e/ou tempo.
func CalcularAlerta(kmAtual, kmBase, frequenciaKM int64, dataBase time.Time, frequenciaMeses int64) (string, int, int) {
	statusKM := "verde"
	kmParaAlerta := math.MaxInt64
	statusTempo := "verde"
	diasParaAlerta := math.MaxInt32

	if frequenciaKM > 0 {
		kmTotal := kmBase + frequenciaKM
		kmRestante := int(kmTotal - kmAtual)
		kmParaAlerta = kmRestante

		if kmRestante <= 0 {
			statusKM = "vermelho"
		} else if kmRestante <= 1000 {
			statusKM = "amarelo"
		}
	}

	if frequenciaMeses > 0 && !dataBase.IsZero() {
		dataAlerta := dataBase.AddDate(0, int(frequenciaMeses), 0)
		diasRestantes := int(time.Until(dataAlerta).Hours() / 24)
		diasParaAlerta = diasRestantes

		if diasRestantes < 0 {
			statusTempo = "vermelho"
		} else if diasRestantes <= 10 {
			statusTempo = "amarelo"
		}
	}

	finalStatus := "verde"
	if statusKM == "vermelho" || statusTempo == "vermelho" {
		finalStatus = "vermelho"
	} else if statusKM == "amarelo" || statusTempo == "amarelo" {
		finalStatus = "amarelo"
	}

	if kmParaAlerta == math.MaxInt64 {
		kmParaAlerta = 0
	}
	if diasParaAlerta == math.MaxInt32 {
		diasParaAlerta = 0
	}

	return finalStatus, kmParaAlerta, diasParaAlerta
}

// RenderTemplate renderiza um template HTML com os dados fornecidos.
func RenderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		log.Printf("Erro ao carregar o template %s: %v", tmpl, err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}
	if err := t.Execute(w, data); err != nil {
		log.Printf("Erro ao executar o template %s: %v", tmpl, err)
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
	}
}

// SendHTMLPage envia uma página HTML simples.
func SendHTMLPage(w http.ResponseWriter, message string, statusCode int, statusType string) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(statusCode)

	alertClass := "success"
	if statusCode < 200 || statusCode >= 300 {
		alertClass = "danger"
	}

	htmlResponse := `
    <!DOCTYPE html>
    <html lang="pt-br">
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>` + statusType + `</title>
        <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.3/dist/css/bootstrap.min.css" rel="stylesheet">
        <style>
            .container { margin-top: 50px; text-align: center; }
            .alert { font-size: 1.25rem; }
        </style>
    </head>
    <body>
        <div class="container">
            <div class="alert alert-` + alertClass + `" role="alert">
                ` + template.HTMLEscapeString(message) + `
            </div>
            <a href="/" class="btn btn-primary mt-3">Voltar para o Início</a>
        </div>
    </body>
    </html>`

	w.Write([]byte(htmlResponse))
}

// GenerateAuthToken gera um token de autenticação seguro e registra sua expiração.
func GenerateAuthToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	validTokens[token] = time.Now().Add(24 * time.Hour)
	return token, nil
}

// ValidateAuthToken verifica se o token é válido e não expirou.
func ValidateAuthToken(token string) bool {
	expiration, exists := validTokens[token]
	return exists && time.Now().Before(expiration)
}

// InvalidateAuthToken remove o token do mapa, invalidando-o.
func InvalidateAuthToken(token string) {
	delete(validTokens, token)
}

// HashPassword hasheia uma senha usando bcrypt.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}
