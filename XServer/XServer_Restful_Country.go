package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type CountryCreateRequest struct {
	CountryCode string `json:"code" validate:"iso3166_1_alpha2"`
}

type CountryUpdateRequest struct {
	// CountryName string `json:"name" validate:"required,min_trimmed=1,max_trimmed=100"`
	CountryCode string `json:"code" validate:"iso3166_1_alpha2"`
}

type CountryResponse struct {
	ID          string `json:"id"`
	CountryName string `json:"name"`
	CountryCode string `json:"code"`
} //

// GetCountryMetadata retrieves country metadata from the database using the country code.
//
// This function queries the all_countries table to find a country record matching the
// provided country code. It uses GORM's Model and Where methods to construct the query
// and returns either the found country metadata or an appropriate error.
//
// Parameters:
//   - s: *TranslationServer - The server instance containing the database connection.
//   - countryCode: string - The two-letter alpha-2 country code to look up.
//
// Returns:
//   - CONFIG.AllCountries: The country metadata if found.
//   - error: An error if the country code doesn't exist or if a database error occurs.
//     The error will include the country code in the error message.
func GetCountryMetadata(s *TranslationServer, countryCode string) (CONFIG.AllCountries, error) {
	var countryMetadata CONFIG.AllCountries

	result := s.db.
		Model(CONFIG.AllCountries{}).
		Where(CONFIG.AllCountries{CountryCodeAlpha2: countryCode}).
		Take(&countryMetadata)

	if result.Error != nil {
		return CONFIG.AllCountries{}, fmt.Errorf("unknown country code '%s': %w", countryCode, result.Error)
	}

	return countryMetadata, nil
}

// Rest_Country_Create creates a new country record.
func (s *TranslationServer) Rest_Country_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req CountryCreateRequest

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

	countryCodeParam := strings.ToUpper(strings.TrimSpace(req.CountryCode))

	// Validate country code exists in all_countries
	countryMetadata, err := GetCountryMetadata(s, countryCodeParam)

	if err != nil {
		log.Err(err).Msg("Failed to retrieve record from all_countries for '" + countryCodeParam + "'")

		s.WebResponseMalformedRequest(w, fmt.Sprintf("Unknown country code '%s'", countryCodeParam))
		return
	}

	country := &CONFIG.Country{
		CountryName: countryMetadata.CountryName,
		ID:          countryMetadata.CountryCodeAlpha2,
	}

	if err := DB.CreateRecord(r.Context(), s.db, country); err != nil {
		log.Err(err).Msg("Failed to create country record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Country with name '%s' already exists", countryMetadata.CountryName))
			return
		default:
			s.WebResponseServerError(w, "Failed to create country record")
			return
		}
	}

	response := CountryResponse{
		ID:          country.ID,
		CountryName: country.CountryName,
		CountryCode: country.ID,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Country_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "iso3166_1_alpha2"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid two-letter country code that follows the ISO 3166-1 alpha-2 standards.",
			},
		})
		return
	}

	if err := DB.DeleteRecord[*CONFIG.Country](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete country record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("country", id).Msg("Failed to delete country record due to foreign key violation")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete country record")
			return
		}
	}
	s.WebResponseNoContent(w)
}

func (s *TranslationServer) Rest_Country_Get(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "iso3166_1_alpha2"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid two-letter country code that follows the ISO 3166-1 alpha-2 standards.",
			},
		})
		return
	}

	country, err := DB.GetRecordById[*CONFIG.Country](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to get country record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to get country record")
			return
		}
	}

	response := CountryResponse{
		ID:          country.ID,
		CountryName: country.CountryName,
		CountryCode: country.ID,
	}
	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Country_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"country_name", "id"},
		AllowedOrderCols:  []string{"updated_at", "country_name", "id"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          250,
		DefaultLimit:      10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	countries, total, err := DB.GetRecords[*CONFIG.Country](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Err(err).Msg("Failed to list country records")
		s.WebResponseServerError(w, "Failed to list country records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []CountryResponse {
			responses := make([]CountryResponse, len(countries))
			for i, country := range countries {
				responses[i] = CountryResponse{
					ID:          country.ID,
					CountryName: country.CountryName,
					CountryCode: country.ID,
				}
			}
			return responses
		}(),
	}
	s.WebResponseOK(w, response)
}
