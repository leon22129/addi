package XServer

import (
	"Translator/XSERVICE/CONFIG"
	CONFIGQUERY "Translator/XSERVICE/CONFIG/QUERY"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.TranslationMap
// Translation Map

type TranslationMapCreateRequest struct {
	MapName         string `json:"name"             validate:"required,min_trimmed=1,max_trimmed=100"`
	SubClientId     string `json:"subclient_id"     validate:"required,uuid"`
	SourceLanguage  string `json:"source_language"  validate:"required,bcp47_language_tag"`
	TargetLanguage  string `json:"target_language"  validate:"required,bcp47_language_tag"`
	Profile         string `json:"profile"          validate:"required,uuid"`
	SkipTranslation bool   `json:"skip_translation"`
}

type TranslationMapUpdateRequest struct {
	MapName         *string `json:"name"             validate:"omitempty,min_trimmed=1,max_trimmed=100"`
	SubClientId     *string `json:"subclient_id"     validate:"omitempty,uuid"`
	SourceLanguage  *string `json:"source_language"  validate:"omitempty,bcp47_language_tag"`
	TargetLanguage  *string `json:"target_language"  validate:"omitempty,bcp47_language_tag"`
	Profile         *string `json:"profile"          validate:"omitempty,uuid"`
	SkipTranslation *bool   `json:"skip_translation" validate:"omitempty,required"`
}

type TranslationMapResponse struct {
	ID              string `json:"id"`
	MapName         string `json:"name"`
	MapIndex        string `json:"map_index"`
	SubClientId     string `json:"subclient_id"`
	SourceLanguage  string `json:"source_language"`
	TargetLanguage  string `json:"target_language"`
	Profile         string `json:"profile"`
	SkipTranslation bool   `json:"skip_translation"`
	SubclientName   string `json:"subclient_name"`
	ClientID        string `json:"client_id"`
	ClientName      string `json:"client_name"`
	ProfileName     string `json:"profile_name"`
}

func (s *TranslationServer) Rest_TranslationMap_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")

	record := &CONFIG.TranslationMap{}
	err := DB.Get(s.db, id, record)

	if err != nil {
		s.WriteWebError(w, 501, "Internal Error")
		log.Error().Err(err).Msg("Error getting Translation Map")
		return
	}

	if record == nil {
		s.WriteWebError(w, 404, "Translation Map Not Found")
		return
	}

	data, _ := json.MarshalIndent(record, "", "  ")
	w.WriteHeader(200)
	w.Write(data)
}

func (s *TranslationServer) Rest_TranslationMap_List(w http.ResponseWriter, r *http.Request, params router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"map_name",
			"map_index",
			"subclient_id",
			"source_language",
			"target_language",
			"profile",
			"updated_by",
			"client.id",
		},
		AllowedOrderCols: []string{
			"map_name",
			"map_index",
			"subclient_id",
			"source_language",
			"target_language",
			"profile",
			"updated_by",
			"updated_at",
			"client_name",
			"subclient_name",
			"profile_name",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters for clients")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	tmq := &CONFIGQUERY.TranslationMapQuery{}

	tmaps, total, err := DB.GetCustomRecords[*CONFIGQUERY.TranslationMapQuery](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
		tmq.GetJoins(),
		tmq.GetSelectColumns(),
	)
	if err != nil {
		log.Err(err).Msg("Failed to list Translation Map records")
		s.WebResponseServerError(w, "Failed to list Translation Map records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []TranslationMapResponse {
			responses := make([]TranslationMapResponse, len(tmaps))
			for i, tm := range tmaps {
				responses[i] = TranslationMapResponse{
					ID:              tm.ID,
					MapName:         tm.MapName,
					MapIndex:        tm.MapIndex,
					SubClientId:     tm.SubClientId,
					SourceLanguage:  tm.SourceLanguage,
					TargetLanguage:  tm.TargetLanguage,
					Profile:         tm.Profile,
					SkipTranslation: tm.SkipTranslation,
					ClientID:        tm.ClientID,
					ClientName:      tm.ClientName,
					SubclientName:   tm.SubClientName,
					ProfileName:     tm.ProfileName,
				}
			}
			return responses
		}(),
	}
	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_TranslationMap_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req TranslationMapCreateRequest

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

	tmap := &CONFIG.TranslationMap{
		MapName:         req.MapName,
		SubClientId:     req.SubClientId,
		SourceLanguage:  req.SourceLanguage,
		TargetLanguage:  req.TargetLanguage,
		Profile:         req.Profile,
		SkipTranslation: req.SkipTranslation,
	}

	if err := DB.CreateRecord(r.Context(), s.db, tmap); err != nil {
		log.Err(err).Msg("Failed to create TranslationMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			if strings.Contains(dbErr.Err.Error(), "udx_translation_map_name_subclient") {
				s.WebResponseConflictError(w, "Translation map with this name and subclient already exists.")
			} else if strings.Contains(dbErr.Err.Error(), "udx_translation_map_index_subclient") {
				s.WebResponseConflictError(w, "Translation map with this subclient, source and target already exists.")
			} else {
				s.WebResponseConflictError(w, "Translation map already exists for this subclient.")
			}
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   parts[0],
						Message: parts[1],
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to create LanguageMap record")
			return
		}
	}

	response := TranslationMapResponse{
		ID:              tmap.ID,
		MapIndex:        tmap.MapIndex,
		MapName:         tmap.MapName,
		SubClientId:     tmap.SubClientId,
		SourceLanguage:  tmap.SourceLanguage,
		TargetLanguage:  tmap.TargetLanguage,
		Profile:         tmap.Profile,
		SkipTranslation: tmap.SkipTranslation,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_TranslationMap_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")
	if err := s.Validate.Var(id, "uuid"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	var req TranslationMapUpdateRequest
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

	existing, err := DB.GetRecordById[*CONFIG.TranslationMap](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update TranslationMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to update TranslationMap record")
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

	updateIfPresent(req.MapName, &existing.MapName)
	updateIfPresent(req.SubClientId, &existing.SubClientId)
	updateIfPresent(req.SourceLanguage, &existing.SourceLanguage)
	updateIfPresent(req.TargetLanguage, &existing.TargetLanguage)
	updateIfPresent(req.Profile, &existing.Profile)
	if req.SkipTranslation != nil {
		existing.SkipTranslation = *req.SkipTranslation
		updated = true
	}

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
		log.Err(err).Msg("Failed to update TranslationMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			if strings.Contains(dbErr.Err.Error(), "udx_translation_map_name_subclient") {
				s.WebResponseConflictError(w, "Translation map with this name and subclient already exists.")
			} else if strings.Contains(dbErr.Err.Error(), "udx_translation_map_index_subclient") {
				s.WebResponseConflictError(w, "Translation map with this subclient, source and target already exists.")
			} else {
				s.WebResponseConflictError(w, "Translation map already exists for this subclient.")
			}
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   parts[0],
						Message: parts[1],
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to update TranslationMap record")
			return
		}
	}

	response := TranslationMapResponse{
		ID:              record.ID,
		MapIndex:        record.MapIndex,
		MapName:         record.MapName,
		SubClientId:     record.SubClientId,
		SourceLanguage:  record.SourceLanguage,
		TargetLanguage:  record.TargetLanguage,
		Profile:         record.Profile,
		SkipTranslation: record.SkipTranslation,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_TranslationMap_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	if err := DB.DeleteRecord[*CONFIG.TranslationMap](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete TranslationMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to delete TranslationMap record")
			return
		}
	}

	s.WebResponseNoContent(w)
}
