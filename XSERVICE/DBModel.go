package XSERVICE

type Model interface {
	//*CONFIG.ASRProfile | *CONFIG.Client
	TableName() string // Method to get the table name
	GetID() string     // Method to get the Id of a model
	SetID(id string)   // Method to set the Id of a model
}
