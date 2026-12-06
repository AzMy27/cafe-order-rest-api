package model

import "errors"

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrInvalidCredential = errors.New("invalid email or password")
	ErrUnauthorized = errors.New("invalid access token")
	ErrForbidden = errors.New("you're not authorized to perform this action")
	ErrNotFound = errors.New("data not found")
)