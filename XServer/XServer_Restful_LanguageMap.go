package XServer

import (
	"Translator/XSERVICE/CONFIG"
	CONFIGQUERY "Translator/XSERVICE/CONFIG/QUERY"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.LanguageMaps
// Language Maps
type LanguageMapCreateRequest struct {
	MapName     string `json:"name"          validate:"required,entity_valid_name,min_trimmed=1,max_trimmed=100"`
	SubClientID string `json:"subclient_id"  validate:"required,uuid"`
	DialectID   string `json:"dialect_id"    validate:"required,bcp47_language_tag"`
	ASRID       string `json:"asr_id"        validate:"required,uuid"`
	TTSID       string `json:"tts_id"        validate:"required,uuid"`
}

type LanguageMapUpdateRequest struct {
	MapName     *string `json:"name"          validate:"omitempty,entity_valid_name,min_trimmed=1,max_trimmed=100"`
	SubClientID *string `json:"subclient_id"  validate:"omitempty,uuid"`
	DialectID   *string `json:"dialect_id"    validate:"omitempty,bcp47_language_tag"`
	ASRID       *string `json:"asr_id"        validate:"omitempty,uuid"`
	TTSID       *string `json:"tts_id"        validate:"omitempty,uuid"`
}

type LanguageMapResponse struct {
	ID            string `json:"id"`
	MapName       string `json:"name"`
	SubClientID   string `json:"subclient_id"`
	DialectID     string `json:"dialect_id"`
	ASRID         string `json:"asr_id"`
	TTSID         string `json:"tts_id"`
	SubclientName string `json:"subclient_name"`
	ClientID      string `json:"client_id"`
	ClientName    string `json:"client_name"`
	ASRName       string `json:"asr_name"`
	TTSName       string `json:"tts_name"`
}

func (s *TranslationServer) Rest_LanguageMaps_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")

	record := &CONFIG.LanguageMap{}
	err := DB.Get(s.db, id, record)

	if err != nil {
		s.WriteWebError(w, 501, "Internal Error")
		log.Error().Err(err).Msg("Error getting Language Maps")
		return
	}

	if record == nil {
		s.WriteWebError(w, 404, "Language Maps Not Found")
		return
	}

	data, _ := json.MarshalIndent(record, "", "  ")
	w.WriteHeader(200)
	w.Write(data)
}

func (s *TranslationServer) Rest_LanguageMaps_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"map_name",
			"client.id",
			"subclient_id",
			"dialect_id",
			"asr_id",
			"tts_id",
			"updated_by",
			"updated_at",
			"subclient_name",
			"client_name",
			"asr_name",
			"tts_profile_name",
		},
		AllowedOrderCols: []string{
			"map_name",
			"client.id",
			"subclient_id",
			"dialect_id",
			"asr_id",
			"tts_id",
			"updated_by",
			"updated_at",
			"subclient_name",
			"client_name",
			"asr_name",
			"tts_profile_name",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
		SearchColumnValidators: map[string]string{
			"map_name":     "entity_valid_name",
			"client.id":    "uuid",
			"subclient_id": "uuid",
			"asr_id":       "uuid",
			"tts_id":       "uuid",
		},
		Validate: s.Validate,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters for clients")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	lmapExt := &CONFIGQUERY.LanguageMapQuery{}

	lmaps, total, err := DB.GetCustomRecords[*CONFIGQUERY.LanguageMapQuery](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
		lmapExt.GetJoins(),
		lmapExt.GetSelectColumns(),
	)

	if err != nil {
		log.Err(err).Msg("Failed to list LanguageMap records")
		s.WebResponseServerError(w, "Failed to list LanguageMap records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []LanguageMapResponse {
			responses := make([]LanguageMapResponse, len(lmaps))
			for i, lmr := range lmaps {
				responses[i] = LanguageMapResponse{
					ID:            lmr.ID,
					MapName:       lmr.MapName,
					SubClientID:   lmr.SubClientId,
					DialectID:     lmr.Dialect_Id,
					ASRID:         lmr.ASR_Id,
					TTSID:         lmr.TTS_Id,
					SubclientName: lmr.SubClientName,
					ClientID:      lmr.ClientID,
					ClientName:    lmr.ClientName,
					ASRName:       lmr.ASRName,
					TTSName:       lmr.TTSName,
				}
			}
			return responses
		}(),
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_LanguageMaps_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req LanguageMapCreateRequest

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

	req.MapName = strings.TrimSpace(req.MapName)
	req.SubClientID = strings.TrimSpace(req.SubClientID)
	req.DialectID = strings.TrimSpace(req.DialectID)
	req.ASRID = strings.TrimSpace(req.ASRID)
	req.TTSID = strings.TrimSpace(req.TTSID)

	lmap := &CONFIG.LanguageMap{
		MapName:     req.MapName,
		SubClientId: req.SubClientID,
		Dialect_Id:  req.DialectID,
		ASR_Id:      req.ASRID,
		TTS_Id:      req.TTSID,
	}

	if err := DB.CreateRecord(r.Context(), s.db, lmap); err != nil {
		log.Err(err).Msg("Failed to LanguageMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("LanguageMap with name '%s' already exists.", req.MapName))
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
			s.WebResponseServerError(w, "Failed to LanguageMap record")
			return
		}
	}

	response := LanguageMapResponse{
		ID:          lmap.ID,
		MapName:     lmap.MapName,
		SubClientID: lmap.SubClientId,
		DialectID:   lmap.Dialect_Id,
		ASRID:       lmap.ASR_Id,
		TTSID:       lmap.TTS_Id,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_LanguageMaps_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	var req LanguageMapUpdateRequest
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

	existing, err := DB.GetRecordById[*CONFIG.LanguageMap](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update LanguageMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to update LanguageMap record")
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
	updateIfPresent(req.SubClientID, &existing.SubClientId)
	updateIfPresent(req.DialectID, &existing.Dialect_Id)
	updateIfPresent(req.ASRID, &existing.ASR_Id)
	updateIfPresent(req.TTSID, &existing.TTS_Id)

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
		log.Err(err).Msg("Failed to update LanguageMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "LanguageMap with these parameters already exists")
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
			s.WebResponseServerError(w, "Failed to update LanguageMap record")
			return
		}
	}

	response := LanguageMapResponse{
		ID:          record.ID,
		MapName:     record.MapName,
		SubClientID: record.SubClientId,
		DialectID:   record.Dialect_Id,
		ASRID:       record.ASR_Id,
		TTSID:       record.TTS_Id,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_LanguageMaps_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	if err := DB.DeleteRecord[*CONFIG.LanguageMap](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete LanguageMap record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("LanguageMap cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete LanguageMap record")
			return
		}
	}

	s.WebResponseNoContent(w)
}
