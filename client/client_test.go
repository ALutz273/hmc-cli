package client

import (
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	hmc := "test-hmc.example.com"
	c := NewClient(hmc)

	if c == nil {
		t.Fatal("NewClient returned nil")
	}

	expectedURL := "https://test-hmc.example.com:443/rest/api"
	if c.BaseURL != expectedURL {
		t.Errorf("BaseURL = %q, want %q", c.BaseURL, expectedURL)
	}

	if c.HTTPClient == nil {
		t.Error("HTTPClient is nil")
	}

	if c.HTTPClient.Jar == nil {
		t.Error("Cookie jar is nil")
	}
}

func TestLogin_Success(t *testing.T) {
	// Mock HMC server
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("Expected PUT request, got %s", r.Method)
		}

		if r.URL.Path != "/rest/api/web/Logon" {
			t.Errorf("Expected /rest/api/web/Logon, got %s", r.URL.Path)
		}

		// Return mock token response
		w.Header().Set("X-API-Session", "test-token-12345")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<LogonResponse>
  <X-API-Session>test-token-12345</X-API-Session>
</LogonResponse>`))
	}))
	defer server.Close()

	// Create client pointing to test server
	c := &Client{
		BaseURL:    server.URL + "/rest/api",
		HTTPClient: server.Client(),
	}

	token, err := c.Login("testuser", "testpass")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if token != "test-token-12345" {
		t.Errorf("Token = %q, want %q", token, "test-token-12345")
	}

	if c.Token != token {
		t.Errorf("Client token not set correctly")
	}
}

func TestLogin_EscapesSpecialCharacters(t *testing.T) {
	const wantUser = `DOM\user&"1"`
	const wantPass = `a&b<c>d"e'f]]>ü`

	var got struct {
		UserID   string `xml:"UserID"`
		Password string `xml:"Password"`
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := xml.Unmarshal(body, &got); err != nil {
			t.Errorf("Login request is not valid XML: %v", err)
		}
		w.Header().Set("X-API-Session", "test-token")
	}))
	defer server.Close()

	c := &Client{
		BaseURL:    server.URL + "/rest/api",
		HTTPClient: server.Client(),
	}
	if _, err := c.Login(wantUser, wantPass); err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if got.UserID != wantUser {
		t.Errorf("UserID = %q, want %q", got.UserID, wantUser)
	}
	if got.Password != wantPass {
		t.Errorf("Password = %q, want %q", got.Password, wantPass)
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Error>Invalid credentials</Error>`))
	}))
	defer server.Close()

	c := &Client{
		BaseURL:    server.URL + "/rest/api",
		HTTPClient: server.Client(),
	}

	_, err := c.Login("baduser", "badpass")
	if err == nil {
		t.Error("Expected error for invalid credentials, got nil")
	}
}

func TestGet_Success(t *testing.T) {
	expectedBody := `{"test": "data"}`

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		token := r.Header.Get("X-API-Session")
		if token != "test-token" {
			t.Errorf("Expected token 'test-token', got %q", token)
		}

		accept := r.Header.Get("Accept")
		if accept != "application/json" {
			t.Errorf("Expected Accept 'application/json', got %q", accept)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(expectedBody))
	}))
	defer server.Close()

	c := &Client{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Token:      "test-token",
	}

	body, err := c.Get("/test/path", "application/json")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(body) != expectedBody {
		t.Errorf("Body = %q, want %q", string(body), expectedBody)
	}
}

func TestGet_NoToken(t *testing.T) {
	c := &Client{
		BaseURL:    "https://test.example.com",
		HTTPClient: &http.Client{},
		Token:      "",
	}

	_, err := c.Get("/test", "application/json")
	if err == nil {
		t.Error("Expected error when token is empty, got nil")
	}
}

func TestGet_HTTPError(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "not found"}`))
	}))
	defer server.Close()

	c := &Client{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Token:      "test-token",
	}

	_, err := c.Get("/notfound", "application/json")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetJSON_Success(t *testing.T) {
	type TestData struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"name": "test", "value": 42}`))
	}))
	defer server.Close()

	c := &Client{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Token:      "test-token",
	}

	var result TestData
	err := c.GetJSON("/test", &result)
	if err != nil {
		t.Fatalf("GetJSON failed: %v", err)
	}

	if result.Name != "test" {
		t.Errorf("Name = %q, want %q", result.Name, "test")
	}

	if result.Value != 42 {
		t.Errorf("Value = %d, want %d", result.Value, 42)
	}
}

func TestGetJSON_InvalidJSON(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`invalid json`))
	}))
	defer server.Close()

	c := &Client{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Token:      "test-token",
	}

	var result map[string]interface{}
	err := c.GetJSON("/test", &result)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}
