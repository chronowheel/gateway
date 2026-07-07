package service

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type (
	ProjectModel struct {
		Id        uuid.UUID
		CreatedAt time.Time
		UpdatedAt time.Time
		Title     string
	}

	Projects struct {
		DB *sql.DB
	}
)

var (
	//go:embed sql/projects/create_one.sql
	createOneProjectSql string

	//go:embed sql/projects/find_many.sql
	findManyProjectsSql string

	//go:embed sql/projects/find_one.sql
	findOneProjectSql string

	//go:embed sql/projects/delete_one.sql
	deleteOneProjectSql string

	//go:embed sql/projects/update_one.sql
	updateOneProjectSql string

	ErrProjectNotFound = errors.New("project not found")
)

func (p *Projects) CreateOne(ctx context.Context, m *ProjectModel) error {
	m.Id = uuid.New()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()

	args := []interface{}{
		m.Id.String(),
		m.CreatedAt,
		m.UpdatedAt,
		m.Title,
	}

	if _, err := p.DB.ExecContext(ctx, createOneProjectSql, args...); err != nil {
		return fmt.Errorf("create project query error: %w", err)
	}

	return nil
}

func (p *Projects) FindOne(ctx context.Context, id uuid.UUID) (*ProjectModel, error) {
	var m ProjectModel

	args := []interface{}{
		&m.Id,
		&m.Title,
		&m.CreatedAt,
		&m.UpdatedAt,
	}

	if err := p.DB.QueryRowContext(ctx, findOneProjectSql, id).Scan(args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}

		return nil, fmt.Errorf("find project query error: %w", err)
	}

	return &m, nil
}

func (p *Projects) FindMany(ctx context.Context) (res []*ProjectModel, err error) {
	rows, err := p.DB.QueryContext(ctx, findManyProjectsSql)
	if err != nil {
		return nil, fmt.Errorf("find projects query error: %w", err)
	}
	defer func() {
		if cErr := rows.Close(); cErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to close cursor: %w", cErr))
		}
	}()

	for rows.Next() {
		var m ProjectModel

		args := []interface{}{
			&m.Id,
			&m.CreatedAt,
			&m.UpdatedAt,
			&m.Title,
		}

		if err := rows.Scan(args...); err != nil {
			return nil, fmt.Errorf("failed to scan rows: %w", err)
		}

		res = append(res, &m)
	}

	return res, nil

}

func (p *Projects) DeleteOne(ctx context.Context, id uuid.UUID) error {
	res, err := p.DB.ExecContext(ctx, deleteOneProjectSql, id)
	if err != nil {
		return fmt.Errorf("delete project query error: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected error: %w", err)
	}

	if affected == 0 {
		return ErrProjectNotFound
	}

	return nil
}

func (p *Projects) UpdateOne(ctx context.Context, m ProjectModel) error {
	args := []interface{}{
		m.Id.String(),
		m.Title,
	}

	res, err := p.DB.ExecContext(ctx, updateOneProjectSql, args...)
	if err != nil {
		return fmt.Errorf("update project query error: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected error: %w", err)
	}

	if affected == 0 {
		return ErrProjectNotFound
	}

	return nil
}
