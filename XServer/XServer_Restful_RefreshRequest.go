package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type RowRefreshRequest struct {
	TableName string      `json:"table_name" validate:"required,min_trimmed=1,max_trimmed=255,valid_refresh_table_Name"`
	Action    string      `json:"action"     validate:"required,oneof=CREATE UPDATE DELETE"`
	RowData   interface{} `json:"row_data"   validate:"required"`
}

type TableRefreshRequest struct {
	TableName string `json:"table_name" validate:"required,min_trimmed=1,max_trimmed=255,valid_refresh_table_Name"`
}

type RowRefreshResponse struct {
	ID                 string          `json:"id"`
	RequestType        string          `json:"request_type"`
	Action             string          `json:"action"`
	TableName          string          `json:"table_name"`
	RowData            json.RawMessage `json:"row_data"`
	RequestTimestamp   time.Time       `json:"request_timestamp"`
	PubSubTopic        string          `json:"pubsub_topic"`
	PubSubMessageID    string          `json:"pubsub_message_id"`
	PubSubPublishedAt  time.Time       `json:"pubsub_published_at"`
	PubSubStatus       string          `json:"pubsub_status"`
	PubSubErrorMessage string          `json:"pubsub_error_message"`
	RetryCount         int             `json:"retry_count"`
}

type TableRefreshResponse struct {
	ID                 string    `json:"id"`
	RequestType        string    `json:"request_type"`
	TableName          string    `json:"table_name"`
	RequestTimestamp   time.Time `json:"request_timestamp"`
	PubSubTopic        string    `json:"pubsub_topic"`
	PubSubMessageID    string    `json:"pubsub_message_id"`
	PubSubPublishedAt  time.Time `json:"pubsub_published_at"`
	PubSubStatus       string    `json:"pubsub_status"`
	PubSubErrorMessage string    `json:"pubsub_error_message"`
	RetryCount         int       `json:"retry_count"`
}

