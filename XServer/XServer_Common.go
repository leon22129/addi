package XServer

import (
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

const (
	SearchPrefix  = "search."
	OrderByPrefix = "orderby."
	SearchLimit   = "limit"
	SearchPage    = "page"
)

var SearchOperators = map[string]string{
	"equals":      "=",
	"notequals":   "!=",
	"contains":    "LIKE",
	"notcontains": "NOT LIKE",
	"startswith":  "LIKE",
	"endswith":    "LIKE",
	"gt":          ">",
	"gte":         ">=",
	"lt":          "<",
	"lte":         "<=",
	"in":          "IN",
}

var (
	ErrInvalidParameterFormat = errors.New("invalid parameter format")
	ErrColumnNotAllowed       = errors.New("column not allowed")
	ErrInvalidOperator        = errors.New("invalid or unsupported operator")
	ErrInvalidValue           = errors.New("invalid parameter value")
	ErrInvalidSortDirection   = errors.New("invalid sort direction")
)

var (
	// Allowed characters are: A-Z, a-z, 0-9, spaces, apostrophes (') and hyphens (-).
	// The name must begin and end with an alphanumeric character.
	nameRegex               = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9\s\'\-]*[A-Za-z0-9]$`)
	profileIDRegex          = regexp.MustCompile(`^[a-zA-Z0-9_ -]*$`)
	refreshTableNameIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_ -]*$`)
)

// SearchParserConfig defines the rules for parsing search parameters.
type SearchParserConfig struct {
	AllowedSearchCols []string
	AllowedOrderCols  []string
	OrderByDefault    string
	MaxLimit          int64
	DefaultLimit      int64

	SearchColumnValidators map[string]string
	Validate               *validator.Validate
}

// SearchParser holds the configuration and applies parsing logic.
type SearchParser struct {
	config        SearchParserConfig
	WhereClause   []map[string]interface{}
	OrderByClause string
	Limit         int64
	Page          int64
	Offset        int64
}

type WebErrorResponse struct {
	Error   string           `json:"error"`
	Message string           `json:"message"`
	Details []WebErrorDetail `json:"details"`
}

type WebErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type WebListResponse struct {
	Data  interface{} `json:"data"`
	Total int64       `json:"total"`
	Limit int64       `json:"limit"`
	Page  int64       `json:"page"`
}

type WebFieldValidationError struct {
	Field   string
	Message string
}

type WebFieldValidationErrors struct {
	Details []WebErrorDetail
}

func (e *WebFieldValidationErrors) Error() string {
	var messages []string
	for _, err := range e.Details {
		messages = append(messages, err.Message)
	}
	return strings.Join(messages, "; ")
}

type WebMalformedRequestError struct {
	Message string
}

func (e *WebMalformedRequestError) Error() string {
	return e.Message
}

func NewWebErrorResponse(error string, message string, details []WebErrorDetail) WebErrorResponse {
	if details == nil {
		details = make([]WebErrorDetail, 0)
	}
	return WebErrorResponse{
		Error:   error,
		Message: message,
		Details: details,
	}
}

// NewSearchParser creates a new SearchParser with the given configuration.
func NewSearchParser(config SearchParserConfig) *SearchParser {
	limit := int64(10)
	if config.DefaultLimit > 0 {
		limit = config.DefaultLimit
	}
	return &SearchParser{
		config:        config,
		WhereClause:   make([]map[string]interface{}, 0),
		OrderByClause: "",
		Limit:         limit,
		Page:          1,
		Offset:        0,
	}
}

func isColAllowed(column string, allowedList []string) bool {
	if allowedList == nil {
		return false
	}
	return slices.Contains(allowedList, column)
}

func (p *SearchParser) Parse(queryParams url.Values) error {
	// Track if orderby parameter was provided by the http client
	hasOrderByParam := false

	for key, values := range queryParams {
		value := strings.TrimSpace(values[0])

		if strings.HasPrefix(key, SearchPrefix) {
			parts := strings.Split(strings.TrimPrefix(key, SearchPrefix), ".")
			partsLength := len(parts)

			if partsLength < 2 {
				return fmt.Errorf("%w: invalid search format for field '%s', expected 'search.field.operator'", ErrInvalidParameterFormat, key)
			}

			col := strings.Join(parts[:partsLength-1], ".")
			condition := strings.ToLower(parts[partsLength-1])

			// Check if column is allowed for search
			if !isColAllowed(col, p.config.AllowedSearchCols) {
				return fmt.Errorf("%w: search on field '%s' is not permitted", ErrColumnNotAllowed, col)
			}

			// Validating based on column validation tag
			if tag, ok := p.config.SearchColumnValidators[col]; ok && p.config.Validate != nil {
				if err := p.config.Validate.Var(value, tag); err != nil {
					return fmt.Errorf("invalid %s format for %s parameter", tag, col)
				}
			}

			// Build the WHERE clause
			if err := p.buildWhereClause(col, condition, value); err != nil {
				return fmt.Errorf("failed processing search field '%s': %w", key, err)
			}
		}

		if strings.HasPrefix(key, OrderByPrefix) {
			hasOrderByParam = true

			parts := strings.SplitN(strings.TrimPrefix(key, OrderByPrefix), ".", 2)
			if len(parts) != 2 {
				return fmt.Errorf("%w: invalid order format for field '%s', expected 'orderby.field.direction'", ErrInvalidParameterFormat, key)
			}

			col := parts[0]
			direction := strings.ToLower(parts[1])

			// Check if column is allowed for ordering
			if !isColAllowed(col, p.config.AllowedOrderCols) {
				return fmt.Errorf("%w: order by field '%s' is not permitted", ErrColumnNotAllowed, col)
			}

			// Build the ORDER BY clause
			if err := p.buildOrderClause(col, direction, value); err != nil {
				return fmt.Errorf("failed processing order field '%s': %w", key, err)
			}
		}

		if key == SearchLimit {
			limit, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return fmt.Errorf("%w: limit must be a valid number, got '%s'", ErrInvalidValue, value)
			}

			if limit <= 0 {
				return fmt.Errorf("%w: limit must be greater than zero, got '%d'", ErrInvalidValue, limit)
			}

			if p.config.MaxLimit > 0 && limit > p.config.MaxLimit {
				return fmt.Errorf("%w: limit exceeds maximum allowed value of %d, got '%d'", ErrInvalidValue, p.config.MaxLimit, limit)
			}

			p.Limit = limit
		}

		if key == SearchPage {
			page, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return fmt.Errorf("%w: page must be a valid number, got '%s'", ErrInvalidValue, value)
			}

			if page < 1 {
				return fmt.Errorf("%w: page must be at least 1, got '%d'", ErrInvalidValue, page)
			}

			p.Page = page
		}
	} // end of loop

	// Calculate offset based on page number and limit
	// Page 1 = offset 0, Page 2 = offset 'limit', etc.
	p.Offset = (p.Page - 1) * p.Limit

	// If no orderby parameters were provided on the http requesta and we have a default set by the calling handler,
	// USE IT!
	if !hasOrderByParam && p.config.OrderByDefault != "" {
		p.OrderByClause = p.config.OrderByDefault
	}

	return nil
}

// buildWhereClause constructs the SQL fragment and values for a WHERE condition.
func (p *SearchParser) buildWhereClause(col, operator, value string) error {

	if suffix, exists := SearchOperators[operator]; exists {

		//Validating datetime fields sucj ad : created_at & updated_at
		if (col == "created_at" || col == "updated_at") && value != "" {
			if !isValidDateTime(value) {
				return fmt.Errorf("%w: field '%s' must be a valid RFC3339 datetime or Unix timestamp, got '%s'", ErrInvalidValue, col, value)
			}
		}
		// Check if value is empty and overwrite operator and suffix to equal / not equal
		// This is to prevent pulling all records for LIKE / NOT LIKE empty values
		if value == "" && operator == "contains" {
			operator = "equals"
			suffix = "="
		}

		if value == "" && operator == "notcontains" {
			operator = "notequals"
			suffix = "!="
		}

		switch operator {
		case "equals", "notequals", "gt", "gte", "lt", "lte":
			// Creates a map["column > ?"]{value} || map["column >= ?"]{value} || map["column < ?"]{value} || map["column <= ?"]{value}
			p.WhereClause = append(p.WhereClause, map[string]interface{}{
				col + " " + suffix + " ?": value,
			})
		case "contains", "notcontains":
			// Creates a map["column LIKE ?"]{%value%} || map["column NOT LIKE ?"]{%value%}
			p.WhereClause = append(p.WhereClause, map[string]interface{}{
				col + " " + suffix + " ?": "%" + value + "%",
			})
		case "startswith":
			// Creates a map["column LIKE ?"]{"value%"}
			p.WhereClause = append(p.WhereClause, map[string]interface{}{
				col + " " + suffix + " ?": value + "%",
			})
		case "endswith":
			// Creates a map["column LIKE ?"]{"%value"}
			p.WhereClause = append(p.WhereClause, map[string]interface{}{
				col + " " + suffix + " ?": "%" + value,
			})
		case "in":
			values := strings.Split(value, ",")

			// Trim whitespace from each value
			var trimmedValues []string
			for _, v := range values {
				trimmed := strings.TrimSpace(v)
				if trimmed != "" { // Skip empty values
					trimmedValues = append(trimmedValues, trimmed)
				}
			}

			// Only add the clause if we have values
			if len(trimmedValues) > 0 {
				p.WhereClause = append(p.WhereClause, map[string]interface{}{
					col + " IN ?": trimmedValues,
				})
			}
		// Add support for other operators as needed

		default:
			return fmt.Errorf("%w: operator '%s' is not supported", ErrInvalidOperator, operator)
		}

	} else {
		return fmt.Errorf("%w: operator '%s' is not supported", ErrInvalidOperator, operator)
	}

	return nil
}

func (p *SearchParser) buildOrderClause(col, direction, value string) error {
	direction = strings.ToLower(direction)

	// Validate direction
	if direction != "asc" && direction != "desc" {
		return fmt.Errorf("%w: direction must be 'asc' or 'desc', got '%s'", ErrInvalidSortDirection, direction)
	}

	// Validate value parameter (true/false)
	var boolValue bool
	value = strings.ToLower(value)

	if value == "true" {
		boolValue = true
	} else if value == "false" {
		boolValue = false
	} else {
		return fmt.Errorf("%w: value must be 'true' or 'false', got '%s'", ErrInvalidValue, value)
	}

	var orderDirection string
	// XOR logic: If exactly one of these is true, use DESC
	if (direction == "desc" && boolValue) || (direction == "asc" && !boolValue) {
		orderDirection = "DESC"
	} else {
		orderDirection = "ASC"
	}

	if p.OrderByClause == "" {
		p.OrderByClause = fmt.Sprintf("%s %s", col, orderDirection)
	} else {
		p.OrderByClause = fmt.Sprintf("%s, %s %s", p.OrderByClause, col, orderDirection)
	}

	return nil
}

// WebBindJSONRequest binds the JSON request body to the provided struct and validates it.
//
// Description:
// This function reads the JSON request body from the provided HTTP request, decodes it into the specified destination struct (`dst`),
// and validates the struct using the `validator` package. It handles various types of errors, including malformed JSON, unknown fields,
// and field validation errors. If validation fails, it returns detailed error information.
//
// Parameters:
//   - r: *http.Request - The HTTP request containing the JSON body to be processed.
//   - dst: interface{} - A pointer to the struct where the JSON data will be unmarshaled and validated.
//
// Returns:
//   - error: An error object if the JSON is malformed, contains unknown fields, or fails validation.
//     Possible error types include:
//   - WebMalformedRequestError: Indicates issues with the JSON structure or content.
//   - WebFieldValidationErrors: Contains details about specific field validation errors.
//   - Any other error encountered during decoding or validation.
func (s *TranslationServer) WebBindJSONRequest(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError
		var invalidUnmarshalError *json.InvalidUnmarshalError

		switch {
		case errors.As(err, &syntaxError):
			return &WebMalformedRequestError{
				Message: fmt.Sprintf("body contains badly-formed JSON (at character %d)", syntaxError.Offset),
			}
		case errors.Is(err, io.ErrUnexpectedEOF):
			return &WebMalformedRequestError{
				Message: "body contains badly-formed JSON",
			}
		case errors.Is(err, io.EOF):
			return &WebMalformedRequestError{
				Message: "body must not be empty",
			}
		case errors.As(err, &invalidUnmarshalError):
			return &WebMalformedRequestError{
				Message: "body contains invalid JSON value",
			}

		// these are field specific errors that needed to be appended to the WebErrorDetails
		case errors.As(err, &unmarshalTypeError):
			if unmarshalTypeError.Field != "" {
				return &WebFieldValidationErrors{
					Details: []WebErrorDetail{
						{
							Field:   unmarshalTypeError.Field,
							Message: fmt.Sprintf("%s must be of type %s", unmarshalTypeError.Field, unmarshalTypeError.Type),
						},
					},
				}
			}
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			fieldName, _ := strconv.Unquote(strings.TrimPrefix(err.Error(), "json: unknown field "))
			return &WebFieldValidationErrors{
				Details: []WebErrorDetail{
					{
						Field:   fieldName,
						Message: fmt.Sprintf("%s is not a valid field", fieldName),
					},
				},
			}
		default:
			return err
		}
	}

	if err := s.Validate.Struct(dst); err != nil {
		validationErrors := &WebFieldValidationErrors{}
		for _, fieldErr := range err.(validator.ValidationErrors) {
			validationErrors.Details = append(validationErrors.Details, WebErrorDetail{
				Field:   fieldErr.Field(),
				Message: fieldErr.Translate(s.ValidateTrans),
			})
		}
		return validationErrors
	}
	return nil
}

func toJSON(data interface{}) ([]byte, error) {
	js, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return append(js, '\n'), nil
}

func (s *TranslationServer) WebResponseMalformedRequest(writer http.ResponseWriter, message string) {
	response := NewWebErrorResponse(
		"Malformed Request",
		fmt.Sprintf("Unable to process your request due to malformed data: %s", message),
		nil,
	)

	js, err := toJSON(response)
	if err != nil {
		log.Err(err).Msg("failed to marshal JSON response")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusBadRequest)
	writer.Write(js)
}

func (s *TranslationServer) WebResponseValidationError(writer http.ResponseWriter, details []WebErrorDetail) {
	response := NewWebErrorResponse(
		"Validation Failed",
		"The request contains one or more invalid data. Please review the details for specific field validation errors.",
		details,
	)

	js, err := toJSON(response)
	if err != nil {
		log.Err(err).Msg("failed to marshal JSON response")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusBadRequest)
	writer.Write(js)
}

func (s *TranslationServer) WebResponseResourceNotFound(writer http.ResponseWriter) {
	response := NewWebErrorResponse(
		"Resource Not Found",
		"The requested resource does not exist or is not accessible with the provided identifier.",
		nil,
	)

	js, err := toJSON(response)
	if err != nil {
		log.Err(err).Msg("failed to marshal JSON response")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusNotFound)
	writer.Write(js)
}

// WebResponseServerError sends a standardized JSON 500 Internal Server Error response.
// If the message is empty, a default error message is used.
// If the message starts with the shared.HookErrorPrefix, it is removed from the response.
// Parameters:
//
//	writer  - HTTP response writer for sending the response.
//	message - Error message to include in the response.
func (s *TranslationServer) WebResponseServerError(writer http.ResponseWriter, message string) {

	var msg string
	//Checking in case if the message is empty..
	if message == "" {
		msg = "An unexpected error occurred while processing your request."
	} else if strings.HasPrefix(message, shared.HookErrorPrefix) {
		msg = strings.ReplaceAll(message, shared.HookErrorPrefix, "")
	} else {
		msg = fmt.Sprintf("An unexpected error occurred while processing your request: %s", message)
	}

	response := NewWebErrorResponse(
		"Internal Server Error",
		msg,
		nil,
	)

	js, err := toJSON(response)
	if err != nil {
		log.Err(err).Msg("failed to marshal JSON response")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusInternalServerError)
	writer.Write(js)
}

func (s *TranslationServer) WebResponseConflictError(writer http.ResponseWriter, message string) {
	response := NewWebErrorResponse(
		"Conflict Error",
		message,
		nil,
	)

	js, err := toJSON(response)
	if err != nil {
		log.Err(err).Msg("failed to marshal JSON response")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusConflict)
	writer.Write(js)
}

func (s *TranslationServer) WebResponseOK(writer http.ResponseWriter, data interface{}) {
	js, err := toJSON(data)
	if err != nil {
		log.Err(err).Msg("failed to marshal JSON response")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusOK)
	writer.Write(js)
}

func (s *TranslationServer) WebResponseCreated(writer http.ResponseWriter, data interface{}) {
	writer.WriteHeader(http.StatusCreated)

	if data != nil {
		js, err := toJSON(data)
		if err != nil {
			log.Err(err).Msg("failed to marshal JSON response")
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		writer.Write(js)
	}
}

func (s *TranslationServer) WebResponseNoContent(writer http.ResponseWriter) {
	writer.WriteHeader(http.StatusNoContent)
}

// ValidationEntry defines a complete validation entry with tag name, translation, and validation function
type CustomValidation struct {
	Tag         string
	Translation string
	Func        validator.Func
}

// SetupValidations creates a map of validation entries and registers them
func (s *TranslationServer) ValidatorSetup() {
	validations := []CustomValidation{
		{
			Tag:         "max_trimmed",
			Translation: "{0} must have a maximum length of {1} characters",
			Func: func(fl validator.FieldLevel) bool {
				field := fl.Field()
				val := strings.TrimSpace(field.String())
				length := len(val)
				maxLength, err := strconv.Atoi(fl.Param())
				if err != nil {
					return false
				}
				return length <= maxLength
			},
		},
		{
			Tag:         "min_trimmed",
			Translation: "{0} must have a minimum length of {1} characters",
			Func: func(fl validator.FieldLevel) bool {
				field := fl.Field()
				val := strings.TrimSpace(field.String())
				length := len(val)
				minLength, err := strconv.Atoi(fl.Param())
				if err != nil {
					return false
				}
				return length >= minLength
			},
		},
		{
			Tag:         "iso3166_1_alpha2",
			Translation: "{0} must be a valid two-letter country code that follows the ISO 3166-1 alpha-2 standards.",
			Func:        nil, // Nil means do not override the default validator
		},
		{
			Tag:         "entity_valid_name",
			Translation: "Allowed characters are: A-Z, a-z, 0-9, spaces, apostrophes (') and hyphens (-). The name must begin and end with an alphanumeric character.",
			Func: func(fl validator.FieldLevel) bool {
				field := fl.Field()
				val := strings.TrimSpace(field.String())
				return nameRegex.MatchString(val)
			},
		},
		{
			Tag:         "valid_profile_id",
			Translation: "{0} accepts only A-Z, a-z, 0-9, spaces,hyphens(-) and underscore(_).",
			Func: func(fl validator.FieldLevel) bool {
				field := fl.Field()
				val := strings.TrimSpace(field.String())
				return profileIDRegex.MatchString(val)
			},
		},
		{
			Tag:         "valid_refresh_table_Name",
			Translation: "{0} accepts only A-Z, a-z, 0-9, spaces, hyphens(-) and underscore(_).",
			Func: func(fl validator.FieldLevel) bool {
				field := fl.Field()
				val := strings.TrimSpace(field.String())
				return refreshTableNameIDRegex.MatchString(val)
			},
		},
		// we require validation codes to include the country
		{
			Tag:         "valid_language_code",
			Translation: "Invalid dialect code format. Please use the BCP 47 format (e.g., en-US, es-MX).",
			Func: func(fl validator.FieldLevel) bool {
				field := fl.Field()

				val := strings.TrimSpace(field.String())
				parts := strings.Split(val, "-")

				if len(parts) < 2 {
					return false
				}

				if err := validator.New().Var(parts[1], "country_code"); err != nil {
					return false
				}

				return true
			},
		},
		{
			Tag:         "bcp47_language_tag",
			Translation: "Invalid dialect code format. Please use the BCP 47 format (e.g., en-US, es-MX).",
			Func:        nil,
		},
		{
			Tag:         "dialect_display_code",
			Translation: "{0} must be exactly 5-6 characters in the format XX-YYY where XX matches the country code",
			Func: func(fl validator.FieldLevel) bool {
				displayCode := strings.TrimSpace(fl.Field().String())
				parent := fl.Parent().Interface()
				actual := strings.Split(displayCode, "-")
				if len(actual) != 2 {
					return false
				}
				countryCode := ""
				dialectCode := ""

				switch v := parent.(type) {
				case DialectCreateRequest:
					countryCode = v.CountryCode
					dialectCode = v.Code
					return actual[0] == countryCode && actual[1] == dialectCode
				case DialectUpdateRequest:
					if v.CountryCode == nil && v.Code == nil {
						return true
					}
					if v.CountryCode != nil {
						countryCode = *v.CountryCode
						if actual[0] != countryCode {
							return false
						}
					}
					if v.Code != nil {
						dialectCode = *v.Code
						if actual[1] != dialectCode {
							return false
						}
					}
					return true
				default:
					return false
				}
			},
		},
		{
			Tag:         "eq=|email",
			Translation: "{0} must be empty or a valid email address",
			Func:        nil,
		},
		{
			Tag:         "eq=|e164",
			Translation: "{0} must be empty or a valid E.164 formatted phone number",
			Func:        nil,
		},
		{
			Tag:         "eq=|min_trimmed=1",
			Translation: "{0} must be empty or a valid value with at least 1 character",
			Func:        nil,
		},
		{
			Tag:         "required_if",
			Translation: "{0} is required if {1}",
			Func:        nil,
		},
		{
			Tag:         "excluded_if",
			Translation: "{0} must not be present or must be its zero value if {1}",
			Func:        nil,
		},
		// Add more validations as needed
	}

	for _, v := range validations {
		// Register the validation function
		if v.Func != nil {
			s.Validate.RegisterValidation(v.Tag, v.Func)
		}

		// Register the translation
		s.Validate.RegisterTranslation(v.Tag, s.ValidateTrans,
			func(ut ut.Translator) error {
				return ut.Add(v.Tag, v.Translation, true)
			},
			func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T(fe.Tag(), fe.Field(), fe.Param())
				return t
			},
		)
	}

	// Register the tag name function to use JSON field names
	s.Validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		// skip if tag key says it should be ignored
		if name == "-" {
			return ""
		}
		return name
	})
}

// isValidDateTime checks if the given value is a valid RFC3339 datetime or Unix timestamp.
// Parameters:
//   - value: string - The datetime value to validate
//
// Returns:
//   - bool - true if the value represents a valid datetime within the accepted range,
//     false otherwise
func isValidDateTime(value string) bool {
	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return true
	}
	if timestamp, err := strconv.ParseInt(value, 10, 64); err == nil {
		date := time.Unix(timestamp, 0)
		minDate := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
		maxDate := time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)

		return date.After(minDate) && date.Before(maxDate)
	}

	return false
}
