package types

type TodoCreateDTO struct {
	Title string `validate:"required"`
}

type TodoResponse struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
