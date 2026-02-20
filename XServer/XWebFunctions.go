package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/arl/statsviz"
	"github.com/golang-jwt/jwt/v5"
	router "github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

const (
	V1Header     = "/addi/v1/"
	JWTSecretKey = "your-secret-key"
)

// Role defines the set of permissions for a user.
// Each field is a bitmask where each bit corresponds to a page.
type Role struct {
	CanRead   int64
	CanCreate int64
	CanUpdate int64
	CanDelete int64
}

// Permission constants for use with management functions.
const (
	ActionRead   = "READ"
	ActionCreate = "CREATE"
	ActionUpdate = "UPDATE"
	ActionDelete = "DELETE"
)

// Permission constants using iota for automatic enumeration.
// We assign the first 4 bits to the CRUD operations.
const (
	READ   int64 = 1 << iota // 1 (0001)
	CREATE                   // 2 (0010)
	UPDATE                   // 4 (0100)
	DELETE                   // 8 (1000)
)

// JWTSecretKey is the secret key used to sign and verify JWT tokens.
var secretKey = []byte(JWTSecretKey)

// Page constants. We create a map to associate page names with their bit positions.
// We start shifting from 4 to leave the first 4 bits for CRUD permissions.
var PageBitPositions = make(map[string]int64)

// GrantPermission enables one or more actions for a specific page on a role.
// It modifies the role directly using a pointer.
func GrantPermission(role *Role, pageName string, actions ...string) error {
	pageBit, ok := PageBitPositions[pageName]
	if !ok {
		return fmt.Errorf("page '%s' not found", pageName)
	}

	for _, action := range actions {
		switch action {
		case ActionRead:
			role.CanRead |= pageBit
		case ActionCreate:
			role.CanCreate |= pageBit
		case ActionUpdate:
			role.CanUpdate |= pageBit
		case ActionDelete:
			role.CanDelete |= pageBit
		default:
			return fmt.Errorf("unknown action '%s'", action)
		}
	}
	return nil
}

// RevokePermission disables one or more actions for a specific page on a role.
// It uses the bitwise AND NOT operator (`&^`) to clear the specific bit.
func RevokePermission(role *Role, pageName string, actions ...string) error {
	pageBit, ok := PageBitPositions[pageName]
	if !ok {
		return fmt.Errorf("page '%s' not found", pageName)
	}

	for _, action := range actions {
		switch action {
		case ActionRead:
			role.CanRead &^= pageBit
		case ActionCreate:
			role.CanCreate &^= pageBit
		case ActionUpdate:
			role.CanUpdate &^= pageBit
		case ActionDelete:
			role.CanDelete &^= pageBit
		default:
			return fmt.Errorf("unknown action '%s'", action)
		}
	}
	return nil
}

// A list of all pages in the application.
var pages = []string{
	"asr_engines",
	"clients",
	"countrys",
	"all_countries",
	"dialects",
	"directorys",
	"language_maps",
	"siptrunks",
	"subclients",
	"translation_engines",
	"translation_maps",
	"tts-engine",
	"vendors",
	"vendor_models",
}

