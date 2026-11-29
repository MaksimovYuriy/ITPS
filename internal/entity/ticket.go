package entity

import (
	"strings"
	"time"
)

type Ticket struct {
	id         int64
	title      string
	body       string
	status     string
	created_at time.Time
	updated_at time.Time

	assignee_id int64
	created_by  int64
}

func (t *Ticket) Validate() error {
	t.normalize()

	if t.title == "" {
		return ErrInvalidTicketTitle
	}
	if t.body == "" {
		return ErrInvalidTicketBody
	}
	if t.status == "" {
		return ErrInvalidTicketStatus
	}
	return nil
}

func (t *Ticket) normalize() {
	t.title = strings.TrimSpace(t.title)
	t.body = strings.TrimSpace(t.body)
	t.status = strings.TrimSpace(t.status)
}
