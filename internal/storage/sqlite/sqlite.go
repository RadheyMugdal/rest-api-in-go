package sqlite

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3" // this is need for just initialization it is used behind the scene
	"github.com/radheymugdal/rest-api-in-go/internal/config"
	"github.com/radheymugdal/rest-api-in-go/internal/types"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		age INTEGER,
		email TEXT
		)`)

	if err != nil {
		return nil, err
	}
	return &Sqlite{
		Db: db,
	}, nil

}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	stmt, err := s.Db.Prepare("INSERT INTO students (name,email,age) VALUES(?,?,?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return lastId, nil
}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id=? LIMIT 1")

	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()
	var student types.Student
	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %d", id)
		}
		return types.Student{}, fmt.Errorf("query error: %w", err)

	}
	return student, nil
}

func (s *Sqlite) GetAllStudents() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students")

	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var students []types.Student
	for rows.Next() {
		var student types.Student
		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil

}

func (s *Sqlite) UpdateStudent(id int64, student types.UpdateStudent) (types.Student, error) {
	query := "UPDATE students SET "

	args := []interface{}{}
	parts := []string{}

	if student.Name != nil {
		parts = append(parts, "name = ?")
		args = append(args, *student.Name)
	}
	if student.Email != nil {
		parts = append(parts, "email = ?")
		args = append(args, *student.Email)
	}
	if student.Age != nil {
		parts = append(parts, "age = ?")
		args = append(args, *student.Age)
	}
	// No data to update
	if len(parts) == 0 {
		return types.Student{}, fmt.Errorf("no feilds provided to update")
	}
	query += strings.Join(parts, ", ") + " WHERE id=?"
	args = append(args, id)
	_, err := s.Db.Exec(query, args...)
	if err != nil {
		return types.Student{}, err
	}
	var updated types.Student
	row := s.Db.QueryRow("SELECT id, name, email, age FROM students WHERE id = ?", id)
	err = row.Scan(&updated.Id, &updated.Name, &updated.Email, &updated.Age)
	if err != nil {
		return types.Student{}, err
	}

	return updated, nil
}

func (s *Sqlite) DeleteStudent(id int64) (error error) {
	_, err := s.Db.Exec("DELETE FROM students WHERE id=?", id)
	if err != nil {
		return err
	}

	return nil
}
