package RBAC

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/golang-jwt/jwt/v5"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

var (
	//go:embed resources
	res     embed.FS
	WebMaps = map[string]CONFIG.WebMap{}
)

type RBACController struct {
	Validate      *validator.Validate
	ValidateTrans ut.Translator

	RES *embed.FS

	db DB.DBInterface
}

// Setup initializes the RBAC controller with database migrations, web mappings,
// validators, and ensures at least one admin user exists in the system.
func (s *RBACController) Setup() {
	s.RES = &res

	WebMaps[""] = CONFIG.WebMap{
		WebMapUrl:      "",
		WebMapResource: "resources/html/index.html",
		WebMapDesc:     "",
	}

	WebMaps["index.html"] = CONFIG.WebMap{
		WebMapUrl:      "index.html",
		WebMapResource: "resources/html/index.html",
		WebMapDesc:     "",
	}

	WebMaps["pages.html"] = CONFIG.WebMap{
		WebMapUrl:      "pages.html",
		WebMapResource: "resources/html/pages.html",
		WebMapDesc:     "",
	}

	WebMaps["roles.html"] = CONFIG.WebMap{
		WebMapUrl:      "roles.html",
		WebMapResource: "resources/html/roles.html",
		WebMapDesc:     "",
	}

	WebMaps["users.html"] = CONFIG.WebMap{
		WebMapUrl:      "users.html",
		WebMapResource: "resources/html/users.html",
		WebMapDesc:     "",
	}

	WebMaps["pages.js"] = CONFIG.WebMap{
		WebMapUrl:      "pages.js",
		WebMapResource: "resources/js/pages.js",
		WebMapDesc:     "",
	}

	WebMaps["roles.js"] = CONFIG.WebMap{
		WebMapUrl:      "roles.js",
		WebMapResource: "resources/js/roles.js",
		WebMapDesc:     "",
	}

	WebMaps["users.js"] = CONFIG.WebMap{
		WebMapUrl:      "users.js",
		WebMapResource: "resources/js/users.js",
		WebMapDesc:     "",
	}

	// Validator Package
	en := en.New()
	uni := ut.New(en, en)
	s.Validate = validator.New(validator.WithRequiredStructEnabled())
	s.ValidateTrans, _ = uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(s.Validate, s.ValidateTrans)
	s.ValidatorSetup()

	s.db.AutoMigrate(&RBAC_PAGES{})
	s.db.AutoMigrate(&RBAC_ROLES{})
	s.db.AutoMigrate(&RBAC_ROLES_DETAIL{})
	s.db.AutoMigrate(&RBAC_USERS{})
	s.db.AutoMigrate(&RBAC_USERS_DETAIL{})
	s.db.AutoMigrate(&RBAC_USER_LOGIN_LOGS{})

	s.Check_For_Users()
}

// Check_For_Users verifies if any users exist in the database and creates
// a default admin user with maximum permissions if none are found.
func (s *RBACController) Check_For_Users() {
	// Create a context for database operations
	ctx := context.Background()

	// Count the number of users in the database
	whereClause := []map[string]interface{}{}
	_, total, err := DB.GetRecords[*RBAC_USERS](
		ctx,
		s.db,
		whereClause,
		"",
		1,
		0,
	)

	if err != nil {
		log.Error().Err(err).Msg("Error checking for users")
		return
	}

	// If no users exist, create an admin user
	if total == 0 {
		log.Info().Msg("No users found. Creating admin user...")

		// Encrypt the password "admin"
		encryptedPassword, err := s.EncryptPassword("admin")
		if err != nil {
			log.Error().Err(err).Msg("Error encrypting admin password")
			return
		}

		// Create the admin user with maximum permissions
		adminUser := &RBAC_USERS{
			Username:     "admin",
			EmailAddress: "admin@example.com",
			Password:     encryptedPassword,
			Permissions:  math.MaxInt64, // Maximum value of Int64
		}

		// Insert the admin user into the database
		if err := DB.CreateRecord(ctx, s.db, adminUser); err != nil {
			log.Error().Err(err).Msg("Error creating admin user")
			return
		}

		log.Info().Msg("Admin user created successfully")
	}
}

