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

var (
	//go:embed sql/projects/create_one.sql
	createOneProjectSQL string

	//go:embed sql/projects/find_many.sql
	findManyProjectsSQL string

	//go:embed sql/projects/find_one.sql
	findOneProjectSQL string

	//go:embed sql/projects/delete_one.sql
	deleteOneProjectSQL string

	//go:embed sql/projects/update_one.sql
	updateOneProjectSQL string

	ErrProjectNotFound = errors.New("project not found")
)

type (
	ProjectModel struct {
		ID        uuid.UUID
		CreatedAt time.Time
		UpdatedAt time.Time
		Title     string
	}

	Projects interface {
		CreateOne(ctx context.Context, m *ProjectModel) error
		FindOne(ctx context.Context, id uuid.UUID) (*ProjectModel, error)
		FindMany(ctx context.Context) ([]*ProjectModel, error)
		DeleteOne(ctx context.Context, id uuid.UUID) error
		UpdateOne(ctx context.Context, m *ProjectModel) error
	}

	ProjectsImpl struct {
		DB *sql.DB
	}
)

func (p *ProjectsImpl) CreateOne(ctx context.Context, m *ProjectModel) error {
	m.ID = uuid.New()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()

	args := []interface{}{
		m.ID.String(),
		m.CreatedAt,
		m.UpdatedAt,
		m.Title,
	}

	if _, err := p.DB.ExecContext(ctx, createOneProjectSQL, args...); err != nil {
		return fmt.Errorf("create project query error: %w", err)
	}

	return nil
}

func (p *ProjectsImpl) FindOne(ctx context.Context, id uuid.UUID) (*ProjectModel, error) {
	var m ProjectModel

	args := []interface{}{
		&m.ID,
		&m.Title,
		&m.CreatedAt,
		&m.UpdatedAt,
	}

	if err := p.DB.QueryRowContext(ctx, findOneProjectSQL, id).Scan(args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}

		return nil, fmt.Errorf("find project query error: %w", err)
	}

	return &m, nil
}

func (p *ProjectsImpl) FindMany(ctx context.Context) (res []*ProjectModel, err error) {
	rows, err := p.DB.QueryContext(ctx, findManyProjectsSQL)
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
			&m.ID,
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

func (p *ProjectsImpl) DeleteOne(ctx context.Context, id uuid.UUID) error {
	res, err := p.DB.ExecContext(ctx, deleteOneProjectSQL, id)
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

func (p *ProjectsImpl) UpdateOne(ctx context.Context, m *ProjectModel) error {
	args := []interface{}{
		m.ID.String(),
		m.Title,
	}

	res, err := p.DB.ExecContext(ctx, updateOneProjectSQL, args...)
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
