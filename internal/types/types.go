package types

type CreateStudentBody struct {
	Id int64
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required"`
	Age   int  `json:"age" validate:"required"`
}


type Student struct {
	Id int64 `json:"id"`
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required"`
	Age   int  `json:"age" validate:"required"`
}