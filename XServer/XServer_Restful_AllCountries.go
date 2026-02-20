package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"net/http"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type AllCountriesResponse struct {
	ID                string `json:"id"`
	CountryName       string `json:"name"`
	CountryCodeAlpha2 string `json:"code_alpha2"`
	CountryCodeAlpha3 string `json:"code_alpha3"`
}

// Rest_AllCountries_Get handles GET /all-countries/
// By :id to fetch a single country by Id.
// The endpoint returns the country name, alpha-2 code, and alpha-3 code for the specified country.
// The Id must be a valid UUID.
// If the country is not found, a 404 Not Found response is returned.
// If the Id is invalid, a 400 Bad Request response is returned.
// If an error occurs while fetching the record, a 500 Internal Server Error response is returned.
func (s *TranslationServer) Rest_AllCountries_Get(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")
	if err := s.Validate.Var(id, "uuid"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}})
		return
	}

	country, err := DB.GetRecordById[*CONFIG.AllCountries](r.Context(), s.db, id)

	if err != nil {
		log.Err(err).Msg("Failed to get all_countries record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to get all_countries record")
			return
		}
	}

	response := AllCountriesResponse{
		ID:                country.ID,
		CountryName:       country.CountryName,
		CountryCodeAlpha2: country.CountryCodeAlpha2,
		CountryCodeAlpha3: country.CountryCodeAlpha3,
	}

	s.WebResponseOK(w, response)
}

// Rest_AllCountries_List handles GET /all-countries/
// The endpoint returns a list of country records along with the total count of records matching the search criteria.
// The response includes the country name, alpha-2 code, and alpha-3 code for each record.
func (s *TranslationServer) Rest_AllCountries_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"country_name", "country_code_alpha2", "country_code_alpha3", "created_at", "updated_at"},
		AllowedOrderCols:  []string{"updated_at", "country_name", "country_code_alpha2", "country_code_alpha3"},
		OrderByDefault:    "country_name ASC",
		MaxLimit:          250,
		DefaultLimit:      10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Error().Err(err).Msg("Malformed search parameters!")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	records, total, err := DB.GetRecords[*CONFIG.AllCountries](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Error().Err(err).Msg("Failed to query all_countries")
		s.WebResponseServerError(w, "Failed to list country records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []AllCountriesResponse {
			out := make([]AllCountriesResponse, len(records))
			for i, country := range records {
				out[i] = AllCountriesResponse{
					ID:                country.ID,
					CountryName:       country.CountryName,
					CountryCodeAlpha2: country.CountryCodeAlpha2,
					CountryCodeAlpha3: country.CountryCodeAlpha3,
				}
			}
			return out
		}(),
	}

	s.WebResponseOK(w, response)
}