// RegisterHandlers registers all RBAC API routes with the given router.
// It sets up endpoints for pages, roles, role details, users, user details, and user status management.
func (s *RBACController) RegisterHandlers(header string, Router *router.Router) {

	header = header + "auth/"

	// RBAC routes
	Router.POST(header+"login", s.HandleLogin)

	Router.POST(header+"pages", s.Rest_RBAC_Page_Create)
	Router.GET(header+"pages", s.Rest_RBAC_Page_List)
	Router.GET(header+"pages/:Id", s.Rest_RBAC_Page_Get)
	Router.PUT(header+"pages/:Id", s.Rest_RBAC_Page_Update)
	Router.DELETE(header+"pages/:Id", s.Rest_RBAC_Page_Delete)

	Router.POST(header+"roles", s.Rest_RBAC_Role_Create)
	Router.GET(header+"roles", s.Rest_RBAC_Role_List)
	Router.GET(header+"roles/:Id", s.Rest_RBAC_Role_Get)
	Router.PUT(header+"roles/:Id", s.Rest_RBAC_Role_Update)
	Router.DELETE(header+"roles/:Id", s.Rest_RBAC_Role_Delete)

	Router.POST(header+"roles_detail", s.Rest_RBAC_RoleDetail_Create)
	Router.GET(header+"roles_detail", s.Rest_RBAC_RoleDetail_List)
	Router.GET(header+"roles_detail/:Id", s.Rest_RBAC_RoleDetail_Get)
	Router.PUT(header+"roles_detail/:Id", s.Rest_RBAC_RoleDetail_Update)
	Router.DELETE(header+"roles_detail/:Id", s.Rest_RBAC_RoleDetail_Delete)

	Router.POST(header+"users", s.Rest_RBAC_User_Create)
	Router.GET(header+"users", s.Rest_RBAC_User_List)
	Router.GET(header+"users/:Id", s.Rest_RBAC_User_Get)
	Router.PUT(header+"users/:Id", s.Rest_RBAC_User_Update)
	Router.PUT(header+"users/:Id/status", s.Rest_RBAC_User_Status_Update)
	Router.DELETE(header+"users/:Id", s.Rest_RBAC_User_Delete)
	Router.POST(header+"users/:Id/reset-password", s.Rest_RBAC_User_ResetPassword)

	Router.POST(header+"users_detail", s.Rest_RBAC_UserDetail_Create)
	Router.GET(header+"users_detail", s.Rest_RBAC_UserDetail_List)
	Router.GET(header+"users_detail/:Id", s.Rest_RBAC_UserDetail_Get)
	Router.PUT(header+"users_detail/:Id", s.Rest_RBAC_UserDetail_Update)
	Router.DELETE(header+"users_detail/:Id", s.Rest_RBAC_UserDetail_Delete)
}

// RegisterPages registers web page serving routes for the RBAC authentication interface.
func (s *RBACController) RegisterPages(header string, Router *router.Router) {

	Router.GET(header+"/webauth/:Name", s.Web_Serve)
	Router.GET(header+"/webauth", s.Web_Serve)
}

// Web_Serve handles web resource requests by extracting the name parameter and delegating to Web_Serve_Resource.
func (s *RBACController) Web_Serve(w http.ResponseWriter, r *http.Request, p router.Params) {

	name := p.ByName("Name")
	s.Web_Serve_Resource(name, w, r, p)
}

// Web_Serve_Resource serves static web resources (HTML, CSS, JS, images) for the RBAC interface.
// It handles content type detection and serves both binary and text resources appropriately.
func (s *RBACController) Web_Serve_Resource(name string, w http.ResponseWriter, r *http.Request, p router.Params) {

	log.Info().Str("name", name).Msgf("Web Serve Entry")

	log.Info().Str("requestURI", r.RequestURI).
		Str("url", r.URL.String()).
		Str("raw", r.URL.RawQuery).
		Msgf("Web Serve Entry")

	if p != nil {
		for _, v := range p {
			log.Info().Str("key", v.Key).
				Str("value", v.Value).
				Msg("Web Serve Entry - Param")
		}
	}

	var binary = false
	if strings.Contains(name, ".css") {
		w.Header().Set("Content-Type", "text/css")
	} else if strings.Contains(name, ".png") {
		w.Header().Set("Content-Type", "image/png")
		// log.Printf("Binary: true")
		binary = true
	} else if strings.Contains(name, ".js") {
		log.Printf("Javascript File: %s", name)
		w.Header().Set("Content-Type", "text/javascript")
		//log.Printf("Javascript: true")
		binary = true
	} else {
		w.Header().Set("Content-Type", "text/html")
	}

	pageMap, ok := WebMaps[name]
	if !ok {
		log.Info().Msgf("page %s not found in pages cache...", name)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	page := pageMap.WebMapResource

	if binary {
		data, _ := s.RES.ReadFile(page)
		log.Info().Msgf("Read File: %s, Size: %d", page, len(data))
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	} else {

		tpl, err := template.ParseFS(s.RES, page)
		if err != nil {
			log.Info().Msgf("page %s failed template...", page)
			log.Error().Msg(err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		data := map[string]interface{}{
			"userAgent": r.UserAgent(),
		}
		if err := tpl.Execute(w, data); err != nil {
			return
		}
	}

}

// EncryptPassword encrypts a password using AES-256-GCM
func (s *RBACController) EncryptPassword(password string) (string, error) {
	// AES-256 requires a 32-byte key
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// GCM is a mode of operation for symmetric key cryptographic block ciphers
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Create a nonce
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Encrypt the data
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(password), nil)

	// Return base64 encoded string
	return base64.StdEncoding.EncodeToString(append(key, ciphertext...)), nil
}

// ComparePasswords compares an encrypted password with a plain text password
func (s *RBACController) ComparePasswords(encryptedPassword, plainPassword string) (bool, error) {
	// Decode the base64 string
	data, err := base64.StdEncoding.DecodeString(encryptedPassword)
	if err != nil {
		return false, err
	}

	// Extract the key (first 32 bytes) and the ciphertext
	if len(data) <= 32 {
		return false, errors.New("invalid encrypted password format")
	}
	key := data[:32]
	ciphertext := data[32:]

	// Create a new cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return false, err
	}

	// Create a GCM instance
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return false, err
	}

	// Get the nonce size
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return false, errors.New("ciphertext too short")
	}

	// Extract the nonce and the actual ciphertext
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Decrypt the data
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return false, err
	}

	// Compare the decrypted password with the plain text password
	return string(plaintext) == plainPassword, nil
}

