// Package service implements the business rules.
package service

import (
	"errors"
	"strconv"
)

// Error kinds.
var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
	ErrValidation = errors.New("validation")
)

// Error is a service error of a given kind with a user-facing message.
type Error struct {
	Kind error
	Msg  string
}

func (err *Error) Error() string { return err.Msg }

// Is reports whether the error matches the given kind.
func (err *Error) Is(target error) bool { return target == err.Kind }

func notFound(msg string) error   { return &Error{Kind: ErrNotFound, Msg: msg} }
func conflict(msg string) error   { return &Error{Kind: ErrConflict, Msg: msg} }
func validation(msg string) error { return &Error{Kind: ErrValidation, Msg: msg} }

func num(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
