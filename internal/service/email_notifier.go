package service

import (
	"aviamess/internal/model"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"time"
)

type EmailCrewNotifier struct {
	config EmailConfig
}

func NewEmailCrewNotifier(config EmailConfig) (*EmailCrewNotifier, error) {
	port, err := strconv.Atoi(config.Port)
	if err != nil || port <= 0 || port > 65535 {
		return nil, fmt.Errorf("некорректный SMTP_PORT")
	}

	if config.Host == "" ||
		config.From == "" ||
		config.To == "" {
		return nil, fmt.Errorf("не заполнены обязательные настройки SMTP")
	}

	if _, err := mail.ParseAddress(config.From); err != nil {
		return nil, fmt.Errorf("некорректный SMTP_FROM: %w", err)
	}

	if _, err := mail.ParseAddress(config.To); err != nil {
		return nil, fmt.Errorf("некорректный SMTP_TO: %w", err)
	}

	if config.Username == "" || config.Password == "" {
		return nil, fmt.Errorf("не указаны учётные данные SMTP")
	}

	return &EmailCrewNotifier{config: config}, nil
}

func (n *EmailCrewNotifier) send(subject, body string) error {
	address := net.JoinHostPort(n.config.Host, n.config.Port)

	message := []byte(
		"From: " + n.config.From + "\r\n" +
			"To: " + n.config.To + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body + "\r\n",
	)

	conn, err := net.DialTimeout("tcp", address, 10*time.Second)
	if err != nil {
		return fmt.Errorf("ошибка подключения к SMTP: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, n.config.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); !ok {
		return fmt.Errorf("SMTP-сервер не поддерживает STARTTLS")
	}

	tlsConfig := &tls.Config{
		ServerName: n.config.Host,
		MinVersion: tls.VersionTLS12,
	}

	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("ошибка защищённого соединения: %w", err)
	}

	auth := smtp.PlainAuth(
		"",
		n.config.Username,
		n.config.Password,
		n.config.Host,
	)

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("ошибка SMTP-аутентификации: %w", err)
	}

	if err := client.Mail(n.config.From); err != nil {
		return err
	}

	if err := client.Rcpt(n.config.To); err != nil {
		return err
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}

	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	return client.Quit()
}

func (n *EmailCrewNotifier) AssignmentCreated(a model.CrewAssignment) error {
	return n.send(
		"Crew assignment created",
		fmt.Sprintf(
			"Создано назначение\nРейс: %d\nПилот: %d\nРоль: %s",
			a.FlightID,
			a.PilotID,
			a.Role,
		),
	)
}

func (n *EmailCrewNotifier) AssignmentUpdated(a model.CrewAssignment) error {
	return n.send(
		"Crew assignment updated",
		fmt.Sprintf(
			"Изменено назначение\nID: %d\nРейс: %d\nПилот: %d\nРоль: %s",
			a.ID,
			a.FlightID,
			a.PilotID,
			a.Role,
		),
	)
}

func (n *EmailCrewNotifier) AssignmentDeleted(a model.CrewAssignment) error {
	return n.send(
		"Crew assignment deleted",
		fmt.Sprintf(
			"Удалено назначение\nID: %d\nРейс: %d\nПилот: %d",
			a.ID,
			a.FlightID,
			a.PilotID,
		),
	)
}
