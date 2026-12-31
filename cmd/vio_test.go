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

func TestVioCommand_Success(t *testing.T) {
	// Mock HMC server
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/uom/VirtualIOServer/quick/All" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}

		token := r.Header.Get("X-API-Session")
		if token != "test-token" {
			t.Errorf("Expected token 'test-token', got %q", token)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"UUID": "vio-uuid-1",
				"PartitionID": 1,
				"PartitionName": "vios1",
				"PartitionType": "Virtual IO Server",
				"PartitionState": "running",
				"RMCState": "active",
				"OperatingSystemVersion": "3.1.2.21",
				"ResourceMonitoringIPAddress": "192.168.1.10",
				"SystemName": "TestSystem1",
				"CurrentProcessors": 2,
				"CurrentMemory": 8192.0
			},
			{
				"UUID": "vio-uuid-2",
				"PartitionID": 2,
				"PartitionName": "vios2",
				"PartitionType": "Virtual IO Server",
				"PartitionState": "running",
				"RMCState": "active",
				"OperatingSystemVersion": "3.1.2.21",
				"ResourceMonitoringIPAddress": "192.168.1.11",
				"SystemName": "TestSystem2",
				"CurrentProcessors": 4,
				"CurrentMemory": 16384.0
			}
		]`))
	}))
	defer server.Close()

	// Create fresh command
	cmd := &cobra.Command{
		Use:  "vio",
		RunE: vioCmd.RunE,
	}
	cmd.Flags().StringVarP(&hmc, "hmc", "H", "", "HMC hostname")
	cmd.Flags().StringVarP(&token, "token", "t", "", "Token")

	cmd.SetArgs([]string{
		"-H", server.URL,
		"-t", "test-token",
	})

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.Execute()

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("VIO command failed: %v", err)
	}

	output := buf.String()

	// Check for compact output headers (default mode)
	if !strings.Contains(output, "ID") {
		t.Errorf("Output should contain ID header, got: %s", output)
	}
	if !strings.Contains(output, "Name") {
		t.Errorf("Output should contain Name header, got: %s", output)
	}

	// Check for data
	if !strings.Contains(output, "vios1") {
		t.Errorf("Output should contain vios1, got: %s", output)
	}
	if !strings.Contains(output, "vios2") {
		t.Errorf("Output should contain vios2, got: %s", output)
	}
	if !strings.Contains(output, "running") {
		t.Errorf("Output should contain 'running' state, got: %s", output)
	}
	if !strings.Contains(output, "3.1.2.21") {
		t.Errorf("Output should contain OS version, got: %s", output)
	}
}

func TestVioCommand_VerboseMode(t *testing.T) {
	// Mock HMC server
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"UUID": "vio-uuid-1",
				"PartitionID": 1,
				"PartitionName": "vios1",
				"PartitionType": "Virtual IO Server",
				"PartitionState": "running",
				"RMCState": "active",
				"OperatingSystemVersion": "3.1.2.21",
				"ResourceMonitoringIPAddress": "192.168.1.10",
				"SystemName": "TestSystem1",
				"CurrentProcessors": 2,
				"CurrentMemory": 8192.0
			}
		]`))
	}))
	defer server.Close()

	// Create fresh command
	cmd := &cobra.Command{
		Use:  "vio",
		RunE: vioCmd.RunE,
	}
	cmd.Flags().StringVarP(&hmc, "hmc", "H", "", "HMC hostname")
	cmd.Flags().StringVarP(&token, "token", "t", "", "Token")
	cmd.Flags().BoolVarP(&verboseVIO, "verbose", "v", false, "Verbose output")

	cmd.SetArgs([]string{
		"-H", server.URL,
		"-t", "test-token",
		"-v",
	})

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.Execute()

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("VIO command failed: %v", err)
	}

	output := buf.String()

	// Check for verbose output headers
	if !strings.Contains(output, "UUID") {
		t.Errorf("Verbose output should contain UUID header, got: %s", output)
	}
	if !strings.Contains(output, "System") {
		t.Errorf("Verbose output should contain System header, got: %s", output)
	}
	if !strings.Contains(output, "TestSystem1") {
		t.Errorf("Verbose output should contain system name, got: %s", output)
	}
	if !strings.Contains(output, "vio-uuid-1") {
		t.Errorf("Verbose output should contain UUID value, got: %s", output)
	}
}

func TestVioCommand_JSONOutput(t *testing.T) {
	// Mock HMC server
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"UUID": "vio-uuid-1",
				"PartitionID": 1,
				"PartitionName": "vios1",
				"PartitionType": "Virtual IO Server",
				"PartitionState": "running",
				"RMCState": "active",
				"OperatingSystemVersion": "3.1.2.21",
				"CurrentProcessors": 2,
				"CurrentMemory": 8192.0
			}
		]`))
	}))
	defer server.Close()

	// Create fresh command
	cmd := &cobra.Command{
		Use:  "vio",
		RunE: vioCmd.RunE,
	}
	cmd.Flags().StringVarP(&hmc, "hmc", "H", "", "HMC hostname")
	cmd.Flags().StringVarP(&token, "token", "t", "", "Token")
	cmd.Flags().BoolVarP(&showAllVIOFields, "all", "a", false, "Show all fields")

	cmd.SetArgs([]string{
		"-H", server.URL,
		"-t", "test-token",
		"-a",
	})

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := cmd.Execute()

	w.Close()
	os.Stdout = oldStdout

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("VIO command failed: %v", err)
	}

	output := buf.String()

	// Check for JSON output
	if !strings.Contains(output, `"UUID"`) {
		t.Errorf("JSON output should contain UUID field, got: %s", output)
	}
	if !strings.Contains(output, `"PartitionName"`) {
		t.Errorf("JSON output should contain PartitionName field, got: %s", output)
	}
	if !strings.Contains(output, `"vios1"`) {
		t.Errorf("JSON output should contain vios1 value, got: %s", output)
	}
}

func TestVioCommand_MissingParameters(t *testing.T) {
	tests := []struct {
		name    string
		hmc     string
		token   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "missing HMC",
			hmc:     "",
			token:   "test-token",
			wantErr: true,
			errMsg:  "HMC",
		},
		{
			name:    "missing token",
			hmc:     "test-hmc",
			token:   "",
			wantErr: true,
			errMsg:  "TOKEN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fresh command
			cmd := &cobra.Command{
				Use:  "vio",
				RunE: vioCmd.RunE,
			}

			// Set global variables
			hmc = tt.hmc
			token = tt.token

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
