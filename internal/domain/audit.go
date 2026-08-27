package domain

import "time"

type AuditEvent struct {
	ID         ID                `json:"id"`
	EntityType string            `json:"entity_type"`
	EntityID   ID                `json:"entity_id"`
	Actor      string            `json:"actor"`
	Action     string            `json:"action"`
	Details    map[string]string `json:"details,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
}

func NewAudit(id ID, entityType string, entityID ID, actor, action string, details map[string]string, now time.Time) AuditEvent {
	copy := map[string]string{}
	for k, v := range details {
		copy[k] = v
	}
	return AuditEvent{ID: id, EntityType: entityType, EntityID: entityID, Actor: actor, Action: action, Details: copy, CreatedAt: now.UTC()}
}
