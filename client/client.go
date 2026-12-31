package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

// Client represents an HMC REST API client
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

// NewClient creates a new HMC REST API client
func NewClient(hmc string) *Client {
	jar, _ := cookiejar.New(nil)

	// If HMC already has a port (e.g., from test server), don't add :443
	baseURL := hmc
	if !strings.Contains(hmc, "://") {
		baseURL = "https://" + hmc
	}
	if !strings.Contains(strings.TrimPrefix(baseURL, "https://"), ":") {
		baseURL = baseURL + ":443"
	}
	baseURL = baseURL + "/rest/api"

	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
			Jar: jar,
		},
	}
}

// Login authenticates with the HMC and returns a session token
func (c *Client) Login(username, password string) (string, error) {
	loginXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<LogonRequest xmlns="http://www.ibm.com/xmlns/systems/power/firmware/web/mc/2012_10/" schemaVersion="V1_1_0">
  <Metadata><Atom/></Metadata>
  <UserID kb="CUR" kxe="false">%s</UserID>
  <Password kb="CUR" kxe="false">%s</Password>
</LogonRequest>`, escapeXML(username), escapeXML(password))

	// Extract base URL without /rest/api suffix
	baseURL := c.BaseURL
	if strings.HasSuffix(baseURL, "/rest/api") {
		baseURL = baseURL[:len(baseURL)-9]
	}
	loginURL := baseURL + "/rest/api/web/Logon"

	log.Debug().Str("url", loginURL).Msg("Sending login request")

	req, err := http.NewRequest("PUT", loginURL, bytes.NewBufferString(loginXML))
	if err != nil {
		return "", fmt.Errorf("failed to create login request: %w", err)
	}

	req.Header.Set("Content-Type", "application/vnd.ibm.powervm.web+xml; type=LogonRequest")
	req.Header.Set("Accept", "application/vnd.ibm.powervm.web+xml; type=LogonResponse")
	req.Header.Set("X-Audit-Memento", "hmc_login")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read login response: %w", err)
	}

	log.Debug().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Login response received")

	// Extract token from X-API-Session header or response body
	token := resp.Header.Get("X-API-Session")
	if token == "" {
		// Try to extract from XML response body
		bodyStr := string(body)
		start := bytes.Index(body, []byte("X-API-Session"))
		if start == -1 {
			return "", fmt.Errorf("no token found in response: %s", bodyStr)
		}

		// Find the token value between > and <
		start = bytes.IndexByte(body[start:], '>') + start + 1
		end := bytes.IndexByte(body[start:], '<') + start
		token = string(body[start:end])
	}

	if token == "" {
		return "", fmt.Errorf("empty token received")
	}

	c.Token = token
	return token, nil
}

// escapeXML escapes characters with a special meaning in XML, such as & and <
func escapeXML(s string) string {
	var buf bytes.Buffer
	// Writing to a bytes.Buffer never fails
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

// Get performs a GET request to the HMC REST API
func (c *Client) Get(path string, acceptType string) ([]byte, error) {
	if c.Token == "" {
		return nil, fmt.Errorf("not authenticated: token is empty")
	}

	url := c.BaseURL + path
	log.Debug().Str("url", url).Str("accept", acceptType).Msg("Sending GET request")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-API-Session", c.Token)
	req.Header.Set("Accept", acceptType)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Debug().Int("status", resp.StatusCode).Str("body", string(body)).Msg("GET response received")

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// GetJSON performs a GET request and unmarshals JSON response
func (c *Client) GetJSON(path string, v interface{}) error {
	body, err := c.Get(path, "application/json")
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	return nil
}
