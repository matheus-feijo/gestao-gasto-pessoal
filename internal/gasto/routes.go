package gasto

import "github.com/gorilla/mux"

func RegisterRoutes(r *mux.Router, h *Handler) {
	r.HandleFunc("/gastos", h.Criar).Methods("POST")
	r.HandleFunc("/gastos", h.Listar).Methods("GET")
}