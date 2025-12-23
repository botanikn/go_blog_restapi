package services

import "errors"

var (
	ErrorPermissionDenied = errors.New("permission denied")
	InternalError         = errors.New("internal server error")
)
