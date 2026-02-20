package XServer

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

var allEnvVars = map[string]string{
	"GCP_PROJECT_ID":        "test",
	"DEEPL_ACCOUNT_KEY":     "test",
	"MODERNMT_API_KEY":      "test",
	"AWS_ACCESS_KEY_ID":     "test",
	"AWS_REGION":            "test",
	"AWS_SECRET_ACCESS_KEY": "test",
	"MS_SPEECH_KEY":         "test",
	"MS_SPEECH_REGION":      "test",
}

func setEnv(vars map[string]string) {
	for k, v := range vars {
		os.Setenv(k, v)
	}
}

func unsetEnv(keys []string) {
	for _, k := range keys {
		os.Unsetenv(k)
	}
}

func TestLoadLocalSecrets_AllVarsSet(t *testing.T) {
	setEnv(allEnvVars)
	server := &TranslationServer{}
	err := server.Load_Local_Secrets_Into_Env()
	require.Nil(t, err)
}

func TestLoadLocalSecrets_MissingEachVar(t *testing.T) {
	for key := range allEnvVars {
		t.Run("Missing_"+key, func(t *testing.T) {
			temp := map[string]string{}
			for k, v := range allEnvVars {
				temp[k] = v
			}
			delete(temp, key)
			unsetEnv(secretKeys)
			setEnv(temp)

			server := &TranslationServer{}
			err := server.Load_Local_Secrets_Into_Env()
			require.NotNil(t, err)
			require.Contains(t, err.Error(), key)
		})
	}
}

func TestLoadLocalSecrets_EmptyValueFails(t *testing.T) {
	for key := range allEnvVars {
		t.Run("Empty_"+key, func(t *testing.T) {
			temp := map[string]string{}
			for k, v := range allEnvVars {
				if k == key {
					temp[k] = ""
				} else {
					temp[k] = v
				}
			}
			unsetEnv(secretKeys)
			setEnv(temp)

			server := &TranslationServer{}
			err := server.Load_Local_Secrets_Into_Env()
			require.NotNil(t, err)
			require.Contains(t, err.Error(), key)
		})
	}
}
