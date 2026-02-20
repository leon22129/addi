package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type MessageType string
type ProcessingStatus string

const (
	MessageTypeRefreshRequest MessageType = "refresh_request"
	MessageTypeConfigUpdate   MessageType = "config_update"
	MessageTypeTableReload    MessageType = "table_reload"
)

const (
	ProcessingStatusReceived   ProcessingStatus = "received"
	ProcessingStatusProcessing ProcessingStatus = "processing"
	ProcessingStatusCompleted  ProcessingStatus = "completed"
	ProcessingStatusFailed     ProcessingStatus = "failed"
	ProcessingStatusRetrying   ProcessingStatus = "retrying"
)

type MessageProcessingLog struct {
	XSERVICE.Model `json:"-" gorm:"-"`

	ID                    string           `json:"id"                      gorm:"column:id;type:char(36);not null;primaryKey"`
	MessageID             string           `json:"message_id"              gorm:"column:message_id;type:varchar(255);not null;index;uniqueIndex:udx_message_processing_log_message_id_deleted"`
	MessageType           MessageType      `json:"message_type"            gorm:"column:message_type;type:enum('refresh_request','config_update','table_reload');not null;index"`
	SystemName            string           `json:"system_name"             gorm:"column:system_name;type:varchar(100);not null"`
	ProcessingStatus      ProcessingStatus `json:"processing_status"       gorm:"column:processing_status;type:enum('received','processing','completed','failed','retrying');not null;default:received;index"`
	MessagePayload        datatypes.JSON   `json:"message_payload"         gorm:"column:message_payload;type:json;not null"`
	ProcessingStartedAt   *time.Time       `json:"processing_started_at"   gorm:"column:processing_started_at;type:datetime(3)"`
	ProcessingCompletedAt *time.Time       `json:"processing_completed_at" gorm:"column:processing_completed_at;type:datetime(3)"`
	ProcessingDurationMs  *int             `json:"processing_duration_ms"  gorm:"column:processing_duration_ms;type:int"`
	ErrorMessage          *string          `json:"error_message"           gorm:"column:error_message;type:text"`
	ErrorCode             *string          `json:"error_code"              gorm:"column:error_code;type:varchar(50)"`
	RetryCount            int              `json:"retry_count"             gorm:"column:retry_count;type:int;not null;default:0;index"`
	MaxRetries            int              `json:"max_retries"             gorm:"column:max_retries;type:int;not null;default:3"`
	CorrelationID         *string          `json:"correlation_id"          gorm:"column:correlation_id;type:varchar(255);index"`
	TenantID              *string          `json:"tenant_id"               gorm:"column:tenant_id;type:varchar(100);index"`

	CreatedBy string                `json:"created_by" gorm:"column:created_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null;index"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;index;uniqueIndex:udx_message_processing_log_message_id_deleted"`
}

func (mpl *MessageProcessingLog) TableName() string {
	return "tbl_message_processing_log"
}

func (mpl *MessageProcessingLog) GetID() string {
	return mpl.ID
}

func (mpl *MessageProcessingLog) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}

	mpl.ID = parsed.String()
}

func (mpl *MessageProcessingLog) BeforeCreate(tx *gorm.DB) error {
	if mpl.ID == "" {
		mpl.ID = uuid.New().String()
	}

	if err := mpl.validateRetryCount(); err != nil {
		return err
	}

	mpl.calcProcessingDuration()

	return nil
}

func (mpl *MessageProcessingLog) BeforeUpdate(tx *gorm.DB) error {
	if err := mpl.validateRetryCount(); err != nil {
		return err
	}

	mpl.calcProcessingDuration()
	return nil
}

func (mpl *MessageProcessingLog) validateRetryCount() error {
	if mpl.RetryCount > mpl.MaxRetries {
		return fmt.Errorf(shared.HookErrorPrefix + "retry_count:retry_count cannot exceed max_retries")
	}
	return nil
}

func (mpl *MessageProcessingLog) calcProcessingDuration() {
	if mpl.ProcessingStartedAt != nil && mpl.ProcessingCompletedAt != nil {
		duration := int(mpl.ProcessingCompletedAt.Sub(*mpl.ProcessingStartedAt).Milliseconds())
		mpl.ProcessingDurationMs = &duration
	}
}

func (mpl *MessageProcessingLog) ValidateProcessingStatusTransition(to ProcessingStatus) bool {
	allowed := map[ProcessingStatus][]ProcessingStatus{
		ProcessingStatusReceived:   {ProcessingStatusProcessing},
		ProcessingStatusProcessing: {ProcessingStatusCompleted, ProcessingStatusFailed, ProcessingStatusRetrying},
		ProcessingStatusRetrying:   {ProcessingStatusProcessing},
		ProcessingStatusFailed:     {ProcessingStatusRetrying},
	}

	if validTargets, ok := allowed[mpl.ProcessingStatus]; ok {
		for _, v := range validTargets {
			if to == v {
				return true
			}
		}
	}

	return false
}
