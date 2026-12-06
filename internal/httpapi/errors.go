package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

// ErrorResponse представляет единый формат ответа об ошибке.
type ErrorResponse struct {
	Message string `json:"message"`
}

// writeError отправляет клиенту ошибку в формате JSON.
func writeError(
	w http.ResponseWriter,
	status int,
	message string,
) {
	log.Printf("HTTP %d: запрос отклонён: %s", status, message)

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(
		ErrorResponse{
			Message: message,
		},
	); err != nil {
		log.Printf(
			"Ошибка формирования JSON-ответа: %v",
			err,
		)
	}
}

// writeJSONDecodeError формирует понятное сообщение
// при некорректном теле запроса.
func writeJSONDecodeError(
	w http.ResponseWriter,
	err error,
) {

	var syntaxError *json.SyntaxError
	var typeError *json.UnmarshalTypeError

	switch {

	case errors.Is(err, io.EOF):
		writeError(
			w,
			http.StatusBadRequest,
			"Тело запроса отсутствует. Передайте необходимые данные в формате JSON.",
		)

	case errors.Is(err, io.ErrUnexpectedEOF):
		writeError(
			w,
			http.StatusBadRequest,
			"Тело запроса содержит незавершённый JSON. Проверьте полноту переданных данных.",
		)

	case errors.As(err, &syntaxError):
		writeError(
			w,
			http.StatusBadRequest,
			fmt.Sprintf(
				"Некорректный синтаксис JSON в позиции %d. Проверьте структуру тела запроса.",
				syntaxError.Offset,
			),
		)

	case errors.As(err, &typeError):

		if typeError.Field != "" {
			writeError(
				w,
				http.StatusBadRequest,
				fmt.Sprintf(
					"Поле %q содержит значение недопустимого типа. Проверьте тип данных согласно документации API.",
					typeError.Field,
				),
			)
		} else {
			writeError(
				w,
				http.StatusBadRequest,
				"Тело запроса имеет некорректную структуру. Передайте JSON-объект согласно документации API.",
			)
		}

	default:
		writeError(
			w,
			http.StatusBadRequest,
			"Не удалось обработать тело запроса. Проверьте корректность JSON и типы передаваемых полей.",
		)
	}
}

// invalidIDMessage формирует сообщение
// о некорректном идентификаторе.
func invalidIDMessage(
	entity string,
	value string,
) string {
	return fmt.Sprintf(
		"Указан некорректный идентификатор %s: %q. Идентификатор должен быть положительным целым числом.",
		entity,
		value,
	)
}

func writeStorageError(w http.ResponseWriter, err error) {
	log.Printf("Ошибка хранилища: %v", err)
	writeError(w, http.StatusInternalServerError, "Не удалось выполнить операцию из-за внутренней ошибки сервера. Повторите запрос позже.")
}
