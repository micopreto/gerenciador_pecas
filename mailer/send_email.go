package mailer

import (
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

// Email representa a estrutura de um e-mail a ser enviado
type Email struct {
	To      string
	Subject string
	Body    string
}

// SendEmail envia um e-mail usando as configurações de variáveis de ambiente.
func SendEmail(email Email) error {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")

	if smtpHost == "" || smtpPort == "" || smtpUser == "" || smtpPass == "" {
		return fmt.Errorf("variáveis de ambiente SMTP não configuradas")
	}

	port, err := strconv.Atoi(smtpPort)
	if err != nil {
		return fmt.Errorf("porta SMTP inválida: %w", err)
	}

	m := gomail.NewMessage()
	m.SetHeader("From", smtpUser)
	m.SetHeader("To", email.To)
	m.SetHeader("Subject", email.Subject)
	m.SetBody("text/html", email.Body)

	d := gomail.NewDialer(smtpHost, port, smtpUser, smtpPass)

	// Opções de segurança para o seu servidor
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("erro ao enviar e-mail: %w", err)
	}

	log.Printf("E-mail enviado com sucesso para %s", email.To)
	return nil
}
