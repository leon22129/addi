package XServer

import (
	"Translator/XSERVICE/API"
	"Translator/XSERVICE/ASR"
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/LLM"
	"Translator/XSERVICE/TOOLS"
	XSCRIPT "Translator/XSERVICE/TRANSCRIPTION"
	"Translator/XSERVICE/TRANSLATION"
	"Translator/XSERVICE/TTS"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-audio/wav"
	"github.com/google/uuid"
	"github.com/zaf/g711"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// WebError for error response..
type WebError struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}

// WriteWebError writes an error response as a JSON payload to the given http.ResponseWriter
//
// Parameter:
//   - w: http.ResponseWriter - the response writer where the error response is sent
//   - code: int - the HTTP status code to be sent in the response can be any valid HTTP status code
//   - msg: string - error message describing the error
//   - details: ...map[string]string - will provide additional details about the error - I'm trying to show field-specific errors here..
//
// Returns:  error response directly to w -http.ResponseWriter                                                                                                                                                  htt
func (s *TranslationServer) WriteWebError(w http.ResponseWriter, code int, msg string, details ...map[string]string) {
	//adding var for details
	var d map[string]string
	if len(details) > 0 {
		d = details[0]
	}
	response := WebError{
		Error:   msg,
		Details: d,
	}
	w.WriteHeader(code)
	data, _ := json.MarshalIndent(response, "", "  ")
	w.Write(data)
}

func (s *TranslationServer) Serve_WS_Page(w http.ResponseWriter, r *http.Request, params router.Params) {
	tid := params.ByName("Id")
	log.Info().Str("tid", tid).Msg("Serving Live Transcription Client")
	s.Web_Serve_Resource("xlive.html", w, r, params)
}

