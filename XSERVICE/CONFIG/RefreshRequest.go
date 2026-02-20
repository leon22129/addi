package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type RefreshRequestType string
type RefreshRequestAction string
type PubSubStatus string

const (
	RowRequest   RefreshRequestType = "row"
	TableRequest RefreshRequestType = "table"
)

const (
	CreateAction RefreshRequestAction = "CREATE"
	UpdateAction RefreshRequestAction = "UPDATE"
	DeleteAction RefreshRequestAction = "DELETE"
)

const (
	PubSubPending   PubSubStatus = "pending"
	PubSubPublished PubSubStatus = "published"
	PubSubFailed    PubSubStatus = "failed"
)

var (
	tableNames = []string{
		"admin_logs",
		"all_countries",
		"asr_engine",
		"client",
		"country",
		"dialect",
		"directory",
		"language_map",
		"rbac_pages",
		"rbac_roles",
		"rbac_roles_detail",
		"rbac_user_login_logs",
		"rbac_users",
		"rbac_users_detail",
		"siptrunk",
		"subclient",
		"transcription_map",
		"translation_engine",
		"translation_map",
		"tts_engine",
		"vendor",
	}
)

type RefreshRequest struct {
	XSERVICE.Model   `json:"-" gorm:"-"`
	ID               string               `json:"id"                gorm:"column:id;type:char(36);not null;primaryKey"`
	RequestType      RefreshRequestType   `json:"request_type"      gorm:"column:request_type;not null;index"`
	Action           RefreshRequestAction `json:"action"            gorm:"column:action;index"`
	Table_Name       string               `json:"table_name"        gorm:"column:table_name;type:varchar(255);not null;index"`
	RowData          datatypes.JSON       `json:"row_data"          gorm:"column:row_data;type:json"`
	RequestTimestamp time.Time            `json:"request_timestamp" gorm:"column:request_timestamp;type:datetime(3);not null;index"`

	PubSubTopic        string       `json:"pubsub_topic"         gorm:"column:pubsub_topic;type:varchar(255)"`
	PubSubMessageID    string       `json:"pubsub_message_id"    gorm:"column:pubsub_message_id;type:varchar(36);index"`
	PubSubPublishedAt  time.Time    `json:"pubsub_published_at"  gorm:"column:pubsub_published_at;type:datetime(3);index"`
	PubSubStatus       PubSubStatus `json:"pubsub_status"        gorm:"column:pubsub_status;type:enum('pending','published','failed');not null;default:pending;index"`
	PubSubErrorMessage string       `json:"pubsub_error_message" gorm:"column:pubsub_error_message;type:text"`
	RetryCount         int          `json:"retry_count"          gorm:"column:retry_count;type:int;default:0"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index"`
}

// TableName specifies the name of the table in the database where RefreshRequest records are stored.
// It returns the table name as a string.
//
// Returns:
//
//	string - The name of the table
func (r *RefreshRequest) TableName() string {
	return "tbl_refresh_requests"
}

// GetID retrieves the UUID of the RefreshRequest record.
// It returns the ID of the record as a string.
//
// Returns:
//
//	string - UUID of the RefreshRequest record
func (r *RefreshRequest) GetID() string {
	return r.ID
}

// SetID sets the UUID for the RefreshRequest record and validates that the provided string is a valid UUID.
// If the UUID is invalid, an error is logged, and the ID is not set.
//
// Parameters:
//
//	id (string) - The UUID to set for the RefreshRequest record
//
// Returns:
//
//	error - An error if the UUID is invalid
func (r *RefreshRequest) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}
	r.ID = parsed.String()
}

// BeforeCreate is a GORM hook that runs before creating a new RefreshRequest record in the database.
// It performs the following actions:
//   - Generates a new UUID for the ID field if it's not already set.
//   - Sets the CreatedAt timestamp if RequestTimestamp is not already set.
//   - Validates the RequestType and Action fields by calling the validateRequest method.
//
// Parameters:
//
//	tx (*gorm.DB) - The database transaction
//
// Returns:
//
//	error - An error if any validation fails; otherwise, returns nil
func (r *RefreshRequest) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}

	if r.RequestTimestamp.IsZero() {
		r.RequestTimestamp = time.Now().UTC()
	}

	if r.PubSubPublishedAt.IsZero() {
		r.PubSubPublishedAt = time.Now().UTC()
	}

	if r.PubSubStatus == "" {
		r.PubSubStatus = PubSubPending
	}

	if r.PubSubPublishedAt.IsZero() {
		r.PubSubPublishedAt = time.Now().UTC()
	}

	return r.validateRequest()
}

