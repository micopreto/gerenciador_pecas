package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"gerenciador_pecas/database"
	"gerenciador_pecas/utils"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/types"
)

var (
	waClient *whatsmeow.Client
	jobLock  sync.Mutex
	//baseURL  = "https://seusistema.com" // << Ajuste para o seu domínio real
)

func SetWhatsAppClient(client *whatsmeow.Client) {
	waClient = client
}

type NotificacaoServico struct {
	ID               int
	Placa            string
	DescricaoServico string
	UFVeiculo        string
	KMAtual          int
	KMServicoAtivo   int
	PrazoEmKM        int
	PrazoEmMeses     int
	DataServicoAtivo string
}

type NotificacaoUsuario struct {
	Telefone string
	UF       string
}

func SendWhatsAppMessage(recipientNumber string, message string) error {
	if waClient == nil || !waClient.IsConnected() {
		return fmt.Errorf("cliente do WhatsApp não está conectado")
	}
	recipientJID := types.NewJID(recipientNumber, "s.whatsapp.net")
	msg := &proto.Message{
		Conversation: &message,
	}
	_, err := waClient.SendMessage(context.Background(), recipientJID, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar mensagem para %s: %v", recipientNumber, err)
	}
	return nil
}

func SendNotificationWhatsApp() {
	// Evita execução concorrente
	if !jobLock.TryLock() {
		log.Println("🔒 Envio de notificações já em andamento, ignorando execução concorrente.")
		return
	}
	defer jobLock.Unlock()

	log.Println("⏰ Tentando enviar notificações do WhatsApp...")

	if waClient == nil || !waClient.IsConnected() {
		log.Println("Cliente do WhatsApp não está conectado. Ignorando envio de notificações.")
		return
	}

	allServices, err := getAllActiveServicesWithUF()
	if err != nil {
		log.Printf("Erro ao buscar serviços ativos: %v", err)
		return
	}

	alertasPorUF := make(map[string][]NotificacaoServico)
	for _, s := range allServices {
		var dataBase time.Time
		if s.DataServicoAtivo != "" && s.DataServicoAtivo != "0001-01-01" {
			dataStr := strings.Split(s.DataServicoAtivo, " ")[0]
			dataBase, err = time.Parse("2006-01-02", dataStr)
			if err != nil {
				log.Printf("Erro ao converter data '%s' para serviço da placa %s: %v", s.DataServicoAtivo, s.Placa, err)
				continue
			}
		}

		statusAlerta, _, _ := utils.CalcularAlerta(
			int64(s.KMAtual),
			int64(s.KMServicoAtivo),
			int64(s.PrazoEmKM),
			dataBase,
			int64(s.PrazoEmMeses),
		)

		if statusAlerta == "amarelo" || statusAlerta == "vermelho" {
			alertasPorUF[s.UFVeiculo] = append(alertasPorUF[s.UFVeiculo], s)
		}
	}

	users, err := getUsersForWhatsAppNotifications()
	if err != nil {
		log.Printf("Erro ao buscar usuários para notificação: %v", err)
		return
	}

	for _, user := range users {
		if servicos, ok := alertasPorUF[user.UF]; ok && len(servicos) > 0 {
			messageBody := generateWhatsAppBody(user.UF, servicos)
			numeroNormalizado := utils.NormalizePhoneNumber(user.Telefone)

			err := SendWhatsAppMessage(numeroNormalizado, messageBody)
			if err != nil {
				log.Printf("Falha ao enviar notificação WhatsApp para %s: %v", numeroNormalizado, err)
			} else {
				log.Printf("✅ Notificação WhatsApp enviada para %s (%s)", user.Telefone, user.UF)
			}
		}
	}

	log.Println("✅ Envio de notificações concluído")
}

func getAllActiveServicesWithUF() ([]NotificacaoServico, error) {
	query := `
        SELECT
            sv.servico_id,
            sv.placa,
            s.descricao_do_servico,
            s.prazo_em_km,
            s.prazo_em_meses,
            sv.km_servico_ativo, 
            sv.data_servico_ativo,
            v.km_atual,
            v.unidade_federativa
        FROM
            servico_veiculos sv
        JOIN
            servicos s ON sv.servico_id = s.id
        JOIN
            veiculos v ON sv.placa = v.placa
        WHERE
            sv.status = 'ativo';
    `
	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servicos []NotificacaoServico
	for rows.Next() {
		var s NotificacaoServico
		var kmServicoAtivo sql.NullInt64
		var dataServicoAtivo sql.NullString
		var prazoKM, prazoMeses sql.NullInt64
		var kmAtual sql.NullInt64
		var uf sql.NullString

		if err := rows.Scan(
			&s.ID,
			&s.Placa,
			&s.DescricaoServico,
			&prazoKM,
			&prazoMeses,
			&kmServicoAtivo,
			&dataServicoAtivo,
			&kmAtual,
			&uf,
		); err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			continue
		}

		s.PrazoEmKM = int(prazoKM.Int64)
		s.PrazoEmMeses = int(prazoMeses.Int64)
		s.KMServicoAtivo = int(kmServicoAtivo.Int64)
		s.KMAtual = int(kmAtual.Int64)
		s.UFVeiculo = uf.String
		s.DataServicoAtivo = dataServicoAtivo.String

		servicos = append(servicos, s)
	}

	return servicos, nil
}

func getUsersForWhatsAppNotifications() ([]NotificacaoUsuario, error) {
	rows, err := database.DB.Query("SELECT whats_up, unidade_federativa FROM usuarios WHERE whats_up IS NOT NULL AND unidade_federativa IS NOT NULL")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []NotificacaoUsuario
	for rows.Next() {
		var user NotificacaoUsuario
		if err := rows.Scan(&user.Telefone, &user.UF); err != nil {
			log.Printf("Erro ao escanear usuário: %v", err)
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

func generateWhatsAppBody(uf string, alerts []NotificacaoServico) string {
	var body strings.Builder
	body.WriteString(fmt.Sprintf("🚨 *ALERTA DE SERVIÇOS PENDENTES (%s)*\n\n", uf))

	for i, alerta := range alerts {
		confirmLink := fmt.Sprintf("%s/confirmar-servico?placa=%s&servico_id=%d", baseURL, alerta.Placa, alerta.ID)
		body.WriteString(fmt.Sprintf(
			"📋 *Veículo %d:*\n"+
				"🚗 *Placa:* %s\n"+
				"🔧 *Serviço:* %s\n"+
				"🔗 *Link para confirmar:*\n%s\n\n",
			i+1,
			alerta.Placa,
			alerta.DescricaoServico,
			confirmLink,
		))
	}

	body.WriteString("⏰ *Atenção:* Verifique e agende as manutenções necessárias o mais rápido possível.")
	return body.String()
}
