package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.Dialect_Id
// Dialect_Id
type DialectCreateRequest struct {
	Code        string `json:"code" validate:"bcp47_language_tag,valid_language_code"`
	Name        string `json:"name" validate:"required,min_trimmed=1,max_trimmed=64"`
	CountryCode string `json:"country_code" validate:"required,iso3166_1_alpha2"`
	DisplayCode string `json:"display_code" validate:"required,min_trimmed=1"`
}

type DialectUpdateRequest struct {
	Code        *string `json:"code" validate:"omitempty,bcp47_language_tag,valid_language_code"`
	Name        *string `json:"name" validate:"omitempty,min_trimmed=1,max_trimmed=64"`
	CountryCode *string `json:"country_code" validate:"omitempty,iso3166_1_alpha2"`
	DisplayCode *string `json:"display_code" validate:"omitempty,min_trimmed=1"`
}

type DialectResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	CountryCode string `json:"country_code"`
	DisplayCode string `json:"display_code"`
}

func (s *TranslationServer) Rest_Dialect_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")

	record := &CONFIG.Dialect{}
	err := DB.Get(s.db, id, record)

	if err != nil {
		s.WriteWebError(w, 501, "Internal Error")
		log.Error().Err(err).Msg("Error getting Dialect_Id")
		return
	}

	if record == nil {
		s.WriteWebError(w, 404, "Dialect_Id Not Found")
		return
	}

	data, _ := json.MarshalIndent(record, "", "  ")
	w.WriteHeader(200)
	w.Write(data)
}

func (s *TranslationServer) Rest_Dialect_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"country_code", "dialect_code", "dialect_name", "display_code"},
		AllowedOrderCols:  []string{"updated_at", "country_code", "dialect_name", "dialect_code", "display_code"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          500,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	dialects, total, err := DB.GetRecords[*CONFIG.Dialect](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list dialect records")
		s.WebResponseServerError(w, "Failed to list dialect records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []DialectResponse {
			responses := make([]DialectResponse, len(dialects))
			for i, dialect := range dialects {
				responses[i] = DialectResponse{
					ID:          dialect.ID,
					Name:        dialect.DialectName,
					Code:        dialect.DialectCode,
					CountryCode: dialect.CountryCode,
					DisplayCode: dialect.DisplayCode,
				}
			}
			return responses
		}(),
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Dialect_Create(w http.ResponseWriter, r *http.Request, params router.Params) {
	var req DialectCreateRequest

	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
			return
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
			return
		default:
			s.WebResponseServerError(w, "Failed to parse JSON request")
			return
		}
	}

	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)
	req.CountryCode = strings.TrimSpace(req.CountryCode)
	req.DisplayCode = strings.TrimSpace(req.DisplayCode)

	dialect := &CONFIG.Dialect{
		DialectCode: req.Code,
		DialectName: req.Name,
		CountryCode: req.CountryCode,
		DisplayCode: req.DisplayCode,
	}

	if err := DB.CreateRecord(r.Context(), s.db, dialect); err != nil {
		log.Err(err).Msg("Failed to create dialect record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "This dialect code already exists in the system.")
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "country_code",
					Message: dbErr.Err.Error(),
				}})
				return
			}
			s.WebResponseServerError(w, "Failed to create dialect record")
			return
		}
	}

	response := DialectResponse{
		ID:          dialect.ID,
		Code:        dialect.DialectCode,
		Name:        dialect.DialectName,
		CountryCode: dialect.CountryCode,
		DisplayCode: dialect.DisplayCode,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_Dialect_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")
	if err := s.Validate.Var(id, "bcp47_language_tag"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "Invalid dialect code format. Please use the BCP 47 format (e.g., en-US, es-MX).",
			},
		})
		return
	}

	var req DialectUpdateRequest
	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
			return
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
			return
		default:
			s.WebResponseServerError(w, "Failed to bind JSON request")
			return
		}
	}

	existing, err := DB.GetRecordById[*CONFIG.Dialect](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update dialect record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "This dialect code already exists in the system.")
			return
		default:
			s.WebResponseServerError(w, "Failed to update dialect record")
			return
		}
	}

	updated := false

	updateIfPresent := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	updateIfPresent(req.Code, &existing.DialectCode)
	updateIfPresent(req.Name, &existing.DialectName)
	updateIfPresent(req.CountryCode, &existing.CountryCode)
	updateIfPresent(req.DisplayCode, &existing.DisplayCode)

	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}

	record, err := DB.UpdateRecord(r.Context(), s.db, existing)
	if err != nil {
		log.Err(err).Msg("Failed to update dialect record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "This dialect code already exists in the system.")
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "country_code",
					Message: dbErr.Err.Error(),
				}})
				return
			}
			s.WebResponseServerError(w, "Failed to update dialect record")
			return
		}
	}

	response := DialectResponse{
		ID:          record.ID,
		Code:        record.DialectCode,
		Name:        record.DialectName,
		CountryCode: record.CountryCode,
		DisplayCode: record.DisplayCode,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Dialect_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")

	if err := s.Validate.Var(id, "bcp47_language_tag"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id is not a valid BCP47 language tag format (en-US, zh-CH, etc).",
			},
		})
		return
	}

	if err := DB.DeleteRecord[*CONFIG.Dialect](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete dialect record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Dialect record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete dialect record")
			return
		}
	}
	s.WebResponseNoContent(w)
}
