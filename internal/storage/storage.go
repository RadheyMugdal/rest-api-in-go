package storage

import "github.com/radheymugdal/rest-api-in-go/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
	GetAllStudents() ([]types.Student, error)
	UpdateStudent(id int64, student types.UpdateStudent) (types.Student, error)
	DeleteStudent(id int64) (error error)
}