func extractToken(r *http.Request) string {
	bearer := r.Header.Get("Authorization")
	if bearer == "" || !strings.HasPrefix(bearer, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(bearer, "Bearer ")
}

type CustomClaims struct {
	Username    string `json:"username"`
	Permissions int64  `json:"permissions"`
	jwt.RegisteredClaims
}

func GenerateJWT(username string) (string, error) {
	claims := CustomClaims{
		Username:    username,
		Permissions: math.MaxInt64, // Of course set this properly
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func ValidateJWT(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// hasPermission checks if a given role has the required permission for a specific page.
//
// Parameters:
//   - rolePermission: The int64 representing the user's combined permissions.
//   - pageName: The string name of the page to check against (e.g., "user").
//   - requiredPermission: The CRUD permission required (e.g., READ, CREATE).
//
// Returns:
//   - bool: true if the user has the permission, false otherwise.
func hasPermission(rolePermission int64, pageName string, requiredPermission int64) bool {
	// 1. Get the bitmask for the requested page.
	pageBit, ok := PageBitPositions[pageName]
	if !ok {
		// If the page doesn't exist in our map, access is denied.
		return false
	}

	// 2. Combine the page bitmask and the required CRUD permission bitmask.
	requiredCheck := pageBit | requiredPermission

	// 3. Use bitwise AND to check if the user's role has ALL the required bits.
	// If (rolePermission & requiredCheck) == requiredCheck, it means all the
	// bits that are set in `requiredCheck` are also set in `rolePermission`.
	return (rolePermission & requiredCheck) == requiredCheck
}

// JWTMiddleware is a middleware function that authenticates requests based on JWT tokens.
func (x *TranslationServer) JWTMiddleware(next router.Handle) router.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps router.Params) {
		if !x.IsRBAC {
			next(w, r, ps)
			return
		}

		tokenString := extractToken(r)
		if tokenString == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		claims, err := ValidateJWT(tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// TODO: do a user check??? or GCP IAM Check

		// Check if token is expired
		if time.Now().UTC().Unix() > claims.RegisteredClaims.ExpiresAt.Unix() {
			log.Warn().Msg("Token expired")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Extract the page from the URL path after removing V1Header prefix
		// e.g., "/addi/v1/asr_engines" -> "asr_engines"
		urlPath := strings.TrimPrefix(r.URL.Path, V1Header)
		pathParts := strings.Split(strings.Trim(urlPath, "/"), "/")
		if len(pathParts) == 0 || pathParts[0] == "" {
			// Handle root path or invalid paths
			next(w, r, ps)
			return
		}
		// Extract the page name from the first path segment
		pageName := pathParts[0]

		var requiredPermission int64
		switch r.Method {
		case http.MethodGet:
			requiredPermission = READ
		case http.MethodPost:
			requiredPermission = CREATE
		case http.MethodPut, http.MethodPatch:
			requiredPermission = UPDATE
		case http.MethodDelete:
			requiredPermission = DELETE
		default:
			http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
			return
		}

		log.Printf("Checking permission for role on page '%s' with method '%s'", pageName, r.Method)

		if !hasPermission(claims.Permissions, pageName, requiredPermission) {
			log.Warn().Msgf("Access Denied for role on page '%s' with method '%s'", pageName, r.Method)
			http.Error(w, "Forbidden: You don't have permission for this action.", http.StatusForbidden)
			return
		}

		log.Info().Msgf("Access Granted for role on page '%s' with method '%s'", pageName, r.Method)

		// The token is valid, so proceed to the next handler
		next(w, r, ps)
	}
}

func ExampleSetPermissions() {
	// --- Define Roles using helper functions ---

	// Admin role: has all permissions on all pages.
	adminRole := Role{}
	for pageName := range PageBitPositions {
		GrantPermission(&adminRole, pageName, ActionRead, ActionCreate, ActionUpdate, ActionDelete)
	}

	// Editor role
	editorRole := Role{}
	// Editors can read everything.
	for pageName := range PageBitPositions {
		GrantPermission(&editorRole, pageName, ActionRead)
	}
	// And have specific extra permissions.
	GrantPermission(&editorRole, "user", ActionCreate)                   // Can create users
	GrantPermission(&editorRole, "messages", ActionUpdate, ActionDelete) // Can update and delete messages
	GrantPermission(&editorRole, "info", ActionUpdate)                   // Can update info

	// Viewer role: can only read a few specific pages.
	viewerRole := Role{}
	GrantPermission(&viewerRole, "logs", ActionRead)
	GrantPermission(&viewerRole, "dashboard", ActionRead)

	// Guest role: has no permissions.
	guestRole := Role{}
	guestRole.CanRead = 0
}

func Index(w http.ResponseWriter, r *http.Request, _ router.Params) {
	fmt.Fprint(w, "Welcome!\n")
	log.Info().Msg("Addi Root Web Called")
}

func Health(w http.ResponseWriter, r *http.Request, _ router.Params) {
	fmt.Fprint(w, "Healthy!\n")

	//log.Info().Msg("Health Check Web Called")
}

func MemStats(w http.ResponseWriter, r *http.Request, _ router.Params) {
	runtime.GC()
	stats := &runtime.MemStats{}
	runtime.ReadMemStats(stats)
	data, _ := json.MarshalIndent(stats, "", "  ")
	w.WriteHeader(200)
	w.Write(data)
}

func Unsupported(w http.ResponseWriter, r *http.Request, p router.Params) {
	fmt.Fprint(w, "Not Coded Yet!\n")
	w.WriteHeader(200)
}

func (x *TranslationServer) WebStart(port int) {

	// Dynamically assign a bit position to each page.
	// We start at bit 4, so we can have up to 60 pages (64-4).
	for i, page := range pages {
		if i >= 60 {
			// We have 64 bits in an int64. 4 are for CRUD. This is a safeguard.
			log.Error().Msg("Too many RBAC pages defined. Maximum is 60.")
		} else {
			PageBitPositions[page] = 1 << (i + 4)
		}
	}

	Router := router.New()

	Router.PanicHandler = x.PanicHandler

	routerWithMiddlewares := x.Use(Router, x.SetRESTHeaders, x.SetRequestContext, x.CheckContentType)

	Router.HandleOPTIONS = true
	Router.GlobalOPTIONS = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Access-Control-Request-Method") != "" {
			// Set CORS headers
			//header := w.Header()
			w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.Header().Add("Access-Control-Max-Age", "3600")
			w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")
			log.Info().Msg("OPTIONS Requested")
		}

		// Adjust status code to 204
		w.WriteHeader(http.StatusNoContent)
	})

	WebMaps["xlive.html"] = CONFIG.WebMap{
		WebMapUrl:      "xlive.html",
		WebMapResource: "resources/html/xlive.html",
		WebMapDesc:     "",
	}

	WebMaps["genesys"] = CONFIG.WebMap{
		WebMapUrl:      "genesys",
		WebMapResource: "resources/html/genesys.html",
		WebMapDesc:     "",
	}

	WebMaps["amn"] = CONFIG.WebMap{
		WebMapUrl:      "amn",
		WebMapResource: "resources/html/amn.html",
		WebMapDesc:     "",
	}

	WebMaps["calls"] = CONFIG.WebMap{
		WebMapUrl:      "calls",
		WebMapResource: "resources/html/calls.html",
		WebMapDesc:     "",
	}

	WebMaps["view"] = CONFIG.WebMap{
		WebMapUrl:      "view",
		WebMapResource: "resources/html/view.html",
		WebMapDesc:     "",
	}

	WebMaps["tap"] = CONFIG.WebMap{
		WebMapUrl:      "tap",
		WebMapResource: "resources/html/tap.html",
		WebMapDesc:     "",
	}

	WebMaps["ccaip_voice"] = CONFIG.WebMap{
		WebMapUrl:      "ccaip_voice",
		WebMapResource: "resources/html/ccaip_voice.html",
		WebMapDesc:     "",
	}

	WebMaps["Addi POC Logo.png"] = CONFIG.WebMap{
		WebMapUrl:      "Addi POC Logo.png",
		WebMapResource: "resources/images/Addi POC Logo.png",
		WebMapDesc:     "",
	}

	WebMaps["Addi POCRobot.png"] = CONFIG.WebMap{
		WebMapUrl:      "Addi POCRobot.png",
		WebMapResource: "resources/images/Addi POCRobot.png",
		WebMapDesc:     "",
	}

	WebMaps["Addi POCGrid.png"] = CONFIG.WebMap{
		WebMapUrl:      "Addi POCGrid.png",
		WebMapResource: "resources/images/Addi POCGrid.png",
		WebMapDesc:     "",
	}

	Router.GET("/", Index)
	Router.GET("/health", Health)
	Router.GET("/metrics", Metrics(promhttp.Handler()))
	// Client metrics routes
	Router.GET("/metrics/client/status", x.Web_ClientMetrics_Status)
	Router.POST("/metrics/client/refresh", x.Web_ClientMetrics_Refresh)
	Router.GET("/metrics/client/data", x.Web_ClientMetrics_Data)
	Router.POST("/metrics/client/start", x.Web_ClientMetrics_Start)
	Router.POST("/metrics/client/stop", x.Web_ClientMetrics_Stop)
	Router.GET("/metrics/client/config", x.Web_ClientMetrics_Config)
	// Network Performance metrics routes
	Router.GET("/metrics/network/status", x.Rest_NetworkMetrics_Status)
	Router.POST("/metrics/network/restart", x.Rest_NetworkMetrics_Restart)

	Router.GET("/mem", MemStats)
	Router.GET("/proxy/:Bucket/:Name", Proxy_Serve)

	Router.GET(V1Header+"transactions", x.Web_Transactions_Get)
	Router.GET(V1Header+"language/:Id", x.Web_Transaction_Language_Get)
	Router.GET(V1Header+"languages", x.Web_Transaction_Languages_Get)

	Router.PUT(V1Header+"language", x.Web_Transaction_Language_Put)

	Router.GET(V1Header+"transaction/:Id", x.Web_Transaction_Get)
	Router.GET(V1Header+"summary/:Id", x.Web_Transaction_Summarize)
	Router.GET(V1Header+"wrapup/:Id", x.Web_Transaction_Wrapup)

	Router.POST(V1Header+"transaction/create", x.Web_Transaction_Create)
	Router.GET(V1Header+"find/:ANI", x.Web_Transaction_Find)

	Router.POST(V1Header+"speak", x.Web_Transaction_Speak_Post)

	Router.GET("/live/:Id/ws", x.LiveServer.ServeWs)
	Router.GET("/live/:Id", x.Serve_WS_Page)

	Router.GET("/web/:Name", x.Web_Serve)

	Router.POST(V1Header+"csv", x.Web_Transaction_CSV)

	Router.POST(V1Header+"translate", x.Web_Transaction_Translate_Post)
	Router.GET(V1Header+"profiles", x.Web_Transaction_Profiles_Get)

	Router.POST(V1Header+"asr", x.Web_Transcript_ASR_Post)
	Router.POST(V1Header+"tts", x.Web_Transcript_TTS_Post)

	Router.POST(V1Header+"asr_engines", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_ASR_Create)))
	Router.GET(V1Header+"asr_engines", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_ASR_List)))
	// Router.GET(V1Header+"asr_engines/:Id", x.Rest_ASR_Get)
	Router.PUT(V1Header+"asr_engines/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_ASR_Update)))
	Router.DELETE(V1Header+"asr_engines/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_ASR_Delete)))

	Router.POST(V1Header+"clients", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Client_Create)))
	Router.GET(V1Header+"clients", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Client_List)))
	Router.GET(V1Header+"clients/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Client_Get)))
	Router.PUT(V1Header+"clients/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Client_Update)))
	Router.DELETE(V1Header+"clients/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Client_Delete)))

	Router.POST(V1Header+"countrys", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Country_Create)))
	Router.GET(V1Header+"countrys", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Country_List)))
	Router.GET(V1Header+"countrys/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Country_Get)))
	Router.DELETE(V1Header+"countrys/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Country_Delete)))

	Router.GET(V1Header+"all_countries", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_AllCountries_List)))
	Router.GET(V1Header+"all_countries/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_AllCountries_Get)))

	Router.POST(V1Header+"dialects", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Dialect_Create)))
	Router.GET(V1Header+"dialects", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Dialect_List)))
	Router.GET(V1Header+"dialects/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Dialect_Get)))
	Router.PUT(V1Header+"dialects/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Dialect_Update)))
	Router.DELETE(V1Header+"dialects/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Dialect_Delete)))

	Router.POST(V1Header+"directorys", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Directory_Create)))
	Router.GET(V1Header+"directorys", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Directory_List)))
	Router.GET(V1Header+"directorys/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Directory_Get)))
	Router.PUT(V1Header+"directorys/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Directory_Update)))
	Router.DELETE(V1Header+"directorys/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Directory_Delete)))

	Router.POST(V1Header+"language_maps", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_LanguageMaps_Create)))
	Router.GET(V1Header+"language_maps", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_LanguageMaps_List)))
	Router.GET(V1Header+"language_maps/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_LanguageMaps_Get)))
	Router.PUT(V1Header+"language_maps/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_LanguageMaps_Update)))
	Router.DELETE(V1Header+"language_maps/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_LanguageMaps_Delete)))

	Router.POST(V1Header+"siptrunks", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SIPTrunk_Create)))
	Router.GET(V1Header+"siptrunks", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SIPTrunk_List)))
	Router.PUT(V1Header+"siptrunks/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SIPTrunk_Update)))
	Router.DELETE(V1Header+"siptrunks/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SIPTrunk_Delete)))

	Router.POST(V1Header+"subclients", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SubClient_Create)))
	Router.GET(V1Header+"subclients", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SubClient_List)))
	Router.GET(V1Header+"subclients/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SubClient_Get)))
	Router.PUT(V1Header+"subclients/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SubClient_Update)))
	Router.DELETE(V1Header+"subclients/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_SubClient_Delete)))

	Router.POST(V1Header+"translation_engines", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_XEngine_Create)))
	Router.GET(V1Header+"translation_engines", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_XEngine_List)))
	// Router.GET(V1Header+"translation_engines/:Id", x.Rest_XEngine_Get)
	Router.PUT(V1Header+"translation_engines/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_XEngine_Update)))
	Router.DELETE(V1Header+"translation_engines/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_XEngine_Delete)))

	Router.POST(V1Header+"translation_maps", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TranslationMap_Create)))
	Router.GET(V1Header+"translation_maps", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TranslationMap_List)))
	Router.GET(V1Header+"translation_maps/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TranslationMap_Get)))
	Router.PUT(V1Header+"translation_maps/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TranslationMap_Update)))
	Router.DELETE(V1Header+"translation_maps/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TranslationMap_Delete)))

	Router.POST(V1Header+"tts-engine", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TTSEngine_Create)))
	Router.GET(V1Header+"tts-engine", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TTSEngine_List)))
	Router.GET(V1Header+"tts-engine/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TTS_Get)))
	Router.PUT(V1Header+"tts-engine/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TTSEngine_Update)))
	Router.DELETE(V1Header+"tts-engine/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_TTSEngine_Delete)))

	Router.POST(V1Header+"vendors", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Vendor_Create)))
	Router.GET(V1Header+"vendors", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Vendor_List)))
	Router.GET(V1Header+"vendors/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Vendor_Get)))
	Router.PUT(V1Header+"vendors/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Vendor_Update)))
	Router.DELETE(V1Header+"vendors/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Vendor_Delete)))

	Router.POST(V1Header+"message_processing_log", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_MessageProcessingLog_Create)))
	Router.GET(V1Header+"message_processing_log", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_MessageProcessingLog_List)))
	Router.GET(V1Header+"message_processing_log/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_MessageProcessingLog_Get)))
	Router.PUT(V1Header+"message_processing_log/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_MessageProcessingLog_Update)))
	Router.DELETE(V1Header+"message_processing_log/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_MessageProcessingLog_Delete)))

	Router.GET(V1Header+"refresh/status/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Refresh_Status)))
	Router.POST(V1Header+"refresh/table", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Refresh_Table)))
	Router.POST(V1Header+"refresh/row", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_Refresh_Row)))

	Router.GET(V1Header+"vendor_models", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_VendorModel_List)))
	Router.POST(V1Header+"vendor_models", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_VendorModel_Create)))
	Router.DELETE(V1Header+"vendor_models/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_VendorModel_Delete)))
	Router.PUT(V1Header+"vendor_models/:Id", x.MetricsMiddleware(x.JWTMiddleware(x.Rest_VendorModel_Update)))

	Router.GET(V1Header+"admin-logs", x.Rest_AdminLogs_List)

	if x.RBACHandler != nil {
		x.RBACHandler.RegisterHandlers(V1Header, Router)
		x.RBACHandler.RegisterPages("", Router)
	}

	log.Info().Msgf("Open http://localhost:%d in the browser", port)

	ps := ":" + strconv.Itoa(port)
	ps2 := ":" + strconv.Itoa(port+1)

	serverMuxB := http.NewServeMux()
	statsviz.Register(serverMuxB)

	go func() {
		log.Info().Int("port", port+1).Msgf("Statistics Watch: http://%s:%d/debug/statsviz/#", x.Config.MaskIPAddress, (port + 1))
		log.Info().Int("port", port+1).Msgf("Statistics Watch: http://%s:%d/debug/statsviz/#", x.Config.LocalIPAddress, (port + 1))

		log.Fatal().Err(http.ListenAndServe(ps2, serverMuxB))
	}()

	log.Fatal().Err(http.ListenAndServe(ps, routerWithMiddlewares))

	log.Warn().Msgf("Server Ended on port: %d", port)

}

