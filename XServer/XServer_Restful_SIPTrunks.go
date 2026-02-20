package XServer

import (
	"Translator/XSERVICE/CONFIG"
	CONFIGQUERY "Translator/XSERVICE/CONFIG/QUERY"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"strings"
	"time"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.SIPTrunk
// SIP Trunk

// SIPTrunkCreateRequest
type SIPTrunkCreateRequest struct {
	TrunkName           string `json:"name"                 validate:"required,min_trimmed=1,max_trimmed=255"`
	SubClientID         string `json:"subclient_id"         validate:"required,uuid"`
	RemoteIP            string `json:"remote_ip"            validate:"required,ipv4"`
	RemotePort          int    `json:"remote_port"          validate:"required,gte=0,lte=65535"`
	User                string `json:"user"                 validate:"max_trimmed=255"`
	Password            string `json:"password"             validate:"max_trimmed=255"`
	DefaultANI          string `json:"default_ani"          validate:"required,min_trimmed=1,max_trimmed=255"`
	Enabled             *bool  `json:"enabled"              validate:"required"`
	Realm               string `json:"realm"                validate:"max_trimmed=255"`
	Domain              string `json:"domain"               validate:"max_trimmed=255"`
	TrunkPort           int    `json:"trunk_port"           validate:"gte=0,lte=65535"`
	OptionInterval      int    `json:"option_interval"      validate:"gte=0"`
	RequireRegistration *bool  `json:"require_registration" validate:"required"`
	IsDirect            *bool  `json:"is_direct"            validate:"required"`
	ParentCode          string `json:"parent_code"          validate:"max_trimmed=255"`
	SBCGroupID          int    `json:"sbc_group_id"         validate:"gte=0"`
	TenantID            string `json:"tenant_id"            validate:"max_trimmed=255"`
	TransactionHeader   string `json:"transaction_header"   validate:"max_trimmed=255"`
}

// SIPTrunkUpdateRequest
type SIPTrunkUpdateRequest struct {
	TrunkName           *string `json:"name"                 validate:"omitempty,required,min_trimmed=1,max_trimmed=255"`
	SubClientID         *string `json:"subclient_id"         validate:"omitempty,required,uuid"`
	RemoteIP            *string `json:"remote_ip"            validate:"omitempty,required,ipv4"`
	RemotePort          *int    `json:"remote_port"          validate:"omitempty,required,gte=0,lte=65535"`
	User                *string `json:"user"                 validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
	Password            *string `json:"password"             validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
	DefaultANI          *string `json:"default_ani"          validate:"omitempty,required,min_trimmed=1,max_trimmed=255"`
	Enabled             *bool   `json:"enabled"              validate:"omitempty,required"`
	Realm               *string `json:"realm"                validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
	Domain              *string `json:"domain"               validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
	TrunkPort           *int    `json:"trunk_port"           validate:"omitempty,gte=0,lte=65535"`
	OptionInterval      *int    `json:"option_interval"      validate:"omitempty,gte=0"`
	RequireRegistration *bool   `json:"require_registration" validate:"omitempty,required"`
	IsDirect            *bool   `json:"is_direct"            validate:"omitempty,required"`
	ParentCode          *string `json:"parent_code"          validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
	SBCGroupID          *int    `json:"sbc_group_id"         validate:"omitempty,gte=0"`
	TenantID            *string `json:"tenant_id"            validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
	TransactionHeader   *string `json:"transaction_header"   validate:"omitempty,eq=|min_trimmed=1,max_trimmed=255"`
}

// SIPTrunkResponse
type SIPTrunkResponse struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	SubClientID         string    `json:"subclient_id"`
	RemoteIP            string    `json:"remote_ip"`
	RemotePort          int       `json:"remote_port"`
	User                string    `json:"user"`     // NOTE: We need to obfuscate this or remove in the response.
	Password            string    `json:"password"` // NOTE: We need to obfuscate this or remove in the response.
	DefaultANI          string    `json:"default_ani"`
	Enabled             bool      `json:"enabled"`
	Realm               string    `json:"realm"`
	Domain              string    `json:"domain"`
	TrunkPort           int       `json:"trunk_port"`
	OptionInterval      int       `json:"option_interval"`
	RequireRegistration bool      `json:"require_registration"`
	IsDirect            bool      `json:"is_direct"`
	ParentCode          string    `json:"parent_code"`
	SBCGroupID          int       `json:"sbc_group_id"`
	TenantID            string    `json:"tenant_id"`
	TransactionHeader   string    `json:"transaction_header"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	SubclientName       string    `json:"subclient_name"`
	ClientID            string    `json:"client_id"`
	ClientName          string    `json:"client_name"`
}

// Rest_SIPTrunk_Create handles the creation of a new SIP Trunk record
// If successful, it returns a SIPTrunkResponse with the details of the created record.
// If there are any errors during the process, it sends an appropriate HTTP response.
// Parameters:
// w (http.ResponseWriter) - The response writer to send the response
// r (*http.Request) - The HTTP request containing the SIP Trunk creation data
// params (router.Params) - The URL parameters from the request
// Returns: void
// - void: Sends an HTTP response but does not return any value directly.
func (s *TranslationServer) Rest_SIPTrunk_Create(w http.ResponseWriter, r *http.Request, params router.Params) {
	var req SIPTrunkCreateRequest

	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind SIPTrunk JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
		default:
			s.WebResponseServerError(w, "Failed to parse JSON request")
		}
		return
	}

	// Trim string fields
	req.SubClientID = strings.TrimSpace(req.SubClientID)
	req.TrunkName = strings.TrimSpace(req.TrunkName)
	req.RemoteIP = strings.TrimSpace(req.RemoteIP)
	req.User = strings.TrimSpace(req.User)
	req.Password = strings.TrimSpace(req.Password)
	req.DefaultANI = strings.TrimSpace(req.DefaultANI)
	// New fields
	req.Realm = strings.TrimSpace(req.Realm)
	req.Domain = strings.TrimSpace(req.Domain)
	req.ParentCode = strings.TrimSpace(req.ParentCode)
	req.TenantID = strings.TrimSpace(req.TenantID)
	req.TransactionHeader = strings.TrimSpace(req.TransactionHeader)

	// Prepare model
	record := &CONFIG.SIPTrunk{
		SubClientID:         req.SubClientID,
		TrunkName:           req.TrunkName,
		RemoteIP:            req.RemoteIP,
		RemotePort:          req.RemotePort,
		User:                req.User,
		Password:            req.Password,
		DefaultANI:          req.DefaultANI,
		Enabled:             *req.Enabled,
		Realm:               req.Realm,
		Domain:              req.Domain,
		TrunkPort:           req.TrunkPort,
		OptionInterval:      req.OptionInterval,
		RequireRegistration: *req.RequireRegistration,
		IsDirect:            *req.IsDirect,
		ParentCode:          req.ParentCode,
		SBCGroupID:          req.SBCGroupID,
		TenantID:            req.TenantID,
		TransactionHeader:   req.TransactionHeader,
	}

	// Check duplicate name
	if err := DB.CreateRecord(r.Context(), s.db, record); err != nil {
		log.Err(err).Msg("Failed to create SIPTrunk record")
		dbErr := shared.ParseDBError(err)

		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("SIP trunk with name %s already exists", req.TrunkName))
			return
		default:
			errMsg := dbErr.Err.Error()
			if strings.HasPrefix(errMsg, shared.HookErrorPrefix) {
				payload := strings.TrimPrefix(errMsg, shared.HookErrorPrefix)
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
			s.WebResponseServerError(w, "Failed to create SIP trunk record: "+dbErr.Err.Error())
			return
		}
	}
	// Success
	resp := SIPTrunkResponse{
		ID:                  record.ID,
		SubClientID:         record.SubClientID,
		Name:                record.TrunkName,
		RemoteIP:            record.RemoteIP,
		RemotePort:          record.RemotePort,
		User:                record.User,
		Password:            record.Password,
		DefaultANI:          record.DefaultANI,
		Enabled:             record.Enabled,
		Realm:               record.Realm,
		Domain:              record.Domain,
		TrunkPort:           record.TrunkPort,
		OptionInterval:      record.OptionInterval,
		RequireRegistration: record.RequireRegistration,
		IsDirect:            record.IsDirect,
		ParentCode:          record.ParentCode,
		SBCGroupID:          record.SBCGroupID,
		TenantID:            record.TenantID,
		TransactionHeader:   record.TransactionHeader,
		CreatedAt:           record.CreatedAt,
		UpdatedAt:           record.UpdatedAt,
	}
	s.WebResponseCreated(w, resp)
	log.Info().Msgf("Created SIPTrunk: %s", record.ID)
}

// Rest_SIPTrunk_Update updates an existing Rest_SIPTrunk record
// It validates the request, updates the record in the database, and returns the updated record
// parameters:
// - w (http.ResponseWriter): The HTTP response writer
// - r (*http.Request): The HTTP request containing the Rest_SIPTrunk data
// - ps (router.Params): The URL parameters containing the Id of the Rest_SIPTrunk to update
// returns:  It writes the response to the HTTP response writer
func (s *TranslationServer) Rest_SIPTrunk_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID format for SIP Trunk ID")
		s.WebResponseValidationError(w, []WebErrorDetail{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}})
		return
	}

	var req SIPTrunkUpdateRequest
	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind SIPTrunk update JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
		default:
			s.WebResponseServerError(w, "Failed to parse update request")
		}
		return
	}

	existing, err := DB.GetRecordById[*CONFIG.SIPTrunk](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to retrieve SIPTrunk record")
		dbErr := shared.ParseDBError(err)
		if dbErr.Type == shared.ErrRecordNotFound {
			s.WebResponseResourceNotFound(w)
		} else {
			s.WebResponseServerError(w, "Failed to retrieve SIP trunk")
		}
		return
	}
	updated := false
	updateIfPresentString := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}
	//Adding this - specifically for trunk port
	updateIntIfPresentInt := func(field *int, target *int) {
		if field != nil {
			*target = *field
			updated = true
		}
	}
	//adding this - specifically for enabled
	updateBoolIfPresentBool := func(field *bool, target *bool) {
		if field != nil {
			*target = *field
			updated = true
		}
	}

	updateIfPresentString(req.SubClientID, &existing.SubClientID)
	updateIfPresentString(req.TrunkName, &existing.TrunkName)
	updateIfPresentString(req.RemoteIP, &existing.RemoteIP)
	updateIntIfPresentInt(req.RemotePort, &existing.RemotePort)
	updateIfPresentString(req.User, &existing.User)
	updateIfPresentString(req.Password, &existing.Password)
	updateIfPresentString(req.DefaultANI, &existing.DefaultANI)
	updateBoolIfPresentBool(req.Enabled, &existing.Enabled)
	updateIfPresentString(req.Realm, &existing.Realm)
	updateIfPresentString(req.Domain, &existing.Domain)
	updateIntIfPresentInt(req.TrunkPort, &existing.TrunkPort)
	updateIntIfPresentInt(req.OptionInterval, &existing.OptionInterval)
	updateBoolIfPresentBool(req.RequireRegistration, &existing.RequireRegistration)
	updateBoolIfPresentBool(req.IsDirect, &existing.IsDirect)
	updateIfPresentString(req.ParentCode, &existing.ParentCode)
	updateIntIfPresentInt(req.SBCGroupID, &existing.SBCGroupID)
	updateIfPresentString(req.TenantID, &existing.TenantID)
	updateIfPresentString(req.TransactionHeader, &existing.TransactionHeader)

	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}
	//save
	record, err := DB.UpdateRecord(r.Context(), s.db, existing)
	if err != nil {
		log.Err(err).Str("id", id).Msg("Failed to update SIPTrunk record")
		dbErr := shared.ParseDBError(err)

		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w,
				fmt.Sprintf("SIP trunk with name %s already exists", existing.TrunkName))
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
			s.WebResponseServerError(w, "Failed to update SIP trunk record: "+dbErr.Err.Error())
		}
		return
	}

	resp := SIPTrunkResponse{
		ID:                  record.ID,
		SubClientID:         record.SubClientID,
		Name:                record.TrunkName,
		RemoteIP:            record.RemoteIP,
		RemotePort:          record.RemotePort,
		User:                record.User,
		Password:            record.Password,
		DefaultANI:          record.DefaultANI,
		Enabled:             record.Enabled,
		Realm:               record.Realm,
		Domain:              record.Domain,
		TrunkPort:           record.TrunkPort,
		OptionInterval:      record.OptionInterval,
		RequireRegistration: record.RequireRegistration,
		IsDirect:            record.IsDirect,
		ParentCode:          record.ParentCode,
		SBCGroupID:          record.SBCGroupID,
		TenantID:            record.TenantID,
		TransactionHeader:   record.TransactionHeader,
		CreatedAt:           record.CreatedAt,
		UpdatedAt:           record.UpdatedAt,
	}
	s.WebResponseOK(w, resp)
	log.Info().Msgf("Updated SIPTrunk: %s", record.ID)
}

// Rest_SIPTrunk_DElete deletes an existing Rest_SIPTrunk record
// It takes the ID of the SIPTrunk as a URL parameter
// It validates the ID and checks if the record exists in the database
// If the record exists, it deletes it and returns a 204 No Content response
// If the record does not exist, it returns a 404 Not Found response
// If there is a server error, it returns a 500 Internal Server Error response
// Parameters:
// - w: http.ResponseWriter - The response writer to send the response
// - r: *http.Request - The HTTP request containing the ID of the SIPTrunk to delete
// Returns:- None
func (s *TranslationServer) Rest_SIPTrunk_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Warn().Err(err).Str("id", id).Msg("Invalid UUID format for SIP Trunk delete request")
		s.WebResponseValidationError(w, []WebErrorDetail{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}})
		return
	}

	//Deleting SIPTrunk record
	if err := DB.DeleteRecord[*CONFIG.SIPTrunk](r.Context(), s.db, id); err != nil {
		log.Err(err).Str("id", id).Msg("Failed to delete SIPTrunk record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("SIP Trunk cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete SIP trunk record")
		}
		return
	}

	s.WebResponseNoContent(w)
	log.Info().Str("id", id).Msg("Deleted SIPTrunk")
}

// Rest_SIPTrunk_List retrieves a list of SIP Trunks based on the provided query parameters
// It validates the query parameters, fetches the records from the database,
// and returns the list of SIP Trunks in the response
// Parameters:
// - w: http.ResponseWriter - The response writer to send the response
// - r: *http.Request - The HTTP request containing the query parameters
// Returns: - None: It writes the response to the HTTP response writer
func (s *TranslationServer) Rest_SIPTrunk_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	// 1) configure what columns can be searched and ordered
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"id",
			"client.id",
			"subclient_id",
			"trunk_name",
			"remote_ip",
			"remote_port",
			"user",
			"default_ani",
			"enabled",
			"realm",
			"domain",
			"is_direct",
			"parent_code",
			"sbc_group_id",
			"tenant_id",
			"require_registration",
			"option_interval",
			"transaction_header",
			"created_at",
			"updated_at",
			"updated_by",
		},

		AllowedOrderCols: []string{
			"id",
			"subclient_id",
			"trunk_name",
			"remote_ip",
			"remote_port",
			"user",
			"default_ani",
			"enabled",
			"realm",
			"domain",
			"is_direct",
			"parent_code",
			"sbc_group_id",
			"tenant_id",
			"require_registration",
			"option_interval",
			"transaction_header",
			"created_at",
			"updated_at",
			"updated_by",
			"client_name",
			"subclient_name",
		},

		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse SIPTrunk search parameters")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	stq := &CONFIGQUERY.SIPTrunkQuery{}

	trunks, total, err := DB.GetCustomRecords[*CONFIGQUERY.SIPTrunkQuery](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
		stq.GetJoins(),
		stq.GetSelectColumns(),
	)

	if err != nil {
		log.Err(err).Msg("Failed to list SIP trunk records")
		s.WebResponseServerError(w, "Failed to list SIP trunk records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []SIPTrunkResponse {
			out := make([]SIPTrunkResponse, len(trunks))
			for i, t := range trunks {
				out[i] = SIPTrunkResponse{
					ID:                  t.ID,
					SubClientID:         t.SubClientID,
					Name:                t.TrunkName,
					RemoteIP:            t.RemoteIP,
					RemotePort:          t.RemotePort,
					User:                t.User,
					Password:            t.Password,
					DefaultANI:          t.DefaultANI,
					Enabled:             t.Enabled,
					Realm:               t.Realm,
					Domain:              t.Domain,
					TrunkPort:           t.TrunkPort,
					OptionInterval:      t.OptionInterval,
					RequireRegistration: t.RequireRegistration,
					IsDirect:            t.IsDirect,
					ParentCode:          t.ParentCode,
					SBCGroupID:          t.SBCGroupID,
					TenantID:            t.TenantID,
					TransactionHeader:   t.TransactionHeader,
					CreatedAt:           t.CreatedAt,
					UpdatedAt:           t.UpdatedAt,
					ClientID:            t.ClientID,
					ClientName:          t.ClientName,
					SubclientName:       t.SubClientName,
				}
			}
			return out
		}(),
	}

	s.WebResponseOK(w, response)
	log.Info().Int64("total", total).Int("count", len(trunks)).Msg("SIPTrunk list retrieved successfully")
}
