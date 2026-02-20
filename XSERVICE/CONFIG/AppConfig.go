package CONFIG

type AppConfig struct {
	UseSecretMgr bool   `json:"useSecretMgr"`
	UseDB        bool   `json:"use_db"`
	DBIP         string `json:"db_ip"`
	DBPort       string `json:"db_port"`
	DBUser       string `json:"db_user"`
	DBPass       string `json:"db_pass"`
	DBSchema     string `json:"db_schema"`

	MaskIPAddress   string `json:"MaskIPAddress"`
	LocalIPAddress  string `json:"LocalIPAddress"`
	LocalPort       int    `json:"LocalPort"`
	ListenIPAddress string `json:"ListenIPAddress"`

	GCPProjectID string `json:"GCP_PROJECT_ID"`
	SecretName   string `json:"SECRET_NAME"`

	// PubSub configuration
	PubSub struct {
		Provider              string `json:"provider"`
		ProjectID             string `json:"project_id"`
		TopicPrefix           string `json:"topic_prefix"`
		SubscriptionPrefix    string `json:"subscription_prefix"`
		MaxRetries            int    `json:"max_retries"`
		RetryDelaySeconds     int    `json:"retry_delay_seconds"`
		ReceiveTimeoutSeconds int    `json:"receive_timeout_seconds"`
		MaxConcurrentHandlers int    `json:"max_concurrent_handlers"`
	} `json:"pubsub"`
}
