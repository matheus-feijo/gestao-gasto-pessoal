package web

import (
	"gorm.io/gorm"
)

type GastoHandler struct{
	db *gorm.DB
}


//gasto handler é com ponteiro porque senao cada gastoHandler seria uma nova copia da mesma coisa
func NewGastoHandler(db *gorm.DB) *GastoHandler{
 return &GastoHandler{db:db}

}

