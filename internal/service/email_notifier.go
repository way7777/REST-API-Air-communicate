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
	config       EmailConfig
	pilotService PilotService
	flightInfo   string
}

func NewEmailCrewNotifier(
	config EmailConfig,
	pilotService PilotService,
) (*EmailCrewNotifier, error) {

	port, err := strconv.Atoi(config.Port)

	if err != nil || port <= 0 || port > 65535 {
		return nil, fmt.Errorf("некорректный SMTP_PORT")
	}

	if config.Host == "" || config.From == "" {
		return nil, fmt.Errorf(
			"не заполнены обязательные настройки SMTP",
		)
	}

	if _, err := mail.ParseAddress(config.From); err != nil {
		return nil, fmt.Errorf("некорректный SMTP_FROM: %w", err)
	}

	if config.To != "" {
		if _, err := mail.ParseAddress(config.To); err != nil {
			return nil, fmt.Errorf("некорректный SMTP_TO: %w", err)
		}
	}

	if config.Username == "" || config.Password == "" {
		return nil, fmt.Errorf(
			"не указаны учётные данные SMTP",
		)
	}

	if pilotService == nil {
		return nil, fmt.Errorf("сервис пилотов не передан")
	}

	return &EmailCrewNotifier{
		config:       config,
		pilotService: pilotService,
	}, nil
}

func (n *EmailCrewNotifier) send(
	pilotID int,
	subject, body string,
) error {
	recipient, err := n.recipient(pilotID)

	if err != nil {
		return err
	}
	address := net.JoinHostPort(n.config.Host, n.config.Port)

	if n.flightInfo != "" {
		body += "\n" + n.flightInfo
	}
	message := []byte(
		"From: " + n.config.From + "\r\n" +
			"To: " + recipient + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body + "\r\n",
	)

	tlsConfig := &tls.Config{
		ServerName: n.config.Host,
		MinVersion: tls.VersionTLS12,
	}

	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
	}

	conn, err := tls.DialWithDialer(
		dialer,
		"tcp",
		address,
		tlsConfig,
	)
	if err != nil {
		return fmt.Errorf("ошибка TLS-подключения к SMTP: %w", err)
	}

	defer conn.Close()

	if err := conn.SetDeadline(
		time.Now().Add(10 * time.Second),
	); err != nil {
		return err
	}

	client, err := smtp.NewClient(conn, n.config.Host)
	if err != nil {
		return fmt.Errorf("ошибка создания SMTP-клиента: %w", err)
	}
	defer client.Close()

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

	if err := client.Rcpt(recipient); err != nil {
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
		a.PilotID,
		"Crew assignment created",
		fmt.Sprintf(
			"Создано назначение\nРейс: %d\nПилот: %d\nРоль: %s",
			a.FlightID,
			a.PilotID,
			a.Role,
		),
	)
}

func (n *EmailCrewNotifier) AssignmentUpdated(
	a model.CrewAssignment,
) error {
	if a.Status == "completed" {
		return n.send(a.PilotID, "Flight completed", fmt.Sprintf("Рейс %d завершён. Назначение %d закрыто.", a.FlightID, a.ID))
	}
	if a.Status == "cancelled" {
		return n.send(
			a.PilotID,
			"Crew assignment cancelled",
			fmt.Sprintf(
				"Авиарейс отменён.\n"+
					"Ваше назначение прекращено.\n"+
					"ID назначения: %d\n"+
					"Рейс: %d\n"+
					"Пилот: %d\n"+
					"Роль: %s",
				a.ID,
				a.FlightID,
				a.PilotID,
				a.Role,
			),
		)
	}

	return n.send(
		a.PilotID,
		"Crew assignment updated",
		fmt.Sprintf(
			"Изменено назначение\n"+
				"ID: %d\n"+
				"Рейс: %d\n"+
				"Пилот: %d\n"+
				"Роль: %s",
			a.ID,
			a.FlightID,
			a.PilotID,
			a.Role,
		),
	)
}

func (n *EmailCrewNotifier) AssignmentDeleted(a model.CrewAssignment) error {
	return n.send(
		a.PilotID,
		"Crew assignment deleted",
		fmt.Sprintf(
			"Удалено назначение\nID: %d\nРейс: %d\nПилот: %d",
			a.ID,
			a.FlightID,
			a.PilotID,
		),
	)
}

func (n *EmailCrewNotifier) recipient(
	pilotID int,
) (string, error) {

	// Демонстрационный режим.
	if n.config.To != "" {
		address, err := mail.ParseAddress(n.config.To)
		if err != nil {
			return "", err
		}

		return address.Address, nil
	}

	// Персональный режим.
	pilot, found, err := n.pilotService.GetByID(pilotID)
	if err != nil {
		return "", err
	}

	if !found {
		return "", ErrPilotNotFound
	}

	if pilot.Email == "" {
		return "", fmt.Errorf(
			"у пилота %d не указан email",
			pilotID,
		)
	}

	address, err := mail.ParseAddress(pilot.Email)

	if err != nil {
		return "", fmt.Errorf(
			"некорректный email пилота %d: %w",
			pilotID,
			err,
		)
	}

	return address.Address, nil
}

// Snapshot фиксирует получателя и расписание, пока действует транзакция.
// SMTP-соединение откроется только после её успешной фиксации.
func (n EmailCrewNotifier) Snapshot(a model.CrewAssignment, ps PilotService, fs FlightService) (CrewNotifier, error) {
	n.pilotService = ps
	recipient, err := n.recipient(a.PilotID)
	if err != nil {
		return nil, err
	}
	f, found, err := fs.GetByID(a.FlightID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrFlightNotFound
	}
	n.flightInfo = describeFlight(f)
	n.config.To = recipient
	n.pilotService = nil
	return &n, nil
}
