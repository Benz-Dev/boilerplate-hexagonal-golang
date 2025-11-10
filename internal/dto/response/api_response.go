package response

// ApiResponse es el wrapper estándar para todas las respuestas de la API
type ApiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorData  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorData contiene información sobre un error
type ErrorData struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
}

// Meta contiene información de paginación
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// NewSuccessResponse crea una respuesta exitosa
func NewSuccessResponse(data interface{}) *ApiResponse {
	return &ApiResponse{
		Success: true,
		Data:    data,
	}
}

// NewSuccessResponseWithMeta crea una respuesta exitosa con metadata de paginación
func NewSuccessResponseWithMeta(data interface{}, meta *Meta) *ApiResponse {
	return &ApiResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
}

// NewErrorResponse crea una respuesta de error
func NewErrorResponse(code, message string, details ...string) *ApiResponse {
	return &ApiResponse{
		Success: false,
		Error: &ErrorData{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}

// NewMeta crea una nueva instancia de Meta con cálculo automático de páginas
func NewMeta(page, perPage int, total int64) *Meta {
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}
}
