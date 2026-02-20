package shared

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var (
	// Valid charaters: A-z, a-z, 0-9, spaces, apostrophes (') and hyphens (-)
	nameRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9\s\'\-]*[A-Za-z0-9]$`)
	// Ensure at least one alphabet is present
	alphaRegex = regexp.MustCompile(`[A-Za-z]`)
)

// Return a  CustomName based on the regex defined
func ValidateCustomName(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	if !nameRegex.MatchString(name) {
		return false
	}
	return alphaRegex.MatchString(name)
}
