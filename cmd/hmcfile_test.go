package cmd

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/ALutz273/hmc-cli/client"
)

// --- loadHMCFile tests ---

func TestLoadHMCFile_Valid(t *testing.T) {
	content := `[
		{"host": "hmc1.example.com", "user": "admin", "password": "secret1"},
		{"host": "hmc2.example.com", "user": "svcacct", "password": "secret2"}
	]`
	f, err := os.CreateTemp("", "hmcfile*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString(content)
	f.Close()

	entries, err := loadHMCFile(f.Name())
	if err != nil {
		t.Fatalf("loadHMCFile failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Host != "hmc1.example.com" {
		t.Errorf("entries[0].Host = %q, want %q", entries[0].Host, "hmc1.example.com")
	}
	if entries[1].User != "svcacct" {
		t.Errorf("entries[1].User = %q, want %q", entries[1].User, "svcacct")
	}
	if entries[1].Password != "secret2" {
		t.Errorf("entries[1].Password = %q, want %q", entries[1].Password, "secret2")
	}
}

func TestLoadHMCFile_NotFound(t *testing.T) {
	_, err := loadHMCFile("/nonexistent/path/file.json")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestLoadHMCFile_InvalidJSON(t *testing.T) {
	f, err := os.CreateTemp("", "hmcfile*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString(`not valid json`)
	f.Close()

	_, err = loadHMCFile(f.Name())
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

// --- runForEachHMC tests ---

func TestRunForEachHMC_SkipsLoginFailure(t *testing.T) {
	// Server 1: returns 401 (login failure)
	badServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`<Error>Unauthorized</Error>`))
	}))
	defer badServer.Close()

	// Server 2: returns 200 with a valid token
	goodServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-API-Session", "good-token")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<LogonResponse><X-API-Session>good-token</X-API-Session></LogonResponse>`))
	}))
	defer goodServer.Close()

	entries := []HMCEntry{
		{Host: badServer.URL, User: "admin", Password: "wrong"},
		{Host: goodServer.URL, User: "admin", Password: "correct"},
	}

	fnCallCount := 0
	var fnCalledHost string

	// Capture stderr to verify warning is printed
	oldStderr := os.Stderr
	rr, ww, _ := os.Pipe()
	os.Stderr = ww

	// Capture stdout to verify separator header
	oldStdout := os.Stdout
	rs, ws, _ := os.Pipe()
	os.Stdout = ws

	err := runForEachHMC(entries, func(c *client.Client, host string) error {
		fnCallCount++
		fnCalledHost = host
		return nil
	})

	ws.Close()
	os.Stdout = oldStdout
	ww.Close()
	os.Stderr = oldStderr

	stdoutBuf := new(bytes.Buffer)
	stdoutBuf.ReadFrom(rs)
	stderrBuf := new(bytes.Buffer)
	stderrBuf.ReadFrom(rr)

	if err == nil || !strings.Contains(err.Error(), "1 of 2 HMCs failed") {
		t.Errorf("runForEachHMC error = %v, want it to report 1 of 2 failed HMCs", err)
	}
	if fnCallCount != 1 {
		t.Errorf("fn called %d times, want 1", fnCallCount)
	}
	if !strings.Contains(fnCalledHost, goodServer.URL[len("https://"):]) {
		t.Errorf("fn called with host %q, want good server host", fnCalledHost)
	}
	if !strings.Contains(stderrBuf.String(), "warning: skipping") {
		t.Errorf("expected warning on stderr, got: %s", stderrBuf.String())
	}
	if !strings.Contains(stdoutBuf.String(), "===") {
		t.Errorf("expected separator in stdout, got: %s", stdoutBuf.String())
	}
}

func TestRunForEachHMC_ReportsResult(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-API-Session", "token")
	}))
	defer server.Close()

	entries := []HMCEntry{
		{Host: server.URL, User: "admin", Password: "pw"},
		{Host: server.URL, User: "admin", Password: "pw"},
	}

	if err := runForEachHMC(entries, func(*client.Client, string) error { return nil }); err != nil {
		t.Errorf("all HMCs succeeded, but got error: %v", err)
	}

	calls := 0
	err := runForEachHMC(entries, func(*client.Client, string) error {
		calls++
		return errors.New("query failed")
	})
	if err == nil || !strings.Contains(err.Error(), "2 of 2 HMCs failed") {
		t.Errorf("error = %v, want it to report 2 of 2 failed HMCs", err)
	}
	if calls != 2 {
		t.Errorf("fn called %d times, want 2 (must continue after a failure)", calls)
	}
}
