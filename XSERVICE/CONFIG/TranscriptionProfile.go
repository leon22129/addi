package CONFIG

import "Translator/XSERVICE"

type TranscriptionProfile struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string   `json:"id" gorm:"primaryKey"`
	Email          string   `json:"email,omitempty" gorm:"email"`
	Bucket         string   `json:"bucket,omitempty" gorm:"bucket"`
	SummaryBucket  string   `json:"summary_bucket,omitempty" gorm:"summary_bucket"`
	Scripts        []string `json:"-" gorm:"-"`
	Enabled        bool     `json:"enabled,omitempty" gorm:"enabled"`
}

func (u *TranscriptionProfile) TableName() string {
	return "transcription_map" // Customize if needed
}

func (u *TranscriptionProfile) GetID() string {
	return u.ID
}

func (u *TranscriptionProfile) SetID(id string) {
	u.ID = id
}
