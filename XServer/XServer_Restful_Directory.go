package XServer

import (
	"Translator/XSERVICE/CONFIG"
	CONFIGQUERY "Translator/XSERVICE/CONFIG/QUERY"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// Omitempty validation for optional fields as seen on the XServer_Load_Directory.go
// Pointer type + required validation to avoid nil values on the REST calls. Needs to be either true/false or legit 0 values.
type DirectoryCreateRequest struct {
	DirectoryID         string   `json:"directory_id"          validate:"required,min_trimmed=1,max_trimmed=255"`
	PhoneNumber         string   `json:"phone_number"          validate:"required,min_trimmed=1,max_trimmed=20,e164"`
	SubClientId         string   `json:"subclient_id"          validate:"required,uuid"`
	SipTrunkId          string   `json:"siptrunk_id"           validate:"required,uuid"`
	LanguageId          string   `json:"language_id"           validate:"required,uuid"`
	TargetId            string   `json:"target_id"             validate:"required,uuid"`
	Greeting            string   `json:"greeting"              validate:"required,min_trimmed=1"`
	GreetingCode        string   `json:"greeting_code"         validate:"bcp47_language_tag"`
	GreetingModel       string   `json:"greeting_model"        validate:"required,min_trimmed=1,max_trimmed=255"`
	Transcription       string   `json:"transcription"         validate:"max_trimmed=255"`
	SingleChannelBridge *bool    `json:"single_channel_bridge" validate:"required"`
	Outbound            string   `json:"outbound"              validate:"max_trimmed=255"`
	OutboundTrunk       string   `json:"outbound_trunk"        validate:"max_trimmed=255"`
	OutboundClose       *bool    `json:"outbound_close"        validate:"required"`
	InboundAgent        *bool    `json:"inbound_agent"         validate:"required"`
	OutboundAgent       *bool    `json:"outbound_agent"        validate:"required"`
	TransactionKey      string   `json:"transaction_key"       validate:"max_trimmed=255"`
	ComfortTone         *bool    `json:"comfort_tone"          validate:"required"`
	Moderation          *float64 `json:"moderation"            validate:"required,gte=0"`
	DLP                 string   `json:"dlp"                   validate:"max_trimmed=255"`
	DLPRealtime         *bool    `json:"dlp_realtime"          validate:"required"`
	Wrapup              string   `json:"wrapup"                validate:"max_trimmed=255"`
}

// Omitempty + pointer type so the caller can only pass the fields needed to be updated.
// Pointer type + omitempty, required for bool and float64
type DirectoryUpdateRequest struct {
	DirectoryID         *string  `json:"directory_id"          validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	PhoneNumber         *string  `json:"phone_number"          validate:"omitempty,min_trimmed=1,max_trimmed=20,e164"`
	SubClientId         *string  `json:"subclient_id"          validate:"omitempty,uuid"`
	SipTrunkId          *string  `json:"siptrunk_id"           validate:"omitempty,uuid"`
	LanguageId          *string  `json:"language_id"           validate:"omitempty,uuid"`
	TargetId            *string  `json:"target_id"             validate:"omitempty,uuid"`
	Greeting            *string  `json:"greeting"              validate:"omitempty,min_trimmed=1"`
	GreetingCode        *string  `json:"greeting_code"         validate:"omitempty,bcp47_language_tag"`
	GreetingModel       *string  `json:"greeting_model"        validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	Transcription       *string  `json:"transcription"         validate:"omitempty,max_trimmed=255"`
	SingleChannelBridge *bool    `json:"single_channel_bridge" validate:"omitempty"`
	Outbound            *string  `json:"outbound"              validate:"omitempty,max_trimmed=255"`
	OutboundTrunk       *string  `json:"outbound_trunk"        validate:"omitempty,max_trimmed=255"`
	OutboundClose       *bool    `json:"outbound_close"        validate:"omitempty"`
	InboundAgent        *bool    `json:"inbound_agent"         validate:"omitempty"`
	OutboundAgent       *bool    `json:"outbound_agent"        validate:"omitempty"`
	TransactionKey      *string  `json:"transaction_key"       validate:"omitempty,max_trimmed=255"`
	ComfortTone         *bool    `json:"comfort_tone"          validate:"omitempty"`
	Moderation          *float64 `json:"moderation"            validate:"omitempty,gte=0"`
	DLP                 *string  `json:"dlp"                   validate:"omitempty,max_trimmed=255"`
	DLPRealtime         *bool    `json:"dlp_realtime"          validate:"omitempty"`
	Wrapup              *string  `json:"wrapup"                validate:"omitempty,max_trimmed=255"`
}

type DirectoryResponse struct {
	ID                  string  `json:"id"`
	DirectoryID         string  `json:"directory_id"`
	PhoneNumber         string  `json:"phone_number"`
	SubClientId         string  `json:"subclient_id"`
	SipTrunkId          string  `json:"siptrunk_id"`
	LanguageId          string  `json:"language_id"`
	TargetId            string  `json:"target_id"`
	Greeting            string  `json:"greeting"`
	GreetingCode        string  `json:"greeting_code"`
	GreetingModel       string  `json:"greeting_model"`
	Transcription       string  `json:"transcription"`
	SingleChannelBridge bool    `json:"single_channel_bridge"`
	Outbound            string  `json:"outbound"`
	OutboundTrunk       string  `json:"outbound_trunk"`
	OutboundClose       bool    `json:"outbound_close"`
	InboundAgent        bool    `json:"inbound_agent"`
	OutboundAgent       bool    `json:"outbound_agent"`
	TransactionKey      string  `json:"transaction_key"`
	ComfortTone         bool    `json:"comfort_tone"`
	Moderation          float64 `json:"moderation"`
	DLP                 string  `json:"dlp"`
	DLPRealtime         bool    `json:"dlp_realtime"`
	Wrapup              string  `json:"wrapup"`
	SubclientName       string  `json:"subclient_name"`
	ClientID            string  `json:"client_id"`
	ClientName          string  `json:"client_name"`
	LanguageName        string  `json:"language_name"`
	TargetName          string  `json:"target_name"`
}

func (s *TranslationServer) Rest_Directory_Get(w http.ResponseWriter, r *http.Request, params router.Params) {

	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Directory update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	directory, err := DB.GetRecordById[*CONFIG.Directory](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve directory record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Directory not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve directory record")
			return
		}
	}
	response := DirectoryResponse{
		ID:                  directory.ID,
		DirectoryID:         directory.DirectoryID,
		PhoneNumber:         directory.PhoneNumber,
		SubClientId:         directory.SubClientId,
		SipTrunkId:          directory.SipTrunkId,
		LanguageId:          directory.LanguageId,
		TargetId:            directory.TargetId,
		Greeting:            directory.Greeting,
		GreetingCode:        directory.GreetingCode,
		GreetingModel:       directory.GreetingModel,
		Transcription:       directory.Transcription,
		SingleChannelBridge: directory.SingleChannelBridge,
		Outbound:            directory.Outbound,
		OutboundTrunk:       directory.OutboundTrunk,
		OutboundClose:       directory.OutboundClose,
		InboundAgent:        directory.InboundAgent,
		OutboundAgent:       directory.OutboundAgent,
		TransactionKey:      directory.TransactionKey,
		ComfortTone:         directory.ComfortTone,
		Moderation:          directory.Moderation,
		DLP:                 directory.DLP,
		DLPRealtime:         directory.DLPRealtime,
		Wrapup:              directory.Wrapup,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Directory_List(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"id",
			"directory_id",
			"phone_number",
			"directory.subclient_id",
			"client.id",
			"siptrunk_id",
			"language_id",
			"target_id",
			"greeting_code",
			"greeting_model",
			"greeting",
			"transcription",
			"outbound",
			"outbound_trunk",
			"transaction_key",
			"moderation",
			"dlp",
			"dlp_realtime",
			"wrapup",
			"updated_by",
		},
		AllowedOrderCols: []string{
			"id",
			"directory_id",
			"phone_number",
			"subclient_id",
			"siptrunk_id",
			"language_id",
			"target_id",
			"greeting_code",
			"greeting_model",
			"greeting",
			"transcription",
			"single_channel_bridge",
			"outbound",
			"outbound_trunk",
			"outbound_close",
			"inbound_agent",
			"outbound_agent",
			"transaction_key",
			"comfort_tone",
			"moderation",
			"dlp",
			"wrapup",
			"updated_by",
			"created_at",
			"updated_at",
			"client_name",
			"subclient_name",
			"language_name",
			"target_name",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for directory list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Handle boolean fields conversion from string to proper boolean value
	modifiedClauses := make([]map[string]interface{}, 0)
	for _, clause := range parser.WhereClause {
		for k, v := range clause {
			// Handle boolean fields
			if strings.Contains(k, "single_channel_bridge") ||
				strings.Contains(k, "outbound_close") ||
				strings.Contains(k, "inbound_agent") ||
				strings.Contains(k, "outbound_agent") ||
				strings.Contains(k, "comfort_tone") ||
				strings.Contains(k, "dlp_realtime") {
				boolVal := false
				switch strings.ToLower(v.(string)) {
				case "true", "1", "t", "yes":
					boolVal = true
				}
				modifiedClauses = append(modifiedClauses, map[string]interface{}{
					k: map[bool]int{true: 1, false: 0}[boolVal],
				})
			} else {
				modifiedClauses = append(modifiedClauses, clause)
			}
		}
	}
	parser.WhereClause = modifiedClauses

	dq := &CONFIGQUERY.DirectoryQuery{}
	// Execute search query with proper filtering
	directories, total, err := DB.GetCustomRecords[*CONFIGQUERY.DirectoryQuery](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
		dq.GetJoins(),
		dq.GetSelectColumns(),
	)
	if err != nil {
		log.Err(err).Msg("Failed to list directory records")
		s.WebResponseServerError(w, "Failed to search directory records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []DirectoryResponse {
			responses := make([]DirectoryResponse, len(directories))
			for i, directory := range directories {
				responses[i] = DirectoryResponse{
					ID:                  directory.ID,
					DirectoryID:         directory.DirectoryID,
					PhoneNumber:         directory.PhoneNumber,
					SubClientId:         directory.SubClientId,
					SipTrunkId:          directory.SipTrunkId,
					LanguageId:          directory.LanguageId,
					TargetId:            directory.TargetId,
					Greeting:            directory.Greeting,
					GreetingCode:        directory.GreetingCode,
					GreetingModel:       directory.GreetingModel,
					Transcription:       directory.Transcription,
					SingleChannelBridge: directory.SingleChannelBridge,
					Outbound:            directory.Outbound,
					OutboundTrunk:       directory.OutboundTrunk,
					OutboundClose:       directory.OutboundClose,
					InboundAgent:        directory.InboundAgent,
					OutboundAgent:       directory.OutboundAgent,
					TransactionKey:      directory.TransactionKey,
					ComfortTone:         directory.ComfortTone,
					Moderation:          directory.Moderation,
					DLP:                 directory.DLP,
					DLPRealtime:         directory.DLPRealtime,
					Wrapup:              directory.Wrapup,
					ClientID:            directory.ClientID,
					ClientName:          directory.ClientName,
					SubclientName:       directory.SubClientName,
					LanguageName:        directory.LanguageName,
					TargetName:          directory.TargetName,
				}
			}
			return responses
		}(),
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Directory_Create(w http.ResponseWriter, r *http.Request, params router.Params) {

	var req DirectoryCreateRequest

	// Bind request body
	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind JSON request")
		log.Debug().Msgf("Error: %v", req)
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

	req.DirectoryID = strings.TrimSpace(req.DirectoryID)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.SubClientId = strings.TrimSpace(req.SubClientId)
	req.SipTrunkId = strings.TrimSpace(req.SipTrunkId)
	req.LanguageId = strings.TrimSpace(req.LanguageId)
	req.TargetId = strings.TrimSpace(req.TargetId)
	req.Greeting = strings.TrimSpace(req.Greeting)
	req.GreetingCode = strings.TrimSpace(req.GreetingCode)
	req.GreetingModel = strings.TrimSpace(req.GreetingModel)
	req.Transcription = strings.TrimSpace(req.Transcription)
	req.Outbound = strings.TrimSpace(req.Outbound)
	req.OutboundTrunk = strings.TrimSpace(req.OutboundTrunk)
	req.TransactionKey = strings.TrimSpace(req.TransactionKey)
	req.DLP = strings.TrimSpace(req.DLP)
	req.Wrapup = strings.TrimSpace(req.Wrapup)

	directory := &CONFIG.Directory{
		DirectoryID:         req.DirectoryID,
		PhoneNumber:         req.PhoneNumber,
		SubClientId:         req.SubClientId,
		SipTrunkId:          req.SipTrunkId,
		LanguageId:          req.LanguageId,
		TargetId:            req.TargetId,
		Greeting:            req.Greeting,
		GreetingCode:        req.GreetingCode,
		GreetingModel:       req.GreetingModel,
		Transcription:       req.Transcription,
		SingleChannelBridge: *req.SingleChannelBridge,
		Outbound:            req.Outbound,
		OutboundTrunk:       req.OutboundTrunk,
		OutboundClose:       *req.OutboundClose,
		InboundAgent:        *req.InboundAgent,
		OutboundAgent:       *req.OutboundAgent,
		TransactionKey:      req.TransactionKey,
		ComfortTone:         *req.ComfortTone,
		Moderation:          *req.Moderation,
		DLP:                 req.DLP,
		DLPRealtime:         *req.DLPRealtime,
		Wrapup:              req.Wrapup,
	}

	if err := DB.CreateRecord(r.Context(), s.db, directory); err != nil {
		log.Err(err).Msg("Failed to create directory record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "A directory with these details already exists")
			return
		default:
			errMsg := dbErr.Err.Error()
			if strings.HasPrefix(errMsg, shared.HookErrorPrefix) {
				parts := strings.SplitN(strings.TrimPrefix(errMsg, shared.HookErrorPrefix), ":", 2)
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   strings.TrimSpace(parts[0]),
						Message: strings.TrimSpace(parts[1]),
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to create directory record")
			return
		}
	}

	response := DirectoryResponse{
		ID:                  directory.ID,
		DirectoryID:         directory.DirectoryID,
		PhoneNumber:         directory.PhoneNumber,
		SubClientId:         directory.SubClientId,
		SipTrunkId:          directory.SipTrunkId,
		LanguageId:          directory.LanguageId,
		TargetId:            directory.TargetId,
		Greeting:            directory.Greeting,
		GreetingCode:        directory.GreetingCode,
		GreetingModel:       directory.GreetingModel,
		Transcription:       directory.Transcription,
		SingleChannelBridge: directory.SingleChannelBridge,
		Outbound:            directory.Outbound,
		OutboundTrunk:       directory.OutboundTrunk,
		OutboundClose:       directory.OutboundClose,
		InboundAgent:        directory.InboundAgent,
		OutboundAgent:       directory.OutboundAgent,
		TransactionKey:      directory.TransactionKey,
		ComfortTone:         directory.ComfortTone,
		DLP:                 directory.DLP,
		DLPRealtime:         directory.DLPRealtime,
		Moderation:          directory.Moderation,
		Wrapup:              directory.Wrapup,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_Directory_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")
	if err := s.Validate.Var(id, "uuid"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	var req DirectoryUpdateRequest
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

	existing, err := DB.GetRecordById[*CONFIG.Directory](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update directory record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to update directory record")
			return
		}
	}

	updated := false

	updateIfPresentString := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	// adding this - specifically for enabled
	updateIfPresentBool := func(field *bool, target *bool) {
		if field != nil {
			*target = *field
			updated = true
		}
	}

	updateIfPresentFloat64 := func(field *float64, target *float64) {
		if field != nil {
			*target = *field
			updated = true
		}
	}

	updateIfPresentString(req.DirectoryID, &existing.DirectoryID)
	updateIfPresentString(req.PhoneNumber, &existing.PhoneNumber)
	updateIfPresentString(req.SubClientId, &existing.SubClientId)
	updateIfPresentString(req.SipTrunkId, &existing.SipTrunkId)
	updateIfPresentString(req.LanguageId, &existing.LanguageId)
	updateIfPresentString(req.TargetId, &existing.TargetId)
	updateIfPresentString(req.Greeting, &existing.Greeting)
	updateIfPresentString(req.GreetingCode, &existing.GreetingCode)
	updateIfPresentString(req.GreetingModel, &existing.GreetingModel)
	updateIfPresentString(req.Transcription, &existing.Transcription)
	updateIfPresentBool(req.SingleChannelBridge, &existing.SingleChannelBridge)
	updateIfPresentString(req.Outbound, &existing.Outbound)
	updateIfPresentString(req.OutboundTrunk, &existing.OutboundTrunk)
	updateIfPresentBool(req.OutboundClose, &existing.OutboundClose)
	updateIfPresentBool(req.InboundAgent, &existing.InboundAgent)
	updateIfPresentBool(req.OutboundAgent, &existing.OutboundAgent)
	updateIfPresentString(req.TransactionKey, &existing.TransactionKey)
	updateIfPresentBool(req.ComfortTone, &existing.ComfortTone)
	updateIfPresentFloat64(req.Moderation, &existing.Moderation)
	updateIfPresentString(req.DLP, &existing.DLP)
	updateIfPresentBool(req.DLPRealtime, &existing.DLPRealtime)
	updateIfPresentString(req.Wrapup, &existing.Wrapup)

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
		log.Err(err).Msg("Failed to update directory record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			errMsg := dbErr.Err.Error()
			if strings.Contains(errMsg, "phone_number") {
				s.WebResponseConflictError(w, fmt.Sprintf("Directory with phone number '%s' already exists", existing.PhoneNumber))
				return
			} else if strings.Contains(errMsg, "directory_sip_trunk") {
				s.WebResponseConflictError(w, fmt.Sprintf("Directory ID '%s' is already in use with SIP trunk '%s'", existing.DirectoryID, existing.SipTrunkId))
				return
			} else {
				// Generic duplicate entry error for other unique constraints
				s.WebResponseConflictError(w, "A directory with these details already exists")
				return
			}
		default:
			if strings.HasPrefix(dbErr.Err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(dbErr.Err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   strings.TrimSpace(parts[0]),
						Message: strings.TrimSpace(parts[1]),
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to update directory record")
			return
		}
	}
	response := DirectoryResponse{
		ID:                  record.ID,
		DirectoryID:         record.DirectoryID,
		PhoneNumber:         record.PhoneNumber,
		SubClientId:         record.SubClientId,
		SipTrunkId:          record.SipTrunkId,
		LanguageId:          record.LanguageId,
		TargetId:            record.TargetId,
		Greeting:            record.Greeting,
		GreetingCode:        record.GreetingCode,
		GreetingModel:       record.GreetingModel,
		Transcription:       record.Transcription,
		SingleChannelBridge: record.SingleChannelBridge,
		Outbound:            record.Outbound,
		OutboundTrunk:       record.OutboundTrunk,
		OutboundClose:       record.OutboundClose,
		InboundAgent:        record.InboundAgent,
		OutboundAgent:       record.OutboundAgent,
		TransactionKey:      record.TransactionKey,
		ComfortTone:         record.ComfortTone,
		DLP:                 record.DLP,
		DLPRealtime:         record.DLPRealtime,
		Moderation:          record.Moderation,
		Wrapup:              record.Wrapup,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Directory_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	if err := DB.DeleteRecord[*CONFIG.Directory](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete Directory record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			s.WebResponseConflictError(w, "Directory cannot be deleted as it is referenced by other records in the system")
			return
		default:
			s.WebResponseServerError(w, "Failed to delete Directory record")
			return
		}
	}

	s.WebResponseNoContent(w)
}
