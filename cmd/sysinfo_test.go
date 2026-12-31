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

func TestSysinfoCommand_MissingParameters(t *testing.T) {
	tests := []struct {
		name    string
		hmcVal  string
		tok     string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "missing HMC",
			tok:     "test-token",
			wantErr: true,
			errMsg:  "HMC",
		},
		{
			name:    "missing token",
			hmcVal:  "test-hmc",
			wantErr: true,
			errMsg:  "TOKEN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hmc = tt.hmcVal
			token = tt.tok
			hmcFile = ""

			cmd := &cobra.Command{Use: "sysinfo", RunE: sysinfoCmd.RunE}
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

func TestSysinfoCommand_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/uom/ManagedSystem/quick/All" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		tok := r.Header.Get("X-API-Session")
		if tok != "test-token" {
			t.Errorf("Expected token 'test-token', got %q", tok)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"UUID": "test-uuid-1",
				"SystemName": "TestSystem1",
				"MTMS": "9119-MHE*1234567",
				"State": "operating"
			},
			{
				"UUID": "test-uuid-2",
				"SystemName": "TestSystem2",
				"MTMS": "9119-MHE*7654321",
				"State": "standby"
			}
		]`))
	}))
	defer server.Close()

	// Create fresh command
	cmd := &cobra.Command{Use: "sysinfo", RunE: sysinfoCmd.RunE}
	cmd.Flags().StringVarP(&hmc, "hmc", "H", "", "HMC hostname")
	cmd.Flags().StringVarP(&token, "token", "t", "", "Token")
	cmd.SetArgs([]string{"-H", server.URL, "-t", "test-token"})

	// tabwriter writes to os.Stdout directly — capture with os.Pipe
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.Execute()

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("Sysinfo command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "UUID") {
		t.Error("Output should contain UUID header")
	}
	if !strings.Contains(output, "SystemName") {
		t.Error("Output should contain SystemName header")
	}
	if !strings.Contains(output, "TestSystem1") {
		t.Error("Output should contain TestSystem1")
	}
	if !strings.Contains(output, "TestSystem2") {
		t.Error("Output should contain TestSystem2")
	}
	if !strings.Contains(output, "operating") {
		t.Error("Output should contain 'operating' state")
	}
}

func TestSysinfoCommand_EmptyResponse(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	cmd := &cobra.Command{Use: "sysinfo", RunE: sysinfoCmd.RunE}
	cmd.Flags().StringVarP(&hmc, "hmc", "H", "", "HMC hostname")
	cmd.Flags().StringVarP(&token, "token", "t", "", "Token")
	cmd.SetArgs([]string{"-H", server.URL, "-t", "test-token"})

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.Execute()

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("Sysinfo command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "UUID") {
		t.Error("Output should contain header even with empty data")
	}
}
