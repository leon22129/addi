package RBAC

import (
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type PageCreateRequest struct {
	PageName    string `json:"page_name" validate:"required,min_trimmed=1,max_trimmed=255"`
	IndexId     int    `json:"index_id" validate:"required"`
	Description string `json:"description" validate:"required,min_trimmed=1"`
	BitIndex    int64  `json:"bit_index" validate:"required"`
}

type PageUpdateRequest struct {
	PageName    *string `json:"page_name" validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	IndexId     *int    `json:"index_id" validate:"omitempty"`
	Description *string `json:"description" validate:"omitempty,min_trimmed=1"`
	BitIndex    *int64  `json:"bit_index" validate:"omitempty"`
}

type PageResponse struct {
	ID          string    `json:"id"`
	PageName    string    `json:"page_name"`
	IndexId     int       `json:"index_id"`
	Description string    `json:"description"`
	BitIndex    int64     `json:"bit_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Rest_RBAC_Page_Get retrieves a single page by ID
func (s *RBACController) Rest_RBAC_Page_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Page retrieval")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Get page from database
	page, err := db.GetRecordById[*RBAC_PAGES](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve page record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Page not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve page record")
			return
		}
	}

	// Build response
	response := PageResponse{
		ID:          page.ID,
		PageName:    page.PageName,
		IndexId:     page.IndexId,
		Description: page.Description,
		BitIndex:    page.BitIndex,
		CreatedAt:   page.CreatedAt,
		UpdatedAt:   page.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_Page_List retrieves a list of pages with filtering and pagination
func (s *RBACController) Rest_RBAC_Page_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"page_name",
			"index_id",
			"description",
			"bit_index",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"page_name",
			"index_id",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for page list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Execute search query with proper filtering
	pages, total, err := db.GetRecords[*RBAC_PAGES](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list page records")
		s.WebResponseServerError(w, "Failed to list page records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []PageResponse {
			responses := make([]PageResponse, len(pages))
			for i, page := range pages {
				responses[i] = PageResponse{
					ID:          page.ID,
					PageName:    page.PageName,
					IndexId:     page.IndexId,
					Description: page.Description,
					BitIndex:    page.BitIndex,
					CreatedAt:   page.CreatedAt,
					UpdatedAt:   page.UpdatedAt,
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

// Rest_RBAC_Page_Create creates a new page
func (s *RBACController) Rest_RBAC_Page_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Request struct
	var req PageCreateRequest

	// Bind request body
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

	// Normalize name
	req.PageName = strings.Join(strings.Fields(req.PageName), " ")

	// Build page model
	page := &RBAC_PAGES{
		PageName:    strings.TrimSpace(req.PageName),
		IndexId:     req.IndexId,
		Description: strings.TrimSpace(req.Description),
		BitIndex:    req.BitIndex,
	}

	// Validate page
	if err := page.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: page.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Create page in database
	if err := db.CreateRecord(r.Context(), s.db, page); err != nil {
		log.Err(err).Msg("Failed to create page record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Page with name '%s' already exists", page.PageName))
			return
		default:
			s.WebResponseServerError(w, "Failed to create page record")
			return
		}
	}

	// Build response
	response := PageResponse{
		ID:          page.ID,
		PageName:    page.PageName,
		IndexId:     page.IndexId,
		Description: page.Description,
		BitIndex:    page.BitIndex,
		CreatedAt:   page.CreatedAt,
		UpdatedAt:   page.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

// Rest_RBAC_Page_Update updates an existing page
func (s *RBACController) Rest_RBAC_Page_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Page update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Request struct
	var req PageUpdateRequest

	// Bind request body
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

	// Get existing page
	existingPage, err := db.GetRecordById[*RBAC_PAGES](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve page record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Page not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve page record")
			return
		}
	}

	updated := false

	// Update fields if provided
	if req.PageName != nil {
		existingPage.PageName = strings.TrimSpace(*req.PageName)
		updated = true
	}
	if req.IndexId != nil {
		existingPage.IndexId = *req.IndexId
		updated = true
	}
	if req.Description != nil {
		existingPage.Description = strings.TrimSpace(*req.Description)
		updated = true
	}
	if req.BitIndex != nil {
		existingPage.BitIndex = *req.BitIndex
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

	// Validate updated page
	if err := existingPage.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: existingPage.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Update page in database
	updatedPage, err := db.UpdateRecord(r.Context(), s.db, existingPage)
	if err != nil {
		log.Err(err).Msg("Failed to update page record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Page with name '%s' already exists", existingPage.PageName))
			return
		default:
			s.WebResponseServerError(w, "Failed to update page record")
			return
		}
	}

	// Build response
	response := PageResponse{
		ID:          updatedPage.ID,
		PageName:    updatedPage.PageName,
		IndexId:     updatedPage.IndexId,
		Description: updatedPage.Description,
		BitIndex:    updatedPage.BitIndex,
		CreatedAt:   updatedPage.CreatedAt,
		UpdatedAt:   updatedPage.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_Page_Delete deletes a page
func (s *RBACController) Rest_RBAC_Page_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Page delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Delete page from database
	if err := db.DeleteRecord[*RBAC_PAGES](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete page record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Page record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Page record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete page record")
			return
		}
	}

	log.Info().Str("id", id).Msg("Page record deleted successfully")
	s.WebResponseNoContent(w)
}
