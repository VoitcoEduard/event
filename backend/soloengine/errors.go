package soloengine

import "errors"

var (
	// ErrInvalidInput indicates malformed or out-of-order client input (HTTP 400).
	ErrInvalidInput = errors.New("invalid input")
	// ErrUnauthorized indicates missing or invalid session token (HTTP 401).
	ErrUnauthorized = errors.New("unauthorized")
	// ErrNotFound indicates unknown or expired session/game ID (HTTP 404).
	ErrNotFound = errors.New("not found")
	// ErrConflict indicates duplicate/already-answered round or finished session (HTTP 409).
	ErrConflict = errors.New("conflict")
	// ErrUnsupported indicates an operation (e.g. hint) not supported by this built-in game (HTTP 400).
	ErrUnsupported = errors.New("unsupported operation")
	// ErrSessionCapacity indicates the in-memory session limit has been reached (HTTP 503).
	ErrSessionCapacity = errors.New("session capacity reached")
)
