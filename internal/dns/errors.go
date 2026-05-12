package dns

import "errors"

var (
	ErrInvalidIp     = errors.New("invalid dns server ip")
	ErrAlreadyExists = errors.New("dns server already exists")
	ErrNotFound      = errors.New("dns server not found")
)