func Metrics(h http.Handler) router.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps router.Params) {
		// Check if metrics are enabled
		if !metricsEnabled {
			// Return 503 Service Unavailable if metrics endpoint is disabled
			writeMetricsError(w, "Service Unavailable", "Metrics endpoint is disabled", []WebErrorDetail{
				{
					Field:   "metrics_enabled",
					Message: "Metrics collection is disabled by configuration",
				},
			}, http.StatusServiceUnavailable)
			return
		}

		// Handle potential errors from metrics system
		defer func() {
			if r := recover(); r != nil {
				log.Error().Interface("panic", r).Msg("Metrics system failure")
				// Return 500 Internal Server Error if metrics system fails
				writeMetricsError(w, "Internal Server Error", "Metrics system failure", []WebErrorDetail{
					{
						Field:   "metrics_system",
						Message: "Internal error occurred while retrieving metrics",
					},
				}, http.StatusInternalServerError)
			}
		}()

		// Check service performance metrics specifically
		if !servicePerformanceMetricsEnabled {
			log.Debug().Msg("Service performance metrics are disabled")
		}

		// Serve metrics using the standard Prometheus handler
		h.ServeHTTP(w, r)
	}
}

func SVWS(h http.Handler) router.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps router.Params) {
		h.ServeHTTP(w, r)
	}
}
