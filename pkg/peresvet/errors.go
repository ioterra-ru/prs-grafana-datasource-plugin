package peresvet

import "errors"

var (
	// ErrNoTag — в запросе истории нет ни одного идентификатора тега.
	ErrNoTag      = errors.New("выберите тег")
	errBadStatus  = errors.New("платформа вернула ошибку")
	errBadPayload = errors.New("платформа вернула не JSON")
)
