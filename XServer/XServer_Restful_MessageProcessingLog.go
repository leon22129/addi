package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"net/http"
	"strings"
	"time"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
)

type MessageProcessingLogCreateRequest struct {
	MessageID             string         `json:"message_id"              validate:"required,min_trimmed=1,max_trimmed=255"`
	MessageType           string         `json:"message_type"            validate:"required,oneof=refresh_request config_update table_reload"`
	SystemName            string         `json:"system_name"             validate:"required,min_trimmed=1"`
	ProcessingStatus      string         `json:"processing_status"       validate:"required,oneof=received processing completed failed retrying"`
	MessagePayload        datatypes.JSON `json:"message_payload"`
	ProcessingStartedAt   *time.Time     `json:"processing_started_at"   validate:"omitempty"`
	ProcessingCompletedAt *time.Time     `json:"processing_completed_at" validate:"omitempty"`
	ErrorMessage          *string        `json:"error_message"`
	ErrorCode             *string        `json:"error_code"              validate:"omitempty,max=50"`
	RetryCount            int            `json:"retry_count"             validate:"gte=0"`
	MaxRetries            int            `json:"max_retries"             validate:"gte=0"`
	CorrelationID         *string        `json:"correlation_id"          validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	TenantID              *string        `json:"tenant_id"               validate:"omitempty,min_trimmed=1,max_trimmed=100"`
}

type MessageProcessingLogUpdateRequest struct {
	MessageID             *string         `json:"message_id"              validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	MessageType           *string         `json:"message_type"            validate:"omitempty,oneof=refresh_request config_update table_reload"`
	SystemName            *string         `json:"system_name"             validate:"omitempty,min_trimmed=1"`
	ProcessingStatus      *string         `json:"processing_status"       validate:"omitempty,oneof=received processing completed failed retrying"`
	MessagePayload        *datatypes.JSON `json:"message_payload"`
	ProcessingStartedAt   *time.Time      `json:"processing_started_at"   validate:"omitempty"`
	ProcessingCompletedAt *time.Time      `json:"processing_completed_at" validate:"omitempty"`
	ErrorMessage          *string         `json:"error_message"`
	ErrorCode             *string         `json:"error_code"              validate:"omitempty,max=50"`
	RetryCount            *int            `json:"retry_count"             validate:"omitempty,gte=0"`
	MaxRetries            *int            `json:"max_retries"             validate:"omitempty,gte=0"`
	CorrelationID         *string         `json:"correlation_id"          validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	TenantID              *string         `json:"tenant_id"               validate:"omitempty,min_trimmed=1,max_trimmed=100"`
}

type MessageProcessingLogResponse struct {
	ID                    string      `json:"id"`
	MessageID             string      `json:"message_id"`
	MessageType           string      `json:"message_type"`
	SystemName            string      `json:"system_name"`
	ProcessingStatus      string      `json:"processing_status"`
	MessagePayload        interface{} `json:"message_payload"`
	ProcessingStartedAt   *time.Time  `json:"processing_started_at"`
	ProcessingCompletedAt *time.Time  `json:"processing_completed_at"`
	ProcessingDurationMs  *int        `json:"processing_duration_ms"`
	ErrorMessage          *string     `json:"error_message"`
	ErrorCode             *string     `json:"error_code"`
	RetryCount            int         `json:"retry_count"`
	MaxRetries            int         `json:"max_retries"`
	CorrelationID         *string     `json:"correlation_id"  `
	TenantID              *string     `json:"tenant_id"  `
	CreatedBy             string      `json:"created_by"`
	CreatedAt             time.Time   `json:"created_at"`
	UpdatedAt             time.Time   `json:"updated_at"`
}

func (s *TranslationServer) Rest_MessageProcessingLog_Get(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	mpLog, err := DB.GetRecordById[*CONFIG.MessageProcessingLog](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve Message Processing Log record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Message Processing Log not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve Message Processing Log record")
			return
		}
	}

	response := MessageProcessingLogResponse{
		ID:                    mpLog.ID,
		MessageID:             mpLog.MessageID,
		MessageType:           string(mpLog.MessageType),
		SystemName:            mpLog.SystemName,
		ProcessingStatus:      string(mpLog.ProcessingStatus),
		MessagePayload:        mpLog.MessagePayload,
		ProcessingStartedAt:   mpLog.ProcessingStartedAt,
		ProcessingCompletedAt: mpLog.ProcessingCompletedAt,
		ProcessingDurationMs:  mpLog.ProcessingDurationMs,
		ErrorMessage:          mpLog.ErrorMessage,
		ErrorCode:             mpLog.ErrorCode,
		RetryCount:            mpLog.RetryCount,
		MaxRetries:            mpLog.MaxRetries,
		CorrelationID:         mpLog.CorrelationID,
		TenantID:              mpLog.TenantID,
		CreatedBy:             mpLog.CreatedBy,
		CreatedAt:             mpLog.CreatedAt,
		UpdatedAt:             mpLog.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_MessageProcessingLog_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"message_id",
			"message_type",
			"processing_status",
			"system_name",
			"created_at",
		},
		AllowedOrderCols: []string{
			"created_at",
			"updated_at",
			"processing_started_at",
			"processing_completed_at",
		},
		OrderByDefault: "created_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters for Message Processing Log")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	mpLogs, total, err := DB.GetRecords[*CONFIG.MessageProcessingLog](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Err(err).Msg("Failed to list Message Processing Log records")
		s.WebResponseServerError(w, "Failed to list Message Processing Log records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []MessageProcessingLogResponse {
			responses := make([]MessageProcessingLogResponse, len(mpLogs))
			for i, mpLog := range mpLogs {
				responses[i] = MessageProcessingLogResponse{
					ID:                    mpLog.ID,
					MessageID:             mpLog.MessageID,
					MessageType:           string(mpLog.MessageType),
					SystemName:            mpLog.SystemName,
					ProcessingStatus:      string(mpLog.ProcessingStatus),
					MessagePayload:        mpLog.MessagePayload,
					ProcessingStartedAt:   mpLog.ProcessingStartedAt,
					ProcessingCompletedAt: mpLog.ProcessingCompletedAt,
					ProcessingDurationMs:  mpLog.ProcessingDurationMs,
					ErrorMessage:          mpLog.ErrorMessage,
					ErrorCode:             mpLog.ErrorCode,
					RetryCount:            mpLog.RetryCount,
					MaxRetries:            mpLog.MaxRetries,
					CorrelationID:         mpLog.CorrelationID,
					TenantID:              mpLog.TenantID,
					CreatedBy:             mpLog.CreatedBy,
					CreatedAt:             mpLog.CreatedAt,
					UpdatedAt:             mpLog.UpdatedAt,
				}
			}
			return responses
		}(),
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_MessageProcessingLog_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req MessageProcessingLogCreateRequest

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

	mpLog := &CONFIG.MessageProcessingLog{
		MessageID:             req.MessageID,
		MessageType:           CONFIG.MessageType(req.MessageType),
		SystemName:            req.SystemName,
		ProcessingStatus:      CONFIG.ProcessingStatus(req.ProcessingStatus),
		MessagePayload:        req.MessagePayload,
		ProcessingStartedAt:   req.ProcessingStartedAt,
		ProcessingCompletedAt: req.ProcessingCompletedAt,
		ErrorMessage:          req.ErrorMessage,
		ErrorCode:             req.ErrorCode,
		RetryCount:            req.RetryCount,
		MaxRetries:            req.MaxRetries,
		CorrelationID:         req.CorrelationID,
		TenantID:              req.TenantID,
	}

	if err := DB.CreateRecord(r.Context(), s.db, mpLog); err != nil {
		log.Err(err).Msg("Failed to create Message Processing Log record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "Message Processing Log with MessageID already exists")
			log.Err(err).Msg("Message Processing Log with MessageID already exists")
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
			s.WebResponseServerError(w, "Failed to create Message Processing Log record: "+dbErr.Err.Error())
			return
		}
	}

	s.metricsCollector.RecordProcessingLogMetrics(mpLog)

	response := MessageProcessingLogResponse{
		ID:                    mpLog.ID,
		MessageID:             mpLog.MessageID,
		MessageType:           string(mpLog.MessageType),
		SystemName:            mpLog.SystemName,
		ProcessingStatus:      string(mpLog.ProcessingStatus),
		MessagePayload:        mpLog.MessagePayload,
		ProcessingStartedAt:   mpLog.ProcessingStartedAt,
		ProcessingCompletedAt: mpLog.ProcessingCompletedAt,
		ProcessingDurationMs:  mpLog.ProcessingDurationMs,
		ErrorMessage:          mpLog.ErrorMessage,
		ErrorCode:             mpLog.ErrorCode,
		RetryCount:            mpLog.RetryCount,
		MaxRetries:            mpLog.MaxRetries,
		CorrelationID:         mpLog.CorrelationID,
		TenantID:              mpLog.TenantID,
		CreatedBy:             mpLog.CreatedBy,
		CreatedAt:             mpLog.CreatedAt,
		UpdatedAt:             mpLog.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_MessageProcessingLog_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	var req MessageProcessingLogUpdateRequest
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

	existingMPLog, err := DB.GetRecordById[*CONFIG.MessageProcessingLog](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve Message Processing Log record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Message Processing Log not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve Message Processing Log record")
			return
		}
	}

	// Track if any fields were updated for validation and admin logging
	updated := false

	// updateIfPresent sets target = field if field is not nil, and marks updated
	updateIfPresent := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	updateIfPresent(req.MessageID, &existingMPLog.MessageID)
	updateIfPresent(req.SystemName, &existingMPLog.SystemName)
	if req.ProcessingStartedAt != nil {
		existingMPLog.ProcessingStartedAt = req.ProcessingStartedAt
		updated = true
	}
	if req.ProcessingCompletedAt != nil {
		existingMPLog.ProcessingCompletedAt = req.ProcessingCompletedAt
		updated = true
	}
	if req.ErrorMessage != nil {
		existingMPLog.ErrorMessage = req.ErrorMessage
		updated = true
	}
	if req.ErrorCode != nil {
		existingMPLog.ErrorCode = req.ErrorCode
		updated = true
	}

	if req.MessageType != nil {
		existingMPLog.MessageType = CONFIG.MessageType(*req.MessageType)
		updated = true
	}

	if req.ProcessingStatus != nil {
		if !existingMPLog.ValidateProcessingStatusTransition(CONFIG.ProcessingStatus(*req.ProcessingStatus)) {
			s.WebResponseValidationError(w, []WebErrorDetail{{
				Field:   "processing_status",
				Message: "processing_status is invalid for current status - " + string(existingMPLog.ProcessingStatus),
			}})
			return
		}

		existingMPLog.ProcessingStatus = CONFIG.ProcessingStatus(*req.ProcessingStatus)
		updated = true
	}

	if req.MessagePayload != nil {
		existingMPLog.MessagePayload = *req.MessagePayload
		updated = true
	}

	if req.RetryCount != nil {
		if *req.RetryCount < existingMPLog.RetryCount {
			s.WebResponseValidationError(w, []WebErrorDetail{{
				Field:   "retry_count",
				Message: "retry_count must be greater than current retry_count",
			}})
			return
		}

		existingMPLog.RetryCount = *req.RetryCount
		updated = true
	}

	if req.MaxRetries != nil {
		existingMPLog.MaxRetries = *req.MaxRetries
		updated = true
	}

	if req.CorrelationID != nil {
		existingMPLog.CorrelationID = req.CorrelationID
		updated = true
	}

	if req.TenantID != nil {
		existingMPLog.TenantID = req.TenantID
		updated = true
	}

	// Check if any fields were updated
	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}

	// Update Message Processing Log in the database
	updatedMPLog, err := DB.UpdateRecord(r.Context(), s.db, existingMPLog)
	if err != nil {
		log.Err(err).Msg("Failed to update Message Processing Log record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "Message Processing Log already exists")
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				payload := strings.TrimPrefix(err.Error(), shared.HookErrorPrefix)
				parts := strings.SplitN(payload, ":", 2)
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   strings.TrimSpace(parts[0]),
						Message: strings.TrimSpace(parts[1]),
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to update Message Processing Log record")
			return
		}
	}

	s.metricsCollector.RecordProcessingLogMetrics(updatedMPLog)

	// Build response
	response := MessageProcessingLogResponse{
		ID:                    updatedMPLog.ID,
		MessageID:             updatedMPLog.MessageID,
		MessageType:           string(updatedMPLog.MessageType),
		SystemName:            updatedMPLog.SystemName,
		ProcessingStatus:      string(updatedMPLog.ProcessingStatus),
		MessagePayload:        updatedMPLog.MessagePayload,
		ProcessingStartedAt:   updatedMPLog.ProcessingStartedAt,
		ProcessingCompletedAt: updatedMPLog.ProcessingCompletedAt,
		ProcessingDurationMs:  updatedMPLog.ProcessingDurationMs,
		ErrorMessage:          updatedMPLog.ErrorMessage,
		ErrorCode:             updatedMPLog.ErrorCode,
		RetryCount:            updatedMPLog.RetryCount,
		MaxRetries:            updatedMPLog.MaxRetries,
		CorrelationID:         updatedMPLog.CorrelationID,
		TenantID:              updatedMPLog.TenantID,
		CreatedBy:             updatedMPLog.CreatedBy,
		CreatedAt:             updatedMPLog.CreatedAt,
		UpdatedAt:             updatedMPLog.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_MessageProcessingLog_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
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

	if err := DB.DeleteRecord[*CONFIG.MessageProcessingLog](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete Message Processing Log record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to delete Message Processing Log record")
			return
		}
	}
	s.WebResponseNoContent(w)
}
