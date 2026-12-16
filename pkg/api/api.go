// Package api содержит обработчики API-запросов.
package api

import "net/http"

// dateFormat — формат даты, в котором даты хранятся в БД и передаются в API.
const dateFormat = "20060102"

// Init регистрирует обработчики API.
func Init(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/nextdate", nextDateHandler)
}
