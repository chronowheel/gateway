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
	ScheduleKind string

	HeartbeatModel struct {
		Id             uuid.UUID
		CreatedAt      time.Time
		UpdatedAt      time.Time
		ProjectId      uuid.UUID
		Title          string
		IsPaused       bool
		ScheduleFormat ScheduleKind
		ScheduleValue  string
	}

	Heartbeats struct {
		DB *sql.DB
	}
)

var (
	//go:embed sql/heartbeats/create_one.sql
	createOneHeartbeatSql string

	//go:embed sql/heartbeats/delete_one.sql
	deleteOneHeartbeatSql string

	//go:embed sql/heartbeats/find_one.sql
	findOneHeartbeatSql string

	//go:embed sql/heartbeats/find_many.sql
	findManyHeartbeatsSql string

	ErrHeartbeatNotFound = errors.New("heartbeat not found")
)

func (c *Heartbeats) CreateOne(ctx context.Context, m *HeartbeatModel) (*HeartbeatModel, error) {
	m.Id = uuid.New()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()

	args := []interface{}{
		m.Id.String(),
		m.CreatedAt,
		m.UpdatedAt,
		m.ProjectId,
		m.Title,
		m.IsPaused,
		m.ScheduleFormat,
		m.ScheduleValue,
	}

	if _, err := c.DB.ExecContext(ctx, createOneHeartbeatSql, args...); err != nil {
		return nil, fmt.Errorf("create heartbeat query error: %w", err)
	}

	return m, nil
}

func (c *Heartbeats) DeleteOne(ctx context.Context, id uuid.UUID) error {
	res, err := c.DB.ExecContext(ctx, deleteOneHeartbeatSql, id)
	if err != nil {
		return fmt.Errorf("delete heartbeat query error: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected error: %w", err)
	}

	if affected == 0 {
		return ErrHeartbeatNotFound
	}

	return nil
}

func (c *Heartbeats) FindOne(ctx context.Context, id uuid.UUID) (*HeartbeatModel, error) {
	row := c.DB.QueryRowContext(ctx, findOneHeartbeatSql, id)

	var m HeartbeatModel

	args := []interface{}{
		&m.Id,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.ProjectId,
		&m.Title,
		&m.IsPaused,
		&m.ScheduleFormat,
		&m.ScheduleValue,
	}

	if err := row.Scan(args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrHeartbeatNotFound
		}

		return nil, fmt.Errorf("find heartbeat scan error: %w", err)
	}

	return &m, nil
}

func (c *Heartbeats) FindMany(ctx context.Context) (models []HeartbeatModel, err error) {
	rows, err := c.DB.QueryContext(ctx, findManyHeartbeatsSql)
	if err != nil {
		return nil, fmt.Errorf("find heartbeats query error: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	for rows.Next() {
		var m HeartbeatModel

		args := []interface{}{
			&m.Id,
			&m.CreatedAt,
			&m.UpdatedAt,
			&m.ProjectId,
			&m.Title,
			&m.IsPaused,
			&m.ScheduleFormat,
			&m.ScheduleValue,
		}

		if err := rows.Scan(args...); err != nil {
			return nil, fmt.Errorf("find heartbeats scan error: %w", err)
		}

		models = append(models, m)
	}

	return models, nil
}
