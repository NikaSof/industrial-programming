package handlers

type ErrorResponse struct {
	Error string `json:"error" example:"not_found"`
}

// NoteCreate содержит только поля, которые клиент может задать при создании.
type NoteCreate struct {
	Title   string `json:"title" binding:"required" minLength:"1" example:"Первая заметка"`
	Content string `json:"content" example:"Это тест Swagger UI"`
}

// NoteUpdate меняет переданные строки. null означает отсутствие изменения.
type NoteUpdate struct {
	Title   *string `json:"title,omitempty" minLength:"1" example:"Обновлённая заметка"`
	Content *string `json:"content,omitempty" example:"Новый текст"`
}
