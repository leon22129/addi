package CONFIG

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogFileConfig_Validation(t *testing.T) {
	tests := []struct {
		name    string
		config  LogFileConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: LogFileConfig{
				LogMaxTotalSize:    "100MB",
				LogMaxFileSize:     "10MB",
				LogRetentionDays:   30,
				LogLevel:           "info",
				LogFilenamePattern: "%Y-%m-%d.log",
			},
			wantErr: false,
		},
		{
			name: "invalid LogMaxTotalSize < LogMaxFileSize",
			config: LogFileConfig{
				LogMaxTotalSize:    "5MB",
				LogMaxFileSize:     "10MB",
				LogRetentionDays:   30,
				LogLevel:           "info",
				LogFilenamePattern: "%Y-%m-%d.log",
			},
			wantErr: true,
		},
		{
			name: "invalid LogRetentionDays",
			config: LogFileConfig{
				LogMaxTotalSize:    "100MB",
				LogMaxFileSize:     "10MB",
				LogRetentionDays:   -5,
				LogLevel:           "info",
				LogFilenamePattern: "%Y-%m-%d.log",
			},
			wantErr: true,
		},
		{
			name: "invalid LogLevel",
			config: LogFileConfig{
				LogMaxTotalSize:    "100MB",
				LogMaxFileSize:     "10MB",
				LogRetentionDays:   30,
				LogLevel:           "invalid",
				LogFilenamePattern: "%Y-%m-%d.log",
			},
			wantErr: true,
		},
		{
			name: "invalid LogFilenamePattern",
			config: LogFileConfig{
				LogMaxTotalSize:    "100MB",
				LogMaxFileSize:     "10MB",
				LogRetentionDays:   30,
				LogLevel:           "info",
				LogFilenamePattern: "logfile",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validation()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
