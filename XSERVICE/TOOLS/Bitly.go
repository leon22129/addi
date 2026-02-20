package TOOLS

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const Bitly_BaseURL = "https://api-ssl.bitly.com/v4"

type BitlyShortener interface {
	//Short A url
	Shorten(url string) (*BitlyShortResp, error)
}
type bitly struct {
	Token   string
	Client  *http.Client
	baseURL string
}

type BitlyShortReq struct {
	URL       string `json:"long_url"`
	Domain    string `json:"domain,omitempty"`
	GroupGUID string `json:"group_guid,omitempty"`
}
type BitlyShortResp struct {
	References map[string]string `json:"references"`
	Archived   bool              `json:"archived"`
	Tags       []string          `json:"tags"`
	CreatedAt  string            `json:"created_at"`
	Title      string            `json:"title"`
	Deeplinks  []struct {
		Bitlink     string `json:"bitlink"`
		InstallURL  string `json:"install_url"`
		Created     string `json:"created"`
		AppURIPath  string `json:"app_uri_path"`
		Modified    string `json:"modified"`
		InstallType string `json:"install_type"`
		AppGUID     string `json:"app_guid"`
		GUID        string `json:"guid"`
		Os          string `json:"os"`
		BrandGUID   string `json:"brand_guid"`
	} `json:"deeplinks"`
	CreatedBy      string   `json:"created_by"`
	LongURL        string   `json:"long_url"`
	ClientID       string   `json:"client_id"`
	CustomBitlinks []string `json:"custom_bitlinks"`
	URL            string   `json:"link"`
	ID             string   `json:"id"`
}

func (b bitly) Shorten(url string) (*BitlyShortResp, error) {
	buff := new(bytes.Buffer)
	err := json.NewEncoder(buff).Encode(BitlyShortReq{URL: url})
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/shorten", b.baseURL), buff)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", b.Token))
	resp, err := b.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, resp.Status)
	}

	ret := &BitlyShortResp{}
	err = json.NewDecoder(resp.Body).Decode(ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

// New creates a new bitly shortner
func NewBitly(token string) BitlyShortener {
	c := http.DefaultClient
	return &bitly{
		baseURL: Bitly_BaseURL,
		Token:   token,
		Client:  c,
	}
}
