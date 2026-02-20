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

// CONFIG.TTSProfile
// TTS Engine

type TTSEngineCreateRequest struct {
	TTSProfileName      string `json:"name"                 validate:"required,min_trimmed=1,max_trimmed=64,entity_valid_name"`
	Description         string `json:"description"          validate:"omitempty,max_trimmed=255"`
	VendorID            string `json:"vendor_id"            validate:"required,uuid"`
	DialectCode         string `json:"dialect_code"         validate:"required,bcp47_language_tag"`
	VendorModel         string `json:"vendor_model"         validate:"required,min_trimmed=1,max_trimmed=64"`
	AlternateIdentifier string `json:"alternate_identifier" validate:"omitempty,max_trimmed=64"`
	Gender              string `json:"gender"               validate:"required,oneof=male MALE female FEMALE neutral NEUTRAL"`
}

type TTSEngineUpdateRequest struct {
	TTSProfileName      *string `json:"name"                 validate:"omitempty,min_trimmed=1,max_trimmed=64,entity_valid_name"`
	Description         *string `json:"description"          validate:"omitempty,max_trimmed=255"`
	VendorID            *string `json:"vendor_id"            validate:"omitempty,uuid"`
	DialectCode         *string `json:"dialect_code"         validate:"omitempty,bcp47_language_tag"`
	VendorModel         *string `json:"vendor_model"         validate:"omitempty,min_trimmed=1,max_trimmed=64"`
	AlternateIdentifier *string `json:"alternate_identifier" validate:"omitempty,max_trimmed=64"`
	Gender              *string `json:"gender"               validate:"omitempty,oneof=male MALE female FEMALE neutral NEUTRAL"`
}
type TTSEngineResponse struct {
	ID                  string `json:"id"`
	TTSProfileName      string `json:"name"`
	Description         string `json:"description"`
	VendorId            string `json:"vendor_id"`
	DialectCode         string `json:"dialect_code"`
	VendorModel         string `json:"vendor_model"`
	AlternateIdentifier string `json:"alternate_identifier"`
	Gender              string `json:"gender"`
}

func (s *TranslationServer) Rest_TTS_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")

	record := &CONFIG.TTSProfile{}
	err := DB.Get(s.db, id, record)

	if err != nil {
		s.WriteWebError(w, 501, "Internal Error")
		log.Error().Err(err).Msg("Error getting TTS Engine")
		return
	}

	if record == nil {
		s.WriteWebError(w, 404, "TTS Engine Not Found")
		return
	}

	data, _ := json.MarshalIndent(record, "", "  ")
	w.WriteHeader(200)
	w.Write(data)
}

