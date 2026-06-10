// File: j-ticketing/pkg/external/zoo_api_client.go
package external

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	logger "log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ZooAPIClient is the client for the Zoo API
type ZooAPIClient struct {
	baseURL        string
	tokenEndpoint  string
	ticketEndpoint string
	username       string
	password       string
	httpClient     *http.Client
}

// TokenResponse represents the response of the token request
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// TicketItem represents a ticket item from the Zoo API
type TicketItem struct {
	ItemId          string  `json:"ItemId"`
	UnitPrice       float64 `json:"UnitPrice"`
	ItemDescription string  `json:"ItemDescription"`
	ItemDesc1       string  `json:"ItemDesc1"`
	ItemDesc2       string  `json:"ItemDesc2"`
	PrintType       string  `json:"PrintType"`
	Qty             int     `json:"Qty"`
}

// OnlineItem represents a ticket item returned by the GetOnlineItem endpoint
type OnlineItem struct {
	ProgramID       string  `json:"ProgramID"`
	ItemId          string  `json:"ItemId"`
	UnitPrice       float64 `json:"UnitPrice"`
	ItemDescription string  `json:"ItemDescription"`
	ItemDesc1       string  `json:"ItemDesc1"`
	ItemDesc2       string  `json:"ItemDesc2"`
	PrintType       string  `json:"PrintType"`
	Qty             int     `json:"Qty"`
}

// ScheduleItem represents a session/timeslot entry from the new GetScheduleList API
type ScheduleItem struct {
	Program           string `json:"MPSHOW_PROGRAM"`
	ShowDate          string `json:"MPSHOW_SHOWDATE"`
	StartTime         string `json:"MPSHOW_STARTTIME"`
	EndTime           string `json:"MPSHOW_ENDTIME"`
	OnlineStartTime   string `json:"MPSHOW_ONLINESTARTTIME"`
	OnlineStopTime    string `json:"MPSHOW_ONLINESTOPTIME"`
	ShowType          string `json:"MPSHOW_SHOWTYPE"`
	ShowId            int    `json:"MPSHOW_ID"`
	Capacity          int    `json:"MPSHOW_CAPACITY"`
	AvailableCapacity int    `json:"AVAILABLECAPACITY"`
}

// NewZooAPIClient creates a new Zoo API client
func NewZooAPIClient(baseURL, tokenEndpoint, ticketEndpoint, username, password string) *ZooAPIClient {
	// Ensure baseURL has a protocol
	if baseURL != "" && !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "https://" + baseURL
	}

	return &ZooAPIClient{
		baseURL:        baseURL,
		tokenEndpoint:  tokenEndpoint,
		ticketEndpoint: ticketEndpoint,
		username:       username,
		password:       password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		}}
}

// GetToken gets an access token from the Zoo API
func (c *ZooAPIClient) GetToken() (string, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("username", c.username)
	data.Set("password", c.password)

	encoded := data.Encode()
	fmt.Println("URL:", c.baseURL+c.tokenEndpoint)
	fmt.Println("BODY:", encoded)

	req, err := http.NewRequest("POST", c.baseURL+c.tokenEndpoint, strings.NewReader(encoded))

	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute token request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logger.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

// GetTicketItems gets the ticket items for a specific date and service type.
// Endpoint: GET /GetOnlineItem?TranDate=<date>&lstrTierType=WEB&lstrProgram=<serviceType>
func (c *ZooAPIClient) GetTicketItems(date string, serviceType string) ([]TicketItem, error) {
	// First, get a token
	token, err := c.GetToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/ThirdParties/GetOnlineItem?TranDate=%s&lstrTierType=WEB&lstrProgram=%s", c.baseURL, url.QueryEscape(date), url.QueryEscape(serviceType)), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create ticket items request: %w", err)
	}

	log.Println("GetTicketItems:", req.URL.String())

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute ticket items request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logger.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ticket items request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var items []TicketItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("failed to decode ticket items response: %w", err)
	}

	return items, nil
}

// GetScheduleList retrieves available session timeslots for a given program code and date.
// Endpoint: GET {ticketEndpoint}?lstrProgramCd=<programCd>&ldtDate=<date>&TierType=WEB
// Requires Bearer token authentication via GetToken.
func (c *ZooAPIClient) GetScheduleList(programCd, date string) ([]ScheduleItem, error) {
	token, err := c.GetToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	endpoint := fmt.Sprintf(
		"%s%s?lstrProgramCd=%s&ldtDate=%s&TierType=WEB",
		c.baseURL,
		c.ticketEndpoint,
		url.QueryEscape(programCd),
		url.QueryEscape(date),
	)

	log.Println("GET:", endpoint)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create schedule list request: %w", err)
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute schedule list request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logger.Error("Failed to close schedule list response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("schedule list request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var items []ScheduleItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("failed to decode schedule list response: %w", err)
	}

	return items, nil
}

// GetOnlineItems retrieves all online ticket items for a given date.
// Endpoint: GET /GetOnlineItem?TranDate=<date>&lstrTierType=WEB&lstrProgram=All
func (c *ZooAPIClient) GetOnlineItems(date string) ([]OnlineItem, error) {
	token, err := c.GetToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	endpoint := fmt.Sprintf(
		"%s/api/ThirdParties/GetOnlineItem?TranDate=%s&lstrTierType=WEB&lstrProgram=All",
		c.baseURL,
		url.QueryEscape(date),
	)

	log.Println("GET:", endpoint)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create online items request: %w", err)
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute online items request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logger.Error("Failed to close online items response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("online items request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var items []OnlineItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("failed to decode online items response: %w", err)
	}

	return items, nil
}