// HandleLogin handles the POST request for login attempts
func (s *RBACController) HandleLogin(w http.ResponseWriter, r *http.Request, _ router.Params) {
	// Set content type
	w.Header().Set("Content-Type", "application/json")

	// Parse the login request
	var loginRequest RBAC_Login
	if err := s.WebBindJSONRequest(r, &loginRequest); err != nil {
		// Handle validation errors
		var validationErrors *WebFieldValidationErrors
		var malformedRequest *WebMalformedRequestError

		if errors.As(err, &validationErrors) {
			s.WebResponseValidationError(w, validationErrors.Details)
			return
		}

		if errors.As(err, &malformedRequest) {
			s.WebResponseMalformedRequest(w, malformedRequest.Message)
			return
		}

		// Handle other errors
		log.Error().Err(err).Msg("Error parsing login request")
		s.WebResponseServerError(w, "Error processing login request")
		return
	}

	// Find the user by username
	whereClause := []map[string]interface{}{
		{"username = ?": loginRequest.UserName},
	}

	// Use the DB package to get records
	foundUsers, _, err := DB.GetRecords[*RBAC_USERS](
		r.Context(),
		s.db,
		whereClause,
		"",
		1,
		0,
	)

	if err != nil || len(foundUsers) == 0 {
		log.Error().Err(err).Str("username", loginRequest.UserName).Msg("User not found")
		s.WebResponseResourceNotFound(w)
		return
	}

	user := foundUsers[0]

	// Check if user account is active
	if !user.IsActive {
		log.Warn().Str("username", loginRequest.UserName).Msg("Login attempt by inactive user")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprintf(w, `{"error":"Forbidden","message":"Account is inactive. Please contact administrator."}`)
		return
	}

	// Compare passwords using the ComparePasswords function
	passwordMatch, err := s.ComparePasswords(user.Password, loginRequest.Password)
	if err != nil {
		log.Error().Err(err).Msg("Error comparing passwords")
		s.WebResponseServerError(w, "Error processing login request")
		return
	}

	if !passwordMatch {
		// Return 403 Forbidden if passwords don't match
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprintf(w, `{"error":"Forbidden","message":"Invalid credentials"}`)
		return
	}

	// Return 200 OK if all passes
	tokens, err := s.GenerateJWT(user.ID, user.Username, user.Permissions)
	//tokens, err := s.GenerateJWT(loginRequest.UserName, user.Permissions)
	if err != nil {
		log.Error().Err(err).Msg("Error generating JWT token")
		s.WebResponseServerError(w, "Error generating authentication token")
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(tokens))
}

type CustomClaims struct {
	UserID      string `json:"user_id"`
	Username    string `json:"username"`
	Permissions int64  `json:"permissions"`
	jwt.RegisteredClaims
}

const (
	JWTSecretKey = "your-secret-key"
)

var (
	secretKey = []byte(JWTSecretKey)
)

func (s *RBACController) GenerateJWT(userID, username string, permissions int64) (string, error) {
	claims := CustomClaims{
		UserID:      userID,
		Username:    username,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func (s *RBACController) SetDB(db DB.DBInterface) {
	s.db = db
}

// validatePasswordStrength validates password complexity requirements
// parameters:- fl: validator.FieldLevel - The field level validation context
// Returns:- bool - true if the password meets the complexity requirements, false otherwise
func validatePasswordStrength(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 8 || len(password) > 128 {
		return false
	}

	// Must contain at least one uppercase letter
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	// Must contain at least one lowercase letter
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	// Must contain at least one number
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	// Must contain at least one special character
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// GetClaimsFromRequest extracts JWT claims from the Authorization header.
// If the Authorization header is not present or does not contain a valid Bearer token, it returns an error.
// If the token is invalid, it returns an error indicating that the token is invalid.
// This function is used to extract user information from the JWT token in the request header.
// parameters:- r *http.Request - The HTTP request containing the Authorization header
// Returns:- (*CustomClaims, error) - The extracted claims or an error if the token is invalid or missing
func (s *RBACController) GetClaimsFromRequest(r *http.Request) (*CustomClaims, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, errors.New("authorization header required")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader { // No "Bearer " prefix found
		return nil, errors.New("bearer token format required")
	}

	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
