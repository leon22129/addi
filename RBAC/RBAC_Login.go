package RBAC

// RBAC_Login represents the login request structure
type RBAC_Login struct {
	UserName   string `json:"username" validate:"required"`
	Password   string `json:"password" validate:"required"`
	SourceHost string `json:"source_host" validate:"required"`
	Realm      string `json:"realm" validate:"required"`
}
