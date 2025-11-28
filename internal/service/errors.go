package service

import "errors"

var (
	ErrorNotFound = errors.New("NOT_FOUND")
	ErrorConflict = errors.New("CONFLICT")
	ErrorTimeout  = errors.New("TIMEOUT")
)
