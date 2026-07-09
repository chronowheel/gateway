package service

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
)

var (
	//go:embed sql/heartbeats/create_one.sql
	createOneHeartbeatSQL string

	//go:embed sql/heartbeats/delete_one.sql
	deleteOneHeartbeatSQL string

	//go:embed sql/heartbeats/find_one.sql
	findOneHeartbeatSQL string

	//go:embed sql/heartbeats/find_many.sql
	findManyHeartbeatsSQL string

	ErrHeartbeatNotFound = errors.New("heartbeat not found")
)

type (
	ScheduleKind string

	HeartbeatModel struct {
		ID             uuid.UUID
		CreatedAt      time.Time
		UpdatedAt      time.Time
		ProjectID      uuid.UUID
		Title          string
		IsPaused       bool
		ScheduleFormat ScheduleKind
		ScheduleValue  string
	}

	PingPayload struct {
		HeartbeatID uuid.UUID `json:"heartbeat_id"`
		Timestamp   time.Time `json:"timestamp"`
	}

	Heartbeats interface {
		CreateOne(ctx context.Context, m *HeartbeatModel) (*HeartbeatModel, error)
		DeleteOne(ctx context.Context, id uuid.UUID) error
		FindOne(ctx context.Context, id uuid.UUID) (*HeartbeatModel, error)
		FindMany(ctx context.Context) (models []HeartbeatModel, err error)
		Push(ctx context.Context, id uuid.UUID) error
	}

	HeartbeatsImpl struct {
		DB        *sql.DB
		JetStream jetstream.JetStream
	}
)

func (c *HeartbeatsImpl) CreateOne(ctx context.Context, m *HeartbeatModel) (*HeartbeatModel, error) {
	m.ID = uuid.New()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()

	args := []interface{}{
		m.ID.String(),
		m.CreatedAt,
		m.UpdatedAt,
		m.ProjectID,
		m.Title,
		m.IsPaused,
		m.ScheduleFormat,
		m.ScheduleValue,
	}

	if _, err := c.DB.ExecContext(ctx, createOneHeartbeatSQL, args...); err != nil {
		return nil, fmt.Errorf("create heartbeat query error: %w", err)
	}

	return m, nil
}

func (c *HeartbeatsImpl) DeleteOne(ctx context.Context, id uuid.UUID) error {
	res, err := c.DB.ExecContext(ctx, deleteOneHeartbeatSQL, id)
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

func (c *HeartbeatsImpl) FindOne(ctx context.Context, id uuid.UUID) (*HeartbeatModel, error) {
	row := c.DB.QueryRowContext(ctx, findOneHeartbeatSQL, id)

	var m HeartbeatModel

	args := []interface{}{
		&m.ID,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.ProjectID,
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

func (c *HeartbeatsImpl) FindMany(ctx context.Context) (models []HeartbeatModel, err error) {
	rows, err := c.DB.QueryContext(ctx, findManyHeartbeatsSQL)
	if err != nil {
		return nil, fmt.Errorf("find heartbeats query error: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	for rows.Next() {
		var m HeartbeatModel

		args := []interface{}{
			&m.ID,
			&m.CreatedAt,
			&m.UpdatedAt,
			&m.ProjectID,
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

func (c *HeartbeatsImpl) Push(ctx context.Context, id uuid.UUID) error {
	payload := PingPayload{
		HeartbeatID: id,
		Timestamp:   time.Now(),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal ping payload: %w", err)
	}

	subject := fmt.Sprintf("heartbeats.ping.%s", id.String())

	_, err = c.JetStream.Publish(ctx, subject, data)
	if err != nil {
		return fmt.Errorf("failed to publish ping to JetStream: %w", err)
	}

	return nil
}
