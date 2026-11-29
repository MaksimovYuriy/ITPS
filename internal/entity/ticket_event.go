package entity

import (
	"strings"
	"time"
)

type TicketEvent struct {
	id         int64
	ticket_id  int64
	user_id    int64
	action     string
	success    bool
	created_at time.Time
}

func (e *TicketEvent) Validate() error {
	e.normalize()

	if e.ticket_id <= 0 {
		return ErrInvalidTicketEventTicketID
	}
	if e.user_id <= 0 {
		return ErrInvalidTicketEventUserID
	}
	if e.action == "" {
		return ErrInvalidTicketEventAction
	}
	return nil
}

func (e *TicketEvent) normalize() {
	e.action = strings.TrimSpace(e.action)
}
