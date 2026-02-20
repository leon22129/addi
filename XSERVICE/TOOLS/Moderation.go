package TOOLS

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/rs/zerolog/log"
	"golang.org/x/oauth2"
	auth "golang.org/x/oauth2/google"
	"io/ioutil"
	"net/http"
)

// Needs Cloud Natural Language API enabled in Google Cloud Console

type moderationResponse struct {
	ModerationCategories []struct {
		Name       string  `json:"name"`
		Confidence float64 `json:"confidence"`
	} `json:"moderationCategories"`
}

type moderationRequest struct {
	Document struct {
		Type    string `json:"type"`
		Content string `json:"content"`
	} `json:"document"`
}

func ModerateText(message string, highLimit float64) (f bool, r string, err error) {

	flagged := false
	modReq := moderationRequest{}
	modReq.Document.Type = "PLAIN_TEXT"
	modReq.Document.Content = message

	modRes, err := moderationService(modReq)

	var modResFlags moderationResponse

	if err != nil {
		return false, "", err
	}

	for _, category := range modRes.ModerationCategories {
		if category.Confidence > highLimit {
			modResFlags.ModerationCategories = append(modResFlags.ModerationCategories, category)
		}
	}

	if len(modResFlags.ModerationCategories) > 0 {
		flagged = true
	}

	marshaled, err := json.Marshal(modResFlags)
	if err != nil {
		return false, "", err
	}

	return flagged, string(marshaled), nil
}

func getToken() (string, error) {
	var token *oauth2.Token
	ctx := context.Background()
	scopes := []string{
		"https://www.googleapis.com/auth/cloud-platform",
	}
	credentials, err := auth.FindDefaultCredentials(ctx, scopes...)
	if err == nil {
		token, err = credentials.TokenSource.Token()
		if err != nil {
			log.Error().Str("error", err.Error()).Msg("Failed Token Creation - DLP")
			return "", err
		}
		return token.AccessToken, nil
	} else {
		log.Error().Str("error", err.Error()).Msg("Failed Token Creation - Authentication - DLP")
		return "", err
	}
}

func moderationService(r moderationRequest) (moderationResponse, error) {

	var mres moderationResponse

	requestBody, err := json.Marshal(r)

	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed JSON Marshal - DLP")
		return moderationResponse{}, err
	}

	request, err := http.NewRequest("POST", "https://language.googleapis.com/v1/documents:moderateText", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed DLP Request Creation - DLP")
		return moderationResponse{}, err
	}

	token, err := getToken()

	if token == "" {
		return moderationResponse{}, err
	}

	request.Header.Add("Content-Type", "application/json; charset=utf-8")
	request.Header.Add("Authorization", "Bearer "+token)

	client := http.Client{}
	response, err := client.Do(request)

	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed DLP Request - DLP")
		return moderationResponse{}, err
	}

	if response.StatusCode != 200 {
		log.Error().Int("code", response.StatusCode).Str("status", response.Status).Msg("Failed DLP Request - Status Code - DLP")
		return moderationResponse{}, err
	}
	defer response.Body.Close()
	body, err := ioutil.ReadAll(response.Body)

	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed DLP Request - Reading Body - DLP")
		return moderationResponse{}, err
	}

	err = json.Unmarshal(body, &mres)

	if err != nil {
		log.Error().Str("error", err.Error()).Msg("Failed DLP Request - JSON UnMarshal - DLP")
		return moderationResponse{}, err
	}

	return mres, nil

}
