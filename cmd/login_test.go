package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestLoginCommand_MissingParameters(t *testing.T) {
	tests := []struct {
		name    string
		hmcVal  string
		user    string
		pass    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "missing all parameters",
			wantErr: true,
			errMsg:  "HMC",
		},
		{
			name:    "missing username",
			hmcVal:  "test-hmc",
			wantErr: true,
			errMsg:  "HMC_USER",
		},
		{
			name:    "missing password",
			hmcVal:  "test-hmc",
			user:    "testuser",
			wantErr: true,
			errMsg:  "PASS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set globals directly to avoid flag state pollution
			hmc = tt.hmcVal
			username = tt.user
			password = tt.pass
			hmcFile = ""

			cmd := &cobra.Command{Use: "login", RunE: loginCmd.RunE}
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetErr(buf)

			err := cmd.RunE(cmd, []string{})

			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if tt.wantErr && err != nil {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Error message should contain %q, got: %v", tt.errMsg, err)
				}
			}
		})
	}
}

func TestLoginCommand_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-API-Session", "mock-token-12345")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<LogonResponse>
  <X-API-Session>mock-token-12345</X-API-Session>
</LogonResponse>`))
	}))
	defer server.Close()

	// Create fresh command
	cmd := &cobra.Command{Use: "login", RunE: loginCmd.RunE}
	cmd.Flags().StringVarP(&hmc, "hmc", "H", "", "HMC hostname")
	cmd.Flags().StringVarP(&username, "user", "u", "", "Username")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Password")

	cmd.SetArgs([]string{"-H", server.URL, "-u", "testuser", "-p", "testpass"})

	// login prints to os.Stdout via fmt.Println — capture with os.Pipe
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.Execute()

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("Login command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "mock-token-12345") {
		t.Errorf("Expected token in output, got: %s", buf.String())
	}
}

func TestLoginCommand_EnvironmentVariables(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-API-Session", "env-token")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<LogonResponse>
  <X-API-Session>env-token</X-API-Session>
</LogonResponse>`))
	}))
	defer server.Close()

	os.Setenv("HMC", server.URL)
	os.Setenv("HMC_USER", "env-user")
	os.Setenv("PASS", "env-pass")
	defer func() {
		os.Unsetenv("HMC")
		os.Unsetenv("HMC_USER")
		os.Unsetenv("PASS")
	}()

	// Set globals directly (env vars don't retrigger flag defaults mid-run)
	hmc = server.URL
	username = "env-user"
	password = "env-pass"
	hmcFile = ""

	cmd := &cobra.Command{Use: "login", RunE: loginCmd.RunE}

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.RunE(cmd, []string{})

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("Login with env vars failed: %v", err)
	}
	if !strings.Contains(buf.String(), "env-token") {
		t.Errorf("Expected env-token in output, got: %s", buf.String())
	}
}