func (s *TranslationServer) Web_Serve_Resource(name string, w http.ResponseWriter, r *http.Request, p router.Params) {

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

func (s *TranslationServer) Web_Serve(w http.ResponseWriter, r *http.Request, p router.Params) {

	name := p.ByName("Name")
	s.Web_Serve_Resource(name, w, r, p)
}

func (s *TranslationServer) Get_Agent_Leg(t *CONFIG.Transaction) (string, *XServerDialog) {
	id := t.GetAgentLeg()
	var call *XServerDialog

	if id != "" {
		call = s.Calls[id]
	}

	return id, call
}

func (s *TranslationServer) Get_Caller_Leg(t *CONFIG.Transaction) (string, *XServerDialog) {
	id := t.GetCallerLeg()
	var call *XServerDialog

	if id != "" {
		call = s.Calls[id]
	}

	return id, call
}

func (s *TranslationServer) Web_Transaction_Find(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	ani := params.ByName("ANI")
	var found *CONFIG.Transaction

	for k, v := range Transactions {
		for _, v2 := range v.ActiveCalls {
			if v2.From == ani {
				found = v
				log.Info().
					Str("key", k).
					Str("ani", ani).
					Msg("Found transaction")
			}
		}
	}

	if found == nil {
		log.Info().
			Str("ani", ani).
			Msg("Did not find transaction")
		s.WriteWebError(w, 404, "Transaction Not Found")
		return
	}

	data, _ := json.MarshalIndent(found, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transactions_Get(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	data, _ := json.MarshalIndent(Transactions, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Summarize(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")
	name := id + ".json"

	getData, err := TOOLS.GetFromBucket_Google("", "xserver_demo", name)
	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed retrieving transcript")
		s.WriteWebError(w, 404, "Transaction Not Found")
		return
	}

	stg := string(getData)
	SLM := &LLM.GeminiPro{}
	//XS.SLM.Init("pro", "vre-project-245203", "gemini-1.5-pro-001", "Google", "", 1000000)
	SLM.Init("flash", "vre-project-245203", "gemini-2.0-flash-001", "Google", "", 1000000)
	SLM.InitPrivate()

	prompt := "You are a professional QA Transcription agent.  Please summarize the following transcription using the English language: " + stg
	response, _, err := SLM.Predict(prompt)
	if err != nil {
		response = "An error occurred while attempting to summarize: " + err.Error()
	}

	data := []byte(response)
	//data, _ := json.MarshalIndent(response, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Wrapup(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")
	name := id + ".json"

	getData, err := TOOLS.GetFromBucket_Google("", "xserver_demo", name)
	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed retrieving transcript")
		s.WriteWebError(w, 404, "Transaction Not Found")
		return
	}

	stg := string(getData)
	SLM := &LLM.GeminiPro{}
	//XS.SLM.Init("pro", "vre-project-245203", "gemini-1.5-pro-001", "Google", "", 1000000)
	SLM.Init("flash", "vre-project-245203", "gemini-2.0-flash-001", "Google", "", 1000000)
	SLM.InitPrivate()

	//prompt := "You are a professional QA Transcription agent.  Please summarize the following transcription using the English language: " + stg

	prompt := "You are a professional QA Transcription agent.  Please provide a detailed SUMMARY of the english transcription and Answer the following the questions. (1) What was the purpose of the call? (2) What would be a generic topic we can file this call under? (3) Was the clients request answered / resolved? (4) If it was resolved, was it to the clients satisfaction? (YES/NO) (5) Was the agent/nurse empathetic to the needs of the client? (YES/NO) (6) On a scale from 1-10 how was the overall emopathy, tone, and performance of the agent/nurse? (7) In your qualified opinion was there anything you would advise the agent/nurse to do differently?  Text: " + stg

	response, _, err := SLM.Predict(prompt)
	if err != nil {
		response = "An error occurred while attempting to summarize: " + err.Error()
	}

	data := []byte(response)
	//data, _ := json.MarshalIndent(response, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Post(w http.ResponseWriter, r *http.Request, params router.Params) {
	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	ctx := r.Context()

	Record := &CONFIG.CallInfo{}
	err := json.NewDecoder(r.Body).Decode(Record)

	if err != nil {
		log.Error().Err(err).Msg("Error decoding CallInfo")
		s.badRequestResponse(ctx, w, err)
		return
	}

	w.WriteHeader(200)
}

func (s *TranslationServer) Web_Transaction_Get(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")
	transaction := Transactions[id]

	if transaction == nil {
		s.WriteWebError(w, 404, "Transaction Not Found", nil)
		return
	}

	data, _ := json.MarshalIndent(transaction, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Language_Get(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")

	log.Info().Str("tid", id).Msg("WEB Transaction Language GET")

	transaction := Transactions[id]
	if transaction == nil {
		s.WriteWebError(w, 404, "Transaction Not Found", nil)
		log.Warn().Str("tid", id).Msg("WEB Transaction Language GET - Not Found")
		return
	}

	agentid, agent_call := s.Get_Agent_Leg(transaction)
	callerid, caller_call := s.Get_Caller_Leg(transaction)

	log.Info().Str("tid", id).Str("person", callerid).Str("agent", agentid).Msg("WEB Transaction Language GET")

	agentLanguage := ""
	callerLanguage := ""

	if caller_call != nil {
		callerLanguage = caller_call.PipelineA.LocalLanguage.Dialect_Id
	}

	if agent_call != nil {
		agentLanguage = agent_call.PipelineA.LocalLanguage.Dialect_Id
	}

	response := API.APILanguage{
		TransactionId: id,
		Agent:         agentLanguage,
		Caller:        callerLanguage,
	}

	data, _ := json.MarshalIndent(response, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Languages_Get(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	log.Info().Msg("WEB Transaction Languages GET")

	data, _ := json.MarshalIndent(Tables.LanguageMaps, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Language_Put(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	api_request := &API.APILanguage{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(api_request)
	if err != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		//w.WriteHeader(http.StatusBadRequest)
		log.Warn().Msg("Failed to Decode Body Web_Transaction_Language_Put")
		return
	}

	id := api_request.TransactionId
	log.Info().Str("tid", id).Msg("WEB Transaction Language PUT")

	transaction := Transactions[id]
	if transaction == nil {
		http.Error(w, "Resource Not Found", http.StatusNotFound)
		log.Warn().Str("tid", id).Msg("WEB Transaction Language PUT - Not Found")
		return
	}

	agentid, agent_call := s.Get_Agent_Leg(transaction)
	callerid, caller_call := s.Get_Caller_Leg(transaction)
	worked := true

	if len(transaction.ActiveCalls) == 1 {
		// In a loop back situation
		log.Info().Str("tid", id).Str("person", callerid).Msg("WEB Transaction Language PUT -- LOOPBACK CALL")

		aLang := caller_call.PipelineA.LocalLanguage.ID
		cLang := api_request.Caller

		if len(cLang) == 0 && caller_call != nil {
			cLang = caller_call.PipelineA.LocalLanguage.ID
		}

		if caller_call != nil && cLang != "" {
			worked = caller_call.PipelineA.Set_Both_bykey(aLang, cLang)
			if worked {
				log.Info().Str("tid", id).Str("local", cLang).Str("target", aLang).Msg("WEB Transaction Language - Caller Language Change")
			} else {
				log.Error().Str("tid", id).Str("local", cLang).Str("target", aLang).Msg("WEB Transaction Language - FAILED Caller Language Change")
			}
			xxxLangRequest.WithLabelValues(cLang, vm_host).Add(1)
		}

	} else {
		log.Info().Str("tid", id).Str("person", callerid).Str("agent", agentid).Msg("WEB Transaction Language PUT")

		aLang := api_request.Agent
		cLang := api_request.Caller

		if len(aLang) == 0 && agent_call != nil {
			aLang = agent_call.PipelineA.LocalLanguage.ID
		}

		if len(cLang) == 0 && caller_call != nil {
			cLang = caller_call.PipelineA.LocalLanguage.ID
		}

		if agent_call != nil && aLang != "" {
			worked = agent_call.PipelineA.Set_Both_bykey(aLang, cLang)
			if worked {
				log.Info().Str("tid", id).Str("local", aLang).Str("target", cLang).Msg("WEB Transaction Language - Agent Language Change")
			} else {
				log.Error().Str("tid", id).Str("local", aLang).Str("target", cLang).Msg("WEB Transaction Language - FAILED Agent Language Change")
			}
			xxxLangRequest.WithLabelValues(aLang, vm_host).Add(1)
		}

		if caller_call != nil && cLang != "" {
			worked = caller_call.PipelineA.Set_Both_bykey(cLang, aLang)
			if worked {
				log.Info().Str("tid", id).Str("local", cLang).Str("target", aLang).Msg("WEB Transaction Language - Caller Language Change")
			} else {
				log.Error().Str("tid", id).Str("local", cLang).Str("target", aLang).Msg("WEB Transaction Language - FAILED Caller Language Change")
			}
			xxxLangRequest.WithLabelValues(cLang, vm_host).Add(1)
		}

	}

	if !worked {
		w.WriteHeader(http.StatusFailedDependency)
	} else {
		w.WriteHeader(200)
	}

}

func (s *TranslationServer) Web_Transaction_Speak_Post(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	api_request := &API.APISpeak{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(api_request)
	if err != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		//w.WriteHeader(http.StatusBadRequest)
		log.Warn().Msg("Failed to Decode Body Web_Transaction_Speak_Post")
		return
	}

	id := api_request.TransactionId
	log.Info().Str("tid", id).Msg("WEB Transaction Speak POST")

	transaction := Transactions[id]
	if transaction == nil {
		w.WriteHeader(http.StatusNotFound)
		log.Warn().Str("tid", id).Msg("WEB Transaction Speak POST - Not Found")
		return
	}

	callid := ""
	var call *XServerDialog

	var opcall *XServerDialog

	party := strings.ToLower(api_request.Party)
	switch party {
	case "caller":

		callid, call = s.Get_Caller_Leg(transaction)
		_, opcall = s.Get_Agent_Leg(transaction)

	case "agent":
		callid, call = s.Get_Agent_Leg(transaction)
		_, opcall = s.Get_Caller_Leg(transaction)

	default:
		w.WriteHeader(http.StatusBadRequest)
	}

	log.Info().Str("tid", id).Str("callid", callid).Str("text", api_request.Text).Bool("exists", call != nil).Msg("WEB API Speak Text")

	translated := ""
	original := api_request.Text
	toSpeak := api_request.Text
	if call != nil {
		if api_request.Translate {
			err, translated = opcall.PipelineA.SessionTRANSLATE.Translate(api_request.Text)
			if err != nil {
				log.Warn().Err(err)
				w.WriteHeader(501)
				return
			} else {
				toSpeak = translated
				ss := opcall.PipelineA.SessionTRANSLATE.SourceL()
				t := opcall.PipelineA.SessionTRANSLATE.TargetL()
				log.Info().Str("tid", id).Str("callid", callid).Str("source", ss).Str("target", t).Str("translated", toSpeak).Msg("Translate the requested WEB Speak")
			}
		}
		if api_request.CancelPlaying == true {
			call.SessionBridge.Connections[call.SessionConn.LocalConnection].LocalBytes.Truncate(0)
		}
		call.AddisonSpeak(toSpeak)

		if party == "caller" {
			opcall.PipelineA.AddTranscription(original, translated)
		} else {
			call.PipelineA.AddTranscription(original, translated)
		}
	}

	w.WriteHeader(200)

}

func (s *TranslationServer) Web_Transaction_CSV(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	bodyString := string(bodyBytes)

	id, err := processChatCSV(bodyString, "http://127.0.0.1/addi/v1/translate")

	if err != nil {
		log.Error().Msg(err.Error())
		w.WriteHeader(501)
	} else {
		log.Info().Str("tid", id).Msg("Processed CSV")
		bid := []byte(id)
		w.Write(bid)
		w.WriteHeader(200)
	}
}

// processChatCSV processes a CSV string, generates a unique job Id,
// parses the CSV, and sends each row's data to a translation API endpoint.
// It returns the unique job Id and an error if any part of the process fails.
func processChatCSV(csvData string, apiEndpoint string) (string, error) {
	// 1. Create a unique Id for this job
	jobID := uuid.New().String()
	log.Info().Msgf("Starting processing job with Id: %s", jobID)

	// 2. Parse the string which is the CSV content
	// Use strings.NewReader to treat the string as an io.Reader for the csv package
	reader := csv.NewReader(strings.NewReader(csvData))
	reader.TrimLeadingSpace = true // Handle potential leading spaces in fields

	// Optional: Configure CSV reader if needed (e.g., different delimiter)
	// reader.Comma = ';'

	// Define a basic HTTP client
	// For production, consider configuring timeouts
	client := &http.Client{
		Timeout: 30 * time.Second, // Example timeout
	}

	rowNum := 0 // Keep track of row number for error reporting
	for {
		rowNum++
		record, err := reader.Read()
		if err == io.EOF {
			// End of file reached successfully
			break
		}
		if err != nil {
			// Handle CSV parsing errors
			return jobID, fmt.Errorf("error parsing CSV on row %d: %w", rowNum, err)
		}

		// Validate number of columns (expecting 3)
		if len(record) < 3 {
			log.Info().Msgf("Skipping row %d: expected 3 columns, got %d: %v", rowNum, len(record), record)
			continue // Or return an error: return jobID, fmt.Errorf("invalid CSV row %d: expected 3 columns, got %d", rowNum, len(record))
		}

		// Extract data from the record
		chatText := strings.TrimSpace(record[0])
		chatParty := strings.TrimSpace(record[1])
		profileID := strings.TrimSpace(record[2])

		// Create the request payload struct
		apiRequestData := &API.APITranslateReq{
			TransactionId: jobID,     // Use the same job Id for all rows in this batch
			Text:          chatText,  // First column
			Party:         chatParty, // Second column
			Profile:       profileID, // Third column
		}

		// Marshal the struct into JSON bytes
		jsonData, err := json.Marshal(apiRequestData)
		if err != nil {
			// Handle JSON marshalling errors
			return jobID, fmt.Errorf("error marshalling JSON for row %d: %w", rowNum, err)
		}

		// 3. Post to the public API for each line of the CSV
		log.Info().Msgf("Sending row %d to API: %s", rowNum, string(jsonData))

		req, err := http.NewRequest("POST", apiEndpoint, bytes.NewBuffer(jsonData))
		if err != nil {
			return jobID, fmt.Errorf("error creating HTTP request for row %d: %w", rowNum, err)
		}
		req.Header.Set("Content-Type", "application/json")
		// Add any other required headers here, e.g., authentication
		// req.Header.Set("Authorization", "Bearer YOUR_API_KEY")

		resp, err := client.Do(req)
		if err != nil {
			// Handle network or API connection errors
			return jobID, fmt.Errorf("error sending POST request for row %d to %s: %w", rowNum, apiEndpoint, err)
		}

		// Ensure the response body is closed even if errors occur later
		// Use a temporary variable to capture the response body for potential error reading
		responseBody := resp.Body

		// Check the HTTP status code
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			// Read the response body for more details if the API provides them
			bodyBytes, readErr := io.ReadAll(responseBody)
			bodyString := ""
			if readErr == nil {
				bodyString = string(bodyBytes)
			}
			responseBody.Close() // Close body after reading or if read fails
			return jobID, fmt.Errorf("API request failed for row %d with status code %d. Response: %s", rowNum, resp.StatusCode, bodyString)
		}

		// Close the response body if the request was successful
		responseBody.Close()
		log.Info().Msgf("Successfully processed row %d (API Status: %d)", rowNum, resp.StatusCode)
	}

	log.Info().Msgf("Finished processing job %s successfully.", jobID)
	return jobID, nil // Success
}

func (s *TranslationServer) Web_Transaction_Create(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")
	api_request := &API.APITransactionCreate{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(api_request)
	if err != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		//w.WriteHeader(http.StatusBadRequest)
		log.Warn().Msg("Failed to Decode Body Web_Transaction_Create")
		return
	}

	var transaction *CONFIG.Transaction

	id := api_request.TransactionId
	transaction = Transactions[id]

	if transaction == nil {
		transaction = s.Make_Transaction(id)
	}

	transaction.TransactionId = id
	transaction.ClientID = api_request.ClientID
	transaction.SubClientID = api_request.SubClientID
	transaction.Source = api_request.Source
	transaction.Target = api_request.Target

	if transaction.SubClientBucket == "" {
		sc := Tables.SubClients[transaction.SubClientID]
		if sc != nil {
			transaction.SubClientBucket = sc.Bucket
		}
	}

	log.Info().Str("tid", id).Msg("WEB Transaction Created")
	w.WriteHeader(200)
}

func (s *TranslationServer) Web_Transaction_Translate_Post(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	api_request := &API.APITranslateReq{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(api_request)
	if err != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		//w.WriteHeader(http.StatusBadRequest)
		log.Warn().Msg("Failed to Decode Body Web_Transaction_Translate_Post")
		return
	}

	if api_request.Profile == "es-co-en" {
		api_request.Profile = "es-en"
	}

	if api_request.Profile == "en-es-co" {
		api_request.Profile = "en-es"
	}

	id := api_request.TransactionId
	profile := api_request.Profile
	party := strings.ToLower(api_request.Party)
	log.Info().Str("tid", id).
		Str("profile", profile).
		Str("party", party).
		Msg("WEB Transaction Translate POST")

	isTranslationOnly := false
	if values, ok := r.Header["X-Translation-Only"]; ok {
		if len(values) == 1 && values[0] == "true" {
			isTranslationOnly = true
		}
	}

	var transaction *CONFIG.Transaction
	if !isTranslationOnly {
		transaction = Transactions[id]
		if transaction == nil {
			http.Error(w, "Transaction not found", http.StatusNotFound)
			return
		}
	}

	txt := api_request.Text
	re := regexp.MustCompile(`\s+([.,!?])`)

	//re := regexp.MustCompile(`\s+([.,!?;:])`)
	newtxt := re.ReplaceAllString(txt, "$1")
	api_request.Text = newtxt

	//TODO: We need to make it so they CREATE transaction first, then pass that in.
	// Create Transaction needs Customer/Tenant - that should have ChatModerate value

	DoModerate := false
	if DoModerate {
		flagged, response, err := TOOLS.ModerateText(newtxt, .9)
		if err != nil {
			log.Error().Str("error", err.Error()).Msg("Failed API Moderation")
			s.WriteWebError(w, 500, err.Error())
			return
		}

		if flagged {
			log.Warn().Str("moderation", response).Str("text", newtxt).Msg("Failed API Translation for Moderation")
			s.WriteWebError(w, 500, response)
			return
		}
	}
	/*
		transaction := Transactions[id]
		if transaction == nil {
			w.WriteHeader(http.StatusNotFound)
			log.Warn().Str("tid", id).Msg("WEB Transaction Speak POST - Not Found")
			return
		}

		callid := ""
		var call *XServerDialog

		var opcall *XServerDialog

		party := strings.ToLower(api_request.Party)
		switch party {
		case "caller":

			callid, call = s.Get_Caller_Leg(transaction)
			_, opcall = s.Get_Agent_Leg(transaction)

		case "agent":
			callid, call = s.Get_Agent_Leg(transaction)
			_, opcall = s.Get_Caller_Leg(transaction)

		default:
			w.WriteHeader(http.StatusBadRequest)
		}

		log.Info().Str("tid", id).Str("callid", callid).Str("text", api_request.Text).Bool("exists", call != nil).Msg("WEB API Speak Text")

	*/

	xprofile := Tables.TranslateProfiles[profile]
	if xprofile == nil {
		w.WriteHeader(http.StatusNotFound)
		log.Warn().Str("tid", id).Msg("WEB Translation Profile Translare POST - Not Found")
		return
	}

	var xscript *XSCRIPT.XTranscript
	if len(id) > 0 && !isTranslationOnly {
		xscript = Transcripts[id]
		if xscript == nil {
			xtprofile := &CONFIG.TranscriptionProfile{}
			xtprofile.Enabled = true
			xtprofile.Bucket = transaction.SubClientBucket
			xscript = XSCRIPT.NewTranscript(id, xprofile.SourceDialect, xprofile.TargetDialect, transaction.SubClientBucket, xtprofile)
			xscript.Init(id, xprofile.SourceDialect, xprofile.TargetDialect, transaction.SubClientBucket, xtprofile)
			Transcripts[id] = xscript
		}
	}

	var xengine TRANSLATION.XTRANSLATE
	switch xprofile.VendorId {
	case "google":
		log.Info().Str("source", xprofile.SourceDialect).Str("target", xprofile.TargetDialect).Str("vendor", "google").Msg("TRANSLATE: Instantiating")
		xengine = &TRANSLATION.XTRANSLATE_Google{}

	case "deepl":
		log.Info().Str("source", xprofile.SourceDialect).Str("target", xprofile.TargetDialect).Str("vendor", "deepL").Msg("TRANSLATE: Instantiating")
		xengine = &TRANSLATION.XTRANSLATE_DeepL{}

	case "modernmt":
		log.Info().Str("source", xprofile.SourceDialect).Str("target", xprofile.TargetDialect).Str("vendor", "ModernMT").Msg("TRANSLATE: Instantiating")
		xengine = &TRANSLATION.XTRANSLATE_ModernMT{}

	case "aws":
		log.Info().Str("source", xprofile.SourceDialect).Str("target", xprofile.TargetDialect).Str("vendor", "AWS").Msg("TRANSLATE: Instantiating")
		xengine = &TRANSLATION.XTRANSLATE_AWS{}

	case "":
		log.Error().Msg("Translate: No vendor specified")

	default:
		log.Error().Msgf("Translate: Unknown vendor specified %s", xprofile.VendorId)

	}

	if xengine != nil {
		xengine.ProjectID_Set(xprofile.VendorAccount)

		source := xprofile.SourceDialect
		target := xprofile.TargetDialect

		if xprofile.SourceOverride != "" {
			source = xprofile.SourceOverride
		}

		if xprofile.TargetOverride != "" {
			target = xprofile.TargetOverride
		}

		xengine.SourceL_Set(source)
		xengine.TargetL_Set(target)
		xengine.Init()
	} else {
		w.WriteHeader(http.StatusNotFound)
		log.Warn().Str("tid", id).Msg("WEB Translation Profile Translate POST - Could not create Translate Engine")
		return
	}

	err, translated := xengine.Translate(api_request.Text)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Warn().Str("tid", id).Msg("WEB Translation Profile Translate POST - Error from Engine")
		log.Error().Err(err)
		return
	}

	response := API.APITranslateResp{}
	response.Profile = api_request.Profile
	response.OriginalText = api_request.Text
	response.Text = translated
	response.TransactionId = api_request.TransactionId
	response.Party = api_request.Party

	if xscript != nil {
		switch party {
		case "customer":
			xscript.AddCustomer(time.Now().UTC(), api_request.Text, response.Text)
		case "agent":
			xscript.AddAgent(time.Now().UTC(), api_request.Text, response.Text)

		case "workflow":
			xscript.AddAgent(time.Now().UTC(), api_request.Text, response.Text)

		}

		perr := xscript.Publish()
		if perr != nil {
			log.Error().Err(perr)
			log.Error().Msg(perr.Error())
		}
	}
	data, _ := json.MarshalIndent(response, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transaction_Profiles_Get(w http.ResponseWriter, r *http.Request, params router.Params) {

	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	log.Info().Msg("WEB Transaction Profiles GET")

	data, _ := json.MarshalIndent(Tables.TranslateProfiles, "", "  ")
	w.WriteHeader(200)
	w.Write(data)

}

func (s *TranslationServer) Web_Transcript_ASR_Post(w http.ResponseWriter, r *http.Request, params router.Params) {
	profile := r.FormValue("profile")

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Unable to read file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	wavDecoder := wav.NewDecoder(file)
	if !wavDecoder.IsValidFile() {
		http.Error(w, "Invalid WAV file", http.StatusBadRequest)
		return
	}

	if wavDecoder.SampleRate != 8000 {
		http.Error(w, "Only 8000 sample rate supported", http.StatusBadRequest)
		return
	}

	buf, err := wavDecoder.FullPCMBuffer()
	if err != nil {
		http.Error(w, "Failed to decode WAV: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if wavDecoder.BitDepth != 16 {
		http.Error(w, "Only 16-bit PCM supported", http.StatusUnsupportedMediaType)
		return
	}

	playPCM := make([]byte, len(buf.Data)*2)
	for i, sample := range buf.Data {
		binary.LittleEndian.PutUint16(playPCM[i*2:], uint16(int16(sample)))
	}

	encodedULaw := g711.EncodeUlaw(playPCM)

	xprofile := Tables.ASRProfiles[profile]
	if xprofile == nil {
		w.WriteHeader(http.StatusNotFound)
		log.Warn().Str("profile", profile).Msg("Web_Transcript_ASR_Post - Not Found")
		return
	}

	var xasr_engine ASR.XASR

	switch xprofile.VendorID {
	case "google":
		xasr_engine = &ASR.XASR_Google{}
		xasr_engine.Model_Set("telephony")
	case "dgram":
		xasr_engine = &ASR.XASR_Deepgram{}
		xasr_engine.Model_Set("nova-2")
	default:
		log.Error().Msgf("ASR: Unknown vendor specified %s", xprofile.VendorID)
	}

	if xasr_engine != nil {
		xasr_engine.LanguageCode_Set(xprofile.DialectCode, "")
		xasr_engine.Model_Set(xprofile.MLModel)
		xasr_engine.Init()
	} else {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// limit specifies the time window (in seconds) to wait for additional recognized speech.
	// If no new text is received within this period, the current transcription is treated as final.
	var limit = 60

	var text string
	var textMu sync.Mutex
	var timer = time.NewTimer(time.Duration(limit) * time.Second)
	var wg sync.WaitGroup
	var stopChan = make(chan struct{})

	wg.Add(1)

	xasr_engine.SetOntext(func(s string, confidence float32) {
		if confidence > 0.5 {
			textMu.Lock()
			text = strings.TrimSpace(text) + " " + strings.TrimSpace(s)
			textMu.Unlock()

			// Reset the timer each time new high-confidence text is received.
			timer.Reset(time.Duration(limit) * time.Second)
		}
	})

	chunkSize := 1024
	for i := 0; i < len(encodedULaw); i += chunkSize {
		end := i + chunkSize
		if end > len(encodedULaw) {
			end = len(encodedULaw)
		}

		chunk := encodedULaw[i:end]
		xasr_engine.Write_Audio(chunk)
		xasr_engine.ProcessBuffer()
		time.Sleep(20 * time.Millisecond)
	}

	go func() {
		for {
			select {
			case <-stopChan:
				return
			default:
				xasr_engine.Write_Audio(make([]byte, chunkSize))
				xasr_engine.ProcessBuffer()
				time.Sleep(20 * time.Millisecond)
			}
		}
	}()

	go func() {
		xasr_engine.ProcessResults()
	}()

	go func() {
		<-timer.C
		close(stopChan)
		wg.Done()
	}()

	wg.Wait()

	xasr_engine.Close()

	response := &API.APIASRResp{
		Text:    text,
		Profile: profile,
	}

	data, _ := json.Marshal(response)
	w.WriteHeader(200)
	w.Write(data)
}

func (s *TranslationServer) Web_Transcript_TTS_Post(w http.ResponseWriter, r *http.Request, params router.Params) {
	api_request := &API.APITTSReq{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(api_request)
	if err != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		log.Warn().Msg("Failed to Decode Body Web_Transcript_TTS_Post")
		return
	}

	if api_request.Profile == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Warn().Str("profile", api_request.Profile).Msg("Web_Transcript_TTS_Post - Bad Request")
		return
	}

	if api_request.Text == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Warn().Msg("Web_Transcript_TTS_Post - Bad Request")
		return
	}

	xprofile := Tables.TTSProfiles[api_request.Profile]
	if xprofile == nil {
		w.WriteHeader(http.StatusNotFound)
		log.Warn().Str("profile", api_request.Profile).Msg("Web_Transcript_TTS_Post - Not Found")
		return
	}

	var xtts_engine TTS.XTTS

	switch xprofile.VendorId {
	case "google":
		xtts_engine = &TTS.XTTS_Google{}
	case "aws":
		xtts_engine = &TTS.XTTS_AWS{}
	default:
		log.Error().Msgf("TTS: Unknown vendor specified %s", xprofile.VendorId)
	}

	if xtts_engine != nil {
		xtts_engine.Target_Set(xprofile.DialectCode)
		xtts_engine.Model_Set(xprofile.VendorModel)
		xtts_engine.Init()
	} else {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	var audioResult []byte
	if api_request.Text != "" {
		if audioResult, err = xtts_engine.Speak(api_request.Text); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Error().Err(err).Msg("Web_Transcript_TTS_Post failed to get audio")
			return
		}
	}

	var pcmBuf bytes.Buffer

	for _, b := range audioResult {
		sample := muLawDecode(b)
		binary.Write(&pcmBuf, binary.LittleEndian, sample)
	}

	var fullWAV bytes.Buffer
	err = writeWAVHeader(&fullWAV, pcmBuf.Len(), 8000, 1)
	if err != nil {
		http.Error(w, "Header error", http.StatusInternalServerError)
		return
	}
	fullWAV.Write(pcmBuf.Bytes())

	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", fullWAV.Len()))
	w.WriteHeader(http.StatusOK)
	w.Write(fullWAV.Bytes())
}

func muLawDecode(muLawByte byte) int16 {
	muLawByte = ^muLawByte
	sign := muLawByte & 0x80
	exponent := (muLawByte >> 4) & 0x07
	mantissa := muLawByte & 0x0F
	segment := int16(((1 << exponent) * ((0x10 | int16(mantissa)) << 1)) - 0x84)
	if sign != 0 {
		return -segment
	}
	return segment
}

func writeWAVHeader(w io.Writer, dataSize int, sampleRate int, channels int) error {
	var header [44]byte
	binary.LittleEndian.PutUint32(header[0:], 0x46464952)                     // "RIFF"
	binary.LittleEndian.PutUint32(header[4:], uint32(36+dataSize))            // File size - 8
	binary.LittleEndian.PutUint32(header[8:], 0x45564157)                     // "WAVE"
	binary.LittleEndian.PutUint32(header[12:], 0x20746d66)                    // "fmt "
	binary.LittleEndian.PutUint32(header[16:], 16)                            // Subchunk1Size
	binary.LittleEndian.PutUint16(header[20:], 1)                             // AudioFormat (PCM)
	binary.LittleEndian.PutUint16(header[22:], uint16(channels))              // NumChannels
	binary.LittleEndian.PutUint32(header[24:], uint32(sampleRate))            // SampleRate
	binary.LittleEndian.PutUint32(header[28:], uint32(sampleRate*channels*2)) // ByteRate
	binary.LittleEndian.PutUint16(header[32:], uint16(channels*2))            // BlockAlign
	binary.LittleEndian.PutUint16(header[34:], 16)                            // BitsPerSample
	binary.LittleEndian.PutUint32(header[36:], 0x61746164)                    // "data"
	binary.LittleEndian.PutUint32(header[40:], uint32(dataSize))              // Subchunk2Size

	_, err := w.Write(header[:])
	return err
}
