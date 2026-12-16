package gasto

import (
	"context"
	"errors"
	"gestao-gasto-pessoal/model"

	"gorm.io/gorm"
)

var ErrNaoEncontrado = errors.New("gasto nao encontrado")

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB)*Repository{
	return &Repository{db:db}
}


func (r *Repository) Criar(ctx context.Context, g *model.Gasto) error {
    return r.db.WithContext(ctx).Create(g).Error
}


func (r *Repository) Listar(ctx context.Context) ([]model.Gasto, error) {
    var gastos []model.Gasto
    err := r.db.WithContext(ctx).Find(&gastos).Error
    return gastos, err
}

func (r *Repository) BuscarPorID(ctx context.Context, id uint) (*model.Gasto, error) {
    var g model.Gasto
    err := r.db.WithContext(ctx).First(&g, id).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, ErrNaoEncontrado
    }
    if err != nil {
        return nil, err
    }
    return &g, nil
}