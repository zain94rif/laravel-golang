package services

import (
	"context"
	"encoding/json"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

type AuditEvent struct {
	ActorID    *int64
	Action     string
	Entity     string
	EntityID   *int64
	Properties map[string]any
	RequestID  string
	IP         string
}

func (s *Services) WriteAudit(ctx context.Context, event AuditEvent) error {
	props, err := json.Marshal(event.Properties)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	_, err = db.Exec(ctx,
		"insert into audit_events (actor_id, action, entity, entity_id, properties, request_id, ip, created_at, updated_at) values (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		event.ActorID, event.Action, event.Entity, event.EntityID, string(props), nullIfEmpty(event.RequestID), nullIfEmpty(event.IP), now, now,
	)
	return err
}

func nullIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}