type RefreshStatusResponse struct {
	ID               string          `json:"id"`
	RequestType      string          `json:"request_type"`
	Action           string          `json:"action"`
	TableName        string          `json:"table_name"`
	RowData          json.RawMessage `json:"row_data"`
	RequestTimestamp time.Time       `json:"request_timestamp"`
	UpdatedBy        string          `json:"updated_by"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	PubSubTopic        string    `json:"pubsub_topic"`
	PubSubMessageID    string    `json:"pubsub_message_id"`
	PubSubPublishedAt  time.Time `json:"pubsub_published_at"`
	PubSubStatus       string    `json:"pubsub_status"`
	PubSubErrorMessage string    `json:"pubsub_error_message"`
	RetryCount         int       `json:"retry_count"`
}

func (s *TranslationServer) Rest_Refresh_Row(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	var req RowRefreshRequest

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

	req.TableName = strings.TrimSpace(req.TableName)
	req.Action = strings.TrimSpace(req.Action)
	rowData, err := json.Marshal(req.RowData)
	if err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "row_data",
				Message: "Failed to marshal row_data",
			},
		})
	}

	refreshRequestRecord := &CONFIG.RefreshRequest{
		RequestType: CONFIG.RowRequest,
		Action:      CONFIG.RefreshRequestAction(req.Action),
		Table_Name:  req.TableName,
		RowData:     rowData,
	}

	if err := DB.CreateRecord(r.Context(), s.db, refreshRequestRecord); err != nil {
		log.Err(err).Msg("Failed to create RefreshRequest record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			if s.metricsCollector != nil {
				s.metricsCollector.RecordRefreshRequestError(
					string(refreshRequestRecord.RequestType),
					refreshRequestRecord.Table_Name,
					string(refreshRequestRecord.Action),
					"Database Errors",
				)
			}

			s.WebResponseConflictError(w, "RefreshRequest already exists.")
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					if s.metricsCollector != nil {
						s.metricsCollector.RecordRefreshRequestError(
							string(refreshRequestRecord.RequestType),
							refreshRequestRecord.Table_Name,
							string(refreshRequestRecord.Action),
							"Validation Failures",
						)
					}

					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   parts[0],
						Message: parts[1],
					}})
					return
				}
			}

			if s.metricsCollector != nil {
				s.metricsCollector.RecordRefreshRequestError(
					string(refreshRequestRecord.RequestType),
					refreshRequestRecord.Table_Name,
					string(refreshRequestRecord.Action),
					"Database Errors",
				)
			}

			s.WebResponseServerError(w, "Failed to create RefreshRequest record")
			return
		}
	}

	if s.metricsCollector != nil {
		s.metricsCollector.RecordRefreshRequest(
			string(refreshRequestRecord.RequestType),
			refreshRequestRecord.Table_Name,
			string(refreshRequestRecord.Action),
		)
	}

	response := RowRefreshResponse{
		ID:               refreshRequestRecord.ID,
		RequestType:      string(refreshRequestRecord.RequestType),
		Action:           string(refreshRequestRecord.Action),
		TableName:        refreshRequestRecord.Table_Name,
		RowData:          json.RawMessage(refreshRequestRecord.RowData),
		RequestTimestamp: refreshRequestRecord.RequestTimestamp,
		// TODO: LTA-463
		// We'll put the pubsub specific fields here when the PubSub manager is implemented
		PubSubTopic:        refreshRequestRecord.PubSubTopic,
		PubSubMessageID:    refreshRequestRecord.PubSubMessageID,
		PubSubPublishedAt:  refreshRequestRecord.PubSubPublishedAt,
		PubSubStatus:       string(refreshRequestRecord.PubSubStatus),
		PubSubErrorMessage: refreshRequestRecord.PubSubErrorMessage,
		RetryCount:         refreshRequestRecord.RetryCount,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_Refresh_Table(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	var req TableRefreshRequest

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

	req.TableName = strings.TrimSpace(req.TableName)

	refreshRequestRecord := &CONFIG.RefreshRequest{
		RequestType: CONFIG.TableRequest,
		Table_Name:  req.TableName,
	}

	if err := DB.CreateRecord(r.Context(), s.db, refreshRequestRecord); err != nil {
		log.Err(err).Msg("Failed to create RefreshRequest record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			if s.metricsCollector != nil {
				s.metricsCollector.RecordRefreshRequestError(
					string(refreshRequestRecord.RequestType),
					refreshRequestRecord.Table_Name,
					"",
					"Database Errors",
				)
			}

			s.WebResponseConflictError(w, "RefreshRequest already exists.")
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					if s.metricsCollector != nil {
						s.metricsCollector.RecordRefreshRequestError(
							string(refreshRequestRecord.RequestType),
							refreshRequestRecord.Table_Name,
							"",
							"Validation Failures",
						)
					}

					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   parts[0],
						Message: parts[1],
					}})
					return
				}
			}

			if s.metricsCollector != nil {
				s.metricsCollector.RecordRefreshRequestError(
					string(refreshRequestRecord.RequestType),
					refreshRequestRecord.Table_Name,
					"",
					"Database Errors",
				)
			}

			s.WebResponseServerError(w, "Failed to create RefreshRequest record")
			return
		}
	}

	if s.metricsCollector != nil {
		s.metricsCollector.RecordRefreshRequest(
			string(refreshRequestRecord.RequestType),
			refreshRequestRecord.Table_Name,
			"",
		)
	}

	response := TableRefreshResponse{
		ID:               refreshRequestRecord.ID,
		RequestType:      string(refreshRequestRecord.RequestType),
		TableName:        refreshRequestRecord.Table_Name,
		RequestTimestamp: refreshRequestRecord.RequestTimestamp,
		// TODO: LTA-463
		// We'll put the pubsub specific fields here when the PubSub manager is implemented
		PubSubTopic:        refreshRequestRecord.PubSubTopic,
		PubSubMessageID:    refreshRequestRecord.PubSubMessageID,
		PubSubPublishedAt:  refreshRequestRecord.PubSubPublishedAt,
		PubSubStatus:       string(refreshRequestRecord.PubSubStatus),
		PubSubErrorMessage: refreshRequestRecord.PubSubErrorMessage,
		RetryCount:         refreshRequestRecord.RetryCount,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_Refresh_Status(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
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

	refreshRequestRecord, err := DB.GetRecordById[*CONFIG.RefreshRequest](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to get RefreshRequest record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to get RefreshRequest record")
			return
		}
	}

	response := RefreshStatusResponse{
		ID:                 refreshRequestRecord.ID,
		RequestType:        string(refreshRequestRecord.RequestType),
		Action:             string(refreshRequestRecord.Action),
		TableName:          refreshRequestRecord.Table_Name,
		RowData:            json.RawMessage(refreshRequestRecord.RowData),
		RequestTimestamp:   refreshRequestRecord.RequestTimestamp,
		UpdatedBy:          refreshRequestRecord.UpdatedBy,
		CreatedAt:          refreshRequestRecord.CreatedAt,
		UpdatedAt:          refreshRequestRecord.UpdatedAt,
		PubSubTopic:        refreshRequestRecord.PubSubTopic,
		PubSubMessageID:    refreshRequestRecord.PubSubMessageID,
		PubSubPublishedAt:  refreshRequestRecord.PubSubPublishedAt,
		PubSubStatus:       string(refreshRequestRecord.PubSubStatus),
		PubSubErrorMessage: refreshRequestRecord.PubSubErrorMessage,
		RetryCount:         refreshRequestRecord.RetryCount,
	}

	s.WebResponseOK(w, response)
}
