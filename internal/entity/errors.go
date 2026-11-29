package entity

import "errors"

var (
	ErrInvalidEmail       = errors.New("invalid email")
	ErrEmailAlreadyExists = errors.New("email already exists")

	ErrInvalidRole  = errors.New("invalid role")
	ErrUserNotFound = errors.New("user not found")

	ErrInvalidTicketTitle  = errors.New("invalid ticket title")
	ErrInvalidTicketBody   = errors.New("invalid ticket body")
	ErrInvalidTicketStatus = errors.New("invalid ticket status")

	ErrInvalidTicketEventTicketID = errors.New("invalid ticket event ticket id")
	ErrInvalidTicketEventUserID   = errors.New("invalid ticket event user id")
	ErrInvalidTicketEventAction   = errors.New("invalid ticket event action")
)
