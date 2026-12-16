package gasto

import (
	"encoding/json"
	"net/http"

	"gorm.io/gorm"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
    writeJSON(w, status, map[string]string{"error": msg})
}

type Handler struct {
	DB *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler{
	return &Handler{DB: db}
}


func (h *Handler) Criar(w http.ResponseWriter,r *http.Request){
	var req GastoRequest
	if err:= json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w,http.StatusBadRequest,"json invalido")
	}
}

func (h *Handler)Listar(w http.ResponseWriter, r * http.Request){


}