func (s *TranslationServer) Rest_TTSEngine_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"},
		AllowedOrderCols:  []string{"updated_at", "tts_profile_name", "dialect_code", "gender", "vendor_id", "vendor_model"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          100,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	ttsEngines, total, err := DB.GetRecords[*CONFIG.TTSProfile](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Err(err).Msg("Failed to list TTS engine records")
		s.WebResponseServerError(w, "Failed to list TTS engine records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []TTSEngineResponse {
			responses := make([]TTSEngineResponse, len(ttsEngines))
			for i, engine := range ttsEngines {
				responses[i] = TTSEngineResponse{
					ID:                  engine.Id,
					TTSProfileName:      engine.TTSProfileName,
					Description:         engine.Description,
					VendorId:            engine.VendorId,
					DialectCode:         engine.DialectCode,
					VendorModel:         engine.VendorModel,
					AlternateIdentifier: engine.AlternateIdentifier,
					Gender:              engine.Gender,
				}
			}
			return responses
		}(),
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_TTSEngine_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req TTSEngineCreateRequest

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

	// Trim all string inputs to prevent whitespace issues
	req.TTSProfileName = strings.TrimSpace(req.TTSProfileName)
	req.Description = strings.TrimSpace(req.Description)
	req.VendorID = strings.TrimSpace(req.VendorID)
	req.DialectCode = strings.TrimSpace(req.DialectCode)
	req.VendorModel = strings.TrimSpace(req.VendorModel)
	req.Gender = strings.TrimSpace(req.Gender)

	// Create the TTS engine object
	ttsEngine := &CONFIG.TTSProfile{
		TTSProfileName:      req.TTSProfileName,
		Description:         req.Description,
		VendorId:            req.VendorID,
		DialectCode:         req.DialectCode,
		VendorModel:         req.VendorModel,
		AlternateIdentifier: req.AlternateIdentifier,
		Gender:              req.Gender,
	}

	if err := DB.CreateRecord(r.Context(), s.db, ttsEngine); err != nil {
		log.Err(err).Msg("Failed to create tts engine record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "TTS engine with this name or vendor/model/dialect combination already exists")
			log.Err(err).Msg("TTS engine with this name or vendor/model/dialect combination already exists")
			return
		default:
			dbErrMsg := dbErr.Err.Error()
			if strings.HasPrefix(dbErrMsg, shared.HookErrorPrefix) {
				payload := strings.TrimPrefix(dbErrMsg, shared.HookErrorPrefix)
				parts := strings.SplitN(payload, ":", 2)
				if len(parts) == 2 {
					fieldName := strings.TrimSpace(parts[0])
					message := strings.TrimSpace(parts[1])
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   fieldName,
						Message: message,
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to create TTS engine record: "+dbErr.Err.Error())
			return
		}
	}

	// Format the response
	response := TTSEngineResponse{
		ID:                  ttsEngine.Id,
		TTSProfileName:      ttsEngine.TTSProfileName,
		Description:         ttsEngine.Description,
		VendorId:            ttsEngine.VendorId,
		DialectCode:         ttsEngine.DialectCode,
		VendorModel:         ttsEngine.VendorModel,
		AlternateIdentifier: ttsEngine.AlternateIdentifier,
		Gender:              ttsEngine.Gender,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_TTSEngine_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	var req TTSEngineUpdateRequest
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

	existing, err := DB.GetRecordById[*CONFIG.TTSProfile](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update tts-engine record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to update tts-engine record")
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

	updateIfPresent(req.TTSProfileName, &existing.TTSProfileName)
	updateIfPresent(req.Description, &existing.Description)
	updateIfPresent(req.VendorID, &existing.VendorId)
	updateIfPresent(req.DialectCode, &existing.DialectCode)
	updateIfPresent(req.VendorModel, &existing.VendorModel)
	updateIfPresent(req.AlternateIdentifier, &existing.AlternateIdentifier)
	updateIfPresent(req.Gender, &existing.Gender)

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
		log.Err(err).Msg("Failed to update TTS engine record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "TTS engine with this name or vendor/model/dialect combination already exists")
			log.Err(err).Msg("TTS engine with this name or vendor/model/dialect combination already exists")
			return
		default:
			dbErrMsg := dbErr.Err.Error()
			if strings.HasPrefix(dbErrMsg, shared.HookErrorPrefix) {
				payload := strings.TrimPrefix(dbErrMsg, shared.HookErrorPrefix)
				parts := strings.SplitN(payload, ":", 2)
				if len(parts) == 2 {
					fieldName := strings.TrimSpace(parts[0])
					message := strings.TrimSpace(parts[1])
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   fieldName,
						Message: message,
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to update TTS engine record")
			return
		}
	}

	response := TTSEngineResponse{
		ID:                  record.Id,
		TTSProfileName:      record.TTSProfileName,
		Description:         record.Description,
		VendorId:            record.VendorId,
		DialectCode:         record.DialectCode,
		VendorModel:         record.VendorModel,
		AlternateIdentifier: record.AlternateIdentifier,
		Gender:              record.Gender,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_TTSEngine_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	if err := DB.DeleteRecord[*CONFIG.TTSProfile](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete TTS engine record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("TTSProfile cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete TTS engine record")
			return
		}
	}

	s.WebResponseNoContent(w)
}