// BeforeUpdate is a GORM hook that is triggered before an existing RefreshRequest record is updated.
// It performs following validation:
//    - It validates the action and table name by calling the validateRequest method.
//
// Parameters:
//     tx (*gorm.DB): The database transaction
//
// Returns:
//    An error if the validation fails; otherwise, returns nil
func (r *RefreshRequest) BeforeUpdate(tx *gorm.DB) error {
	return r.validateRequest()
}

// validateRequest performs all necessary validations for the RefreshRequest fields before processing the request.
// It checks the validity of the action and table name fields, and returns an error if any validation fails.
//
// Returns:
//
//	An error if any validation fails; otherwise, returns nil
func (r *RefreshRequest) validateRequest() error {
	if err := r.validateAction(); err != nil {
		return err
	}

	if err := r.validateTableName(); err != nil {
		return err
	}

	if err := r.validatePubSub(); err != nil {
		return err
	}

	return nil
}

// validateAction checks if the action is valid for the given request type.
// It ensures that:
//   - For RowRequest, the action is one of CREATE, UPDATE, or DELETE.
//   - For TableRequest, the action should not be set.
//
// Returns:
//
//	An error if the action is invalid; otherwise, returns nil
func (r *RefreshRequest) validateAction() error {
	switch r.RequestType {
	case RowRequest:
		if r.Action == "" {
			return fmt.Errorf("%saction:required for row requests", shared.HookErrorPrefix)
		}
		switch r.Action {
		case CreateAction, UpdateAction, DeleteAction:
			return nil
		default:
			return fmt.Errorf("%saction:'%s' is not valid for row request", shared.HookErrorPrefix, r.Action)
		}
	case TableRequest:
		if r.Action != "" {
			return fmt.Errorf("%saction:should not be set for table requests", shared.HookErrorPrefix)
		}
	default:
		return fmt.Errorf("%srequest_type:invalid request_type: %s", shared.HookErrorPrefix, r.RequestType)
	}
	return nil
}

// validateTableName checks if the table name provided in the request is valid.
// It ensures that the table name exists in the predefined list of valid tables.
//
// Returns:
//
//	An error if the table name is invalid; otherwise, returns nil
func (r *RefreshRequest) validateTableName() error {
	for _, validTable := range tableNames {
		if r.Table_Name == validTable {
			return nil
		}
	}
	return fmt.Errorf("%stable_name:'%s' is not valid", shared.HookErrorPrefix, r.Table_Name)
}

func (r *RefreshRequest) validatePubSub() error {
	if r.PubSubStatus != "" {
		switch r.PubSubStatus {
		case PubSubFailed, PubSubPending, PubSubPublished:
			return nil
		default:
			return fmt.Errorf("%spubsub_status:'%s' is not valid", shared.HookErrorPrefix, r.PubSubStatus)
		}
	}

	if r.PubSubTopic != "" {
		reTopic := regexp.MustCompile(`^projects/[a-zA-Z0-9_\-]+/topics/[a-zA-Z0-9_\-]+$`)
		if !reTopic.MatchString(r.PubSubTopic) {
			return fmt.Errorf("%spubsub_topic:'%s' is not valid", shared.HookErrorPrefix, r.PubSubTopic)
		}
	}

	if r.PubSubMessageID != "" {
		if parsed, err := uuid.Parse(r.PubSubMessageID); err != nil || parsed.Version() != 4 {
			return fmt.Errorf("%spubsub_message_id:must be valid UUIDv4", shared.HookErrorPrefix)
		}
	}

	if r.RetryCount > 10 || r.RetryCount < 0 {
		return fmt.Errorf("%sretry_count:must be between 0 and 10", shared.HookErrorPrefix)
	}

	return nil
}
