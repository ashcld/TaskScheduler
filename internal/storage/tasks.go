package storage

import (
	"database/sql"
	"fmt"

	"github.com/ashcld/FinalProject.git/internal/models"
)

func (s *Store) AddTask(task *models.Task) (int64, error) {
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)`

	res, err := s.db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err != nil {
		return 0, fmt.Errorf("failed to insert task: %w", err)
	}
	if id, err = res.LastInsertId(); err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return id, nil
}

func (s *Store) GetTasks(limit int) ([]*models.Task, error) {
	tasks := []*models.Task{}

	query := `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT :limit`

	rows, err := s.db.Query(query, sql.Named("limit", limit))
	if err != nil {
		return nil, fmt.Errorf("failed to execute select query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var task models.Task

		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return tasks, nil
}

func (s *Store) GetTask(id string) (*models.Task, error) {
	var task models.Task

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = :id`

	row := s.db.QueryRow(query, sql.Named("id", id))
	if err := row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
		return nil, fmt.Errorf("failed to scan task row: %w", err)
	}

	return &task, nil
}

func (s *Store) UpdateTask(task *models.Task) error {
	query := `UPDATE scheduler
		SET	date = :date, 
		title = :title, 
		comment = :comment, 
		repeat = :repeat 
		WHERE id = :id`

	res, err := s.db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID))

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}

func (s *Store) UpdateDate(task *models.Task) error {
	query := `UPDATE scheduler SET	date = :date WHERE id = :id`

	res, err := s.db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("id", task.ID))

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}

func (s *Store) DeleteTask(id string) error {
	res, err := s.db.Exec("DELETE from scheduler WHERE id = :id", sql.Named("id", id))
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("task with id %s not found", id)
	}

	return nil
}

func (s *Store) GetTasksByDate(date string, limit int) ([]*models.Task, error) {
	tasks := []*models.Task{}

	query := `SELECT id, date, title, comment, repeat 
	  FROM scheduler 
	  WHERE date = :date 
	 	LIMIT :limit`

	rows, err := s.db.Query(query,
		sql.Named("date", date),
		sql.Named("limit", limit))
	if err != nil {
		return nil, fmt.Errorf("failed to execute date query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return tasks, nil
}

func (s *Store) SearchTasks(search string, limit int) ([]*models.Task, error) {
	tasks := []*models.Task{}
	str := "%" + search + "%"

	query := `SELECT id, date, title, comment, repeat 
	  FROM scheduler 
	  WHERE title LIKE :search OR comment LIKE :search 
	  ORDER BY date ASC LIMIT :limit`

	rows, err := s.db.Query(query,
		sql.Named("search", str),
		sql.Named("limit", limit))
	if err != nil {
		return nil, fmt.Errorf("failed to execute search query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return tasks, nil
}
