package utils

import "math"

const (
	DefaultPage    = 1
	DefaultPerPage = 10
	MaxPerPage     = 100
)

// PaginationParams contiene los parámetros de paginación
type PaginationParams struct {
	Page    int
	PerPage int
}

// NewPaginationParams crea nuevos parámetros de paginación con valores por defecto
func NewPaginationParams(page, perPage int) *PaginationParams {
	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	return &PaginationParams{
		Page:    page,
		PerPage: perPage,
	}
}

// GetOffset calcula el offset para la consulta SQL
func (p *PaginationParams) GetOffset() int {
	return (p.Page - 1) * p.PerPage
}

// GetLimit retorna el límite de registros
func (p *PaginationParams) GetLimit() int {
	return p.PerPage
}

// CalculateTotalPages calcula el número total de páginas
func CalculateTotalPages(total int64, perPage int) int {
	if perPage == 0 {
		return 0
	}
	return int(math.Ceil(float64(total) / float64(perPage)))
}
