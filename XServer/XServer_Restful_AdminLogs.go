package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	"net/http"
	"time"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
)

type AdminLogsResponse struct {
	ID           string         `json:"id"`
	ActionType   string         `json:"action_type"`
	ActionSource string         `json:"action_source"`
	ActionData   datatypes.JSON `json:"action_data"`
	ActionResult string         `json:"action_result"`
	ActionError  string         `json:"action_error"`
	UpdatedBy    string         `json:"updated_by"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// Rest_AdminLogs_List handles GET /admin-logs/
// The endpoint returns a paginated list of admin log records along with the total count of records matching the search criteria.
// Supports filtering by action_type and action_result, with ordering by updated_at, action_type, or updated_by.
// The response includes action details, source information, data payload, results, errors, and timestamps for each record.
func (s *TranslationServer) Rest_AdminLogs_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"action_type", "action_result"},
		AllowedOrderCols:  []string{"updated_at", "action_type", "updated_by", "updated_at"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          250,
		DefaultLimit:      10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Error().Err(err).Msg("Malformed search parameters!")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	records, total, err := DB.GetRecords[*CONFIG.AdminLogs](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset)

	if err != nil {
		log.Error().Err(err).Msg("Failed to query admin logs")
		s.WebResponseServerError(w, "Failed to list admin log records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []AdminLogsResponse {
			out := make([]AdminLogsResponse, len(records))
			for i, adminLog := range records {
				out[i] = AdminLogsResponse{
					ID:           adminLog.ID,
					ActionType:   adminLog.ActionType,
					ActionSource: adminLog.ActionSource,
					ActionData:   adminLog.ActionData,
					ActionResult: adminLog.ActionResult,
					ActionError:  adminLog.ActionError,
					UpdatedBy:    adminLog.UpdatedBy,
					CreatedAt:    adminLog.CreatedAt,
					UpdatedAt:    adminLog.UpdatedAt,
				}
			}
			return out
		}(),
	}

	s.WebResponseOK(w, response)
}
