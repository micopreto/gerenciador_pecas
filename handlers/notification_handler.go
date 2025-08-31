package handlers

import (
	"bytes"
	"database/sql"
	"fmt"
	"log"
	"os"
	"text/template"
	"time"

	"gerenciador_pecas/database"
	"gerenciador_pecas/mailer"
	"gerenciador_pecas/utils"
)

// Variável global para a URL base
var baseURL string

func init() {
	baseURL = os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
}

type ServiceAlert struct {
	Placa            string
	ServicoID        int
	DescricaoServico string
	StatusAlerta     string
	KMparaAlerta     int
	DiasParaAlerta   int
}

type User struct {
	Email    string
	Telefone string
	UF       string
}

// Envia e-mails de notificação
func SendNotificationEmails() {
	users, err := getUsersForNotifications()
	if err != nil {
		log.Printf("Erro ao buscar usuários para notificação: %v", err)
		return
	}

	for _, user := range users {
		alertServices, err := getServicesInAlertByUF(user.UF)
		if err != nil {
			log.Printf("Erro ao buscar serviços em alerta para a UF %s: %v", user.UF, err)
			continue
		}

		if len(alertServices) == 0 {
			log.Printf("Nenhum serviço em alerta encontrado para a UF %s. E-mail não será enviado.", user.UF)
			continue
		}

		subject := fmt.Sprintf("Aviso: Serviços de Veículos em Alerta - UF %s", user.UF)
		body, err := generateEmailBody(alertServices)
		if err != nil {
			log.Printf("Erro ao gerar corpo do e-mail para %s: %v", user.Email, err)
			continue
		}

		email := mailer.Email{
			To:      user.Email,
			Subject: subject,
			Body:    body,
		}

		if err := mailer.SendEmail(email); err != nil {
			log.Printf("Erro ao enviar e-mail para %s: %v", user.Email, err)
		}
	}
}

func getUsersForNotifications() ([]User, error) {
	rows, err := database.DB.Query(`
        SELECT email, unidade_federativa 
        FROM usuarios 
        WHERE email IS NOT NULL AND unidade_federativa IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Email, &user.UF); err != nil {
			log.Printf("Erro ao escanear usuário: %v", err)
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

// Monta o corpo HTML do e-mail
func generateEmailBody(alerts []ServiceAlert) (string, error) {
	type TemplateData struct {
		Alerts  []ServiceAlert
		BaseURL string
	}

	const emailTemplate = `
    <html>
    <head>
        <title>Relatório de Alerta de Manutenção de Veículos</title>
    </head>
    <body>
        <h2>Relatório de Alerta de Manutenção</h2>
        <p>Prezado(a) usuário(a),</p>
        <p>Este é um aviso automático sobre os serviços de manutenção em alerta para os veículos da sua frota. Clique no link ao lado de cada serviço para confirmar a realização.</p>
        <table border="1" cellpadding="5" cellspacing="0" style="width:100%; border-collapse: collapse;">
            <thead>
                <tr style="background-color:#f2f2f2;">
                    <th>Placa</th>
                    <th>Serviço</th>
                    <th>Status</th>
                    <th>KM Restantes</th>
                    <th>Dias Restantes</th>
                    <th>Ação</th>
                </tr>
            </thead>
            <tbody>
                {{range .Alerts}}
                <tr>
                    <td>{{.Placa}}</td>
                    <td>{{.DescricaoServico}}</td>
                    <td>{{.StatusAlerta}}</td>
                    <td>{{.KMparaAlerta}}</td>
                    <td>{{.DiasParaAlerta}}</td>                    
                    <td><a href="{{$.BaseURL}}/confirmar-servico?placa={{.Placa}}&servico_id={{.ServicoID}}">Confirmar Serviço</a></td>
                </tr>
                {{end}}
            </tbody>
        </table>
        <p style="margin-top: 20px;">Atenciosamente,</p>
        <p>Equipe de Manutenção de Frotas</p>
    </body>
    </html>
    `

	tmpl, err := template.New("email").Parse(emailTemplate)
	if err != nil {
		return "", err
	}

	data := TemplateData{
		Alerts:  alerts,
		BaseURL: baseURL,
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return "", err
	}

	return body.String(), nil
}

func getServicesInAlertByUF(uf string) ([]ServiceAlert, error) {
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
            v.km_atual
        FROM
            servico_veiculos sv
        JOIN
            servicos s ON sv.servico_id = s.id
        JOIN
            veiculos v ON sv.placa = v.placa
        WHERE
            sv.status = 'ativo' AND v.unidade_federativa = ?;
    `
	rows, err := database.DB.Query(query, uf)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []ServiceAlert
	for rows.Next() {
		var s struct {
			Placa             string
			ServicoID         int
			DescricaoServico  string
			PrazoKM           sql.NullInt64
			PrazoMeses        sql.NullInt64
			KmUltimoServico   sql.NullInt64
			DataUltimoServico sql.NullString
			KmServicoAtivo    sql.NullInt64
			DataServicoAtivo  sql.NullString
			KmAtual           int
		}

		if err := rows.Scan(
			&s.Placa,
			&s.ServicoID,
			&s.DescricaoServico,
			&s.PrazoKM,
			&s.PrazoMeses,
			&s.KmUltimoServico,
			&s.DataUltimoServico,
			&s.KmServicoAtivo,
			&s.DataServicoAtivo,
			&s.KmAtual,
		); err != nil {
			log.Printf("Erro ao escanear serviço de veículo: %v", err)
			continue
		}

		// Determinar base de cálculo
		var kmBase int64
		var dataBase time.Time
		if s.DataServicoAtivo.Valid && s.DataServicoAtivo.String != "" {
			dataBase, err = time.Parse("2006-01-02", s.DataServicoAtivo.String)
			if err != nil {
				log.Printf("Erro ao converter data_servico_ativo para %s: %v", s.Placa, err)
				continue
			}
			kmBase = s.KmServicoAtivo.Int64
		} else if s.DataUltimoServico.Valid && s.DataUltimoServico.String != "" {
			dataBase, err = time.Parse("2006-01-02", s.DataUltimoServico.String)
			if err != nil {
				log.Printf("Erro ao converter data_ultimo_servico para %s: %v", s.Placa, err)
				continue
			}
			kmBase = s.KmUltimoServico.Int64
		} else {
			continue // sem base válida, ignora
		}

		// Calcular alerta
		status, kmRestante, diasRestantes := utils.CalcularAlerta(
			int64(s.KmAtual),
			kmBase,
			s.PrazoKM.Int64,
			dataBase,
			s.PrazoMeses.Int64,
		)

		if status == "vermelho" || status == "amarelo" {
			alerts = append(alerts, ServiceAlert{
				Placa:            s.Placa,
				ServicoID:        s.ServicoID,
				DescricaoServico: s.DescricaoServico,
				StatusAlerta:     status,
				KMparaAlerta:     kmRestante,
				DiasParaAlerta:   diasRestantes,
			})
		}
	}
	return alerts, nil
}
