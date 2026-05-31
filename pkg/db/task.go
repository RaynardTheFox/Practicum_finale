package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"
)

const dateLayout = "20060102"
const searchDateLayout = "02.01.2006"

// Task описывает задачу планировщика.
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask добавляет задачу в таблицу scheduler и возвращает id новой записи.
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetTask возвращает задачу по идентификатору.
func GetTask(id string) (*Task, error) {
	if id == "" {
		return nil, fmt.Errorf("Не указан идентификатор")
	}

	var taskID int64
	task := &Task{}
	err := DB.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		id,
	).Scan(&taskID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Задача не найдена")
		}
		return nil, err
	}

	task.ID = strconv.FormatInt(taskID, 10)
	return task, nil
}

// UpdateTask обновляет задачу в таблице scheduler.
func UpdateTask(task *Task) error {
	res, err := DB.Exec(
		`UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// DeleteTask удаляет задачу из таблицы scheduler.
func DeleteTask(id string) error {
	if id == "" {
		return fmt.Errorf("Не указан идентификатор")
	}

	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// UpdateDate обновляет дату задачи.
func UpdateDate(date, id string) error {
	res, err := DB.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, date, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// Tasks возвращает список задач, отсортированный по дате.
func Tasks(limit int, search string) ([]*Task, error) {
	tasks := make([]*Task, 0)

	var (
		rows *sql.Rows
		err  error
	)

	switch {
	case search == "":
		rows, err = DB.Query(
			`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`,
			limit,
		)
	default:
		if t, parseErr := time.Parse(searchDateLayout, search); parseErr == nil {
			date := t.Format(dateLayout)
			rows, err = DB.Query(
				`SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?`,
				date, limit,
			)
		} else {
			pattern := "%" + search + "%"
			rows, err = DB.Query(
				`SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`,
				pattern, pattern, limit,
			)
		}
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		task := &Task{}
		if err = rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}