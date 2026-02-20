package shared

import (
	"errors"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrCustomDuplicateEntry      = errors.New("duplicate entry")
	ErrCustomForeignKeyViolation = errors.New("foreign key violation")
	ErrCustomInvalidSyntax       = errors.New("invalid syntax")
	ErrCustomPolicyViolation     = errors.New("policy violation")
	// Add other custom errors types that are not GORM and MySQL errors
)

const (
	ErrDefault = iota
	ErrRecordNotFound
	ErrForeignKeyViolation
	ErrDuplicateEntry
	ErrInvalidOrderColumn
	ErrUnknownColumn
	ErrInvalidSyntax
	ErrForbidden
	ErrPolicyViolation
	// ... Add more error types here
)

const (
	HookErrorPrefix = "hook:"
)

type DBError struct {
	Type int   // Custom error type e.g 0 = ErrDefault, 1 = ErrRecordNotFound ...
	Err  error // Original Error from the driver
}

// Unwrap allows errors to expose their underlying cause
func (e *DBError) Unwrap() error {
	return e.Err
}

func ParseDBError(err error) *DBError {
	if err == nil {
		return nil
	}

	// Check if it's a MySQL error
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		// Handle MySQL-specific error codes
		switch mysqlErr.Number {
		case 1062:
			return &DBError{Type: ErrDuplicateEntry, Err: err}
		case 1451, 1452:
			return &DBError{Type: ErrForeignKeyViolation, Err: err}
		case 1054:
			return &DBError{Type: ErrUnknownColumn, Err: err}
		case 1064:
			return &DBError{Type: ErrInvalidSyntax, Err: err}
		case 1525:
			return &DBError{Type: ErrInvalidSyntax, Err: err}
		default:
			return &DBError{Type: ErrDefault, Err: err}
		}
	} else {
		// Handle GORM and custom errors
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return &DBError{Type: ErrRecordNotFound, Err: err}
		case errors.Is(err, ErrCustomDuplicateEntry):
			return &DBError{Type: ErrDuplicateEntry, Err: err}
		case errors.Is(err, ErrCustomForeignKeyViolation):
			return &DBError{Type: ErrForeignKeyViolation, Err: err}
		case errors.Is(err, ErrCustomPolicyViolation):
			return &DBError{Type: ErrPolicyViolation, Err: err}
		default:
			return &DBError{Type: ErrDefault, Err: err}
		}
	}
}
