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

func TestLparCommand_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/uom/LogicalPartition/quick/All" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		tok := r.Header.Get("X-API-Session")
		if tok != "test-token" {
			t.Errorf("Expected token 'test-token', got %q", tok)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"UUID": "lpar-uuid-1",
				"PartitionID": 1,
				"PartitionName": "TestLPAR1",
				"PartitionType": "AIX/Linux",
				"PartitionState": "running",
				"RMCState": "active",
				"OperatingSystemVersion": "AIX 7.2"
			},
			{
				"UUID": "lpar-uuid-2",
				"PartitionID": 2,
				"PartitionName": "TestLPAR2",
				"PartitionType": "AIX/Linux",
				"PartitionState": "not activated",
				"RMCState": "inactive",
				"OperatingSystemVersion": "Unknown"
			}
		]`))
	}))
	defer server.Close()

	// Create fresh command
	cmd := &cobra.Command{Use: "lpar", RunE: lparCmd.RunE}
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
		t.Fatalf("Lpar command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "UUID") {
		t.Error("Output should contain UUID header")
	}
	if !strings.Contains(output, "Name") {
		t.Error("Output should contain Name header")
	}
	if !strings.Contains(output, "TestLPAR1") {
		t.Error("Output should contain TestLPAR1")
	}
	if !strings.Contains(output, "TestLPAR2") {
		t.Error("Output should contain TestLPAR2")
	}
	if !strings.Contains(output, "running") {
		t.Error("Output should contain 'running' state")
	}
	if !strings.Contains(output, "AIX 7.2") {
		t.Error("Output should contain OS version")
	}
}

func TestLparCommand_MissingParameters(t *testing.T) {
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
			// Set globals directly to avoid flag state pollution
			hmc = tt.hmcVal
			token = tt.tok
			hmcFile = ""

			cmd := &cobra.Command{Use: "lpar", RunE: lparCmd.RunE}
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
