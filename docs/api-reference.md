# API Reference

Technical reference for the HMC REST API and the Go client implementation.

## HMC REST API Overview

The IBM PowerVM Hardware Management Console (HMC) provides a RESTful API for managing Power Systems.

### Base URL

```
https://<hmc-hostname>:443/rest/api
```

### Authentication

The API uses session-based authentication with XML requests.

## API Endpoints

### 1. Login (Authentication)

**Endpoint:** `PUT /rest/api/web/Logon`

**Request Headers:**
```
Content-Type: application/vnd.ibm.powervm.web+xml; type=LogonRequest
Accept: application/vnd.ibm.powervm.web+xml; type=LogonResponse
X-Audit-Memento: hmc_login
```

**Request Body (XML):**
```xml
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<LogonRequest xmlns="http://www.ibm.com/xmlns/systems/power/firmware/web/mc/2012_10/" schemaVersion="V1_1_0">
  <Metadata><Atom/></Metadata>
  <UserID kb="CUR" kxe="false">username</UserID>
  <Password kb="CUR" kxe="false">password</Password>
</LogonRequest>
```

**Response:**
- **Status:** 200 OK
- **Header:** `X-API-Session: <token>`
- **Body:** XML containing the session token

**Go implementation:**
```go
token, err := client.Login("username", "password")
```

---

### 2. Managed Systems (Quick Properties)

**Endpoint:** `GET /rest/api/uom/ManagedSystem/quick/All`

**Request Headers:**
```
X-API-Session: <token>
Accept: application/json
```

**Response (JSON):**
```json
[
  {
    "UUID": "12345678-1234-1234-1234-123456789012",
    "SystemName": "PowerS922",
    "MTMS": "9009-22A*1234567",
    "State": "operating",
    "SystemFirmware": "VH950_099",
    "SystemLocation": "Room 1"
  }
]
```

**Go implementation:**
```go
var systems []ManagedSystem
err := client.GetJSON("/uom/ManagedSystem/quick/All", &systems)
```

---

### 3. Logical Partitions (Quick Properties)

**Endpoint:** `GET /rest/api/uom/LogicalPartition/quick/All`

**Request Headers:**
```
X-API-Session: <token>
Accept: application/json
```

**Response (JSON):**
```json
[
  {
    "UUID": "abcd1234-5678-90ab-cdef-123456789012",
    "PartitionID": 1,
    "PartitionName": "prod-lpar1",
    "PartitionType": "AIX/Linux",
    "PartitionState": "running",
    "RMCState": "active",
    "OperatingSystemVersion": "AIX 7.2",
    "CurrentMemory": 4096,
    "CurrentProcessors": 2
  }
]
```

**Go implementation:**
```go
var lpars []LogicalPartition
err := client.GetJSON("/uom/LogicalPartition/quick/All", &lpars)
```

---

### 4. Retrieve LPAR Profiles

**Endpoint:** `GET /rest/api/uom/LogicalPartition/<lpar-uuid>/LogicalPartitionProfile`

**Request Headers:**
```
X-API-Session: <token>
Accept: application/json
```

**Response (JSON, shortened):**
```json
{
  "feed": {
    "entries": [
      {
        "content": {
          "LogicalPartitionProfile": {
            "ProfileName": "default_profile",
            "Atom": { "AtomID": "ab2751fa-60a7-3e9a-8d55-bf8384da53f5" },
            "ProfileMemory": {
              "MinimumMemory": 1024,
              "DesiredMemory": 4096,
              "MaximumMemory": 8192
            },
            "ProcessorAttributes": {
              "HasDedicatedProcessors": false,
              "SharingMode": "uncapped",
              "SharedProcessorConfiguration": {
                "DesiredProcessingUnits": 0.5,
                "DesiredVirtualProcessors": 2
              }
            }
          }
        }
      }
    ]
  }
}
```

**Specific profile:**
```
GET /rest/api/uom/LogicalPartition/<lpar-uuid>/LogicalPartitionProfile/<profile-uuid>
```

**Go implementation:**
```go
body, err := client.Get(
    "/uom/LogicalPartition/"+lparUUID+"/LogicalPartitionProfile",
    "application/json",
)
```

---

### 5. Virtual I/O Servers (Quick Properties)

**Endpoint:** `GET /rest/api/uom/VirtualIOServer/quick/All`

**Request Headers:**
```
X-API-Session: <token>
Accept: application/json
```

**Go implementation:**
```go
var vios []VirtualIOServer
err := client.GetJSON("/uom/VirtualIOServer/quick/All", &vios)
```

---

## Go Client Implementation

### Client Structure

```go
type Client struct {
    BaseURL    string
    HTTPClient *http.Client
    Token      string
}
```

### Creating a Client

```go
client := client.NewClient("hmc.example.com")
```

**Features:**
- TLS with `InsecureSkipVerify` (for self-signed certificates)
- Cookie jar for session management
- 30-second timeout
- Automatic URL construction

### Methods

#### Login

```go
func (c *Client) Login(username, password string) (string, error)
```

**Example:**
```go
token, err := client.Login("admin", "password")
if err != nil {
    log.Fatal(err)
}
client.Token = token
```

#### GET Request

```go
func (c *Client) Get(path string, acceptType string) ([]byte, error)
```

**Example:**
```go
body, err := client.Get("/uom/ManagedSystem/quick/All", "application/json")
```

#### JSON GET

```go
func (c *Client) GetJSON(path string, v interface{}) error
```

**Example:**
```go
var systems []ManagedSystem
err := client.GetJSON("/uom/ManagedSystem/quick/All", &systems)
```

---

## Data Structures

### ManagedSystem

```go
type ManagedSystem struct {
    UUID           string `json:"UUID"`
    SystemName     string `json:"SystemName"`
    MTMS           string `json:"MTMS"`
    State          string `json:"State"`
    Firmware       string `json:"SystemFirmware"`
    SystemLocation string `json:"SystemLocation"`
}
```

### LogicalPartition

Excerpt; see `cmd/lpar.go` for all fields.

```go
type LogicalPartition struct {
    UUID                   string `json:"UUID"`
    PartitionID            int    `json:"PartitionID"`
    PartitionName          string `json:"PartitionName"`
    PartitionType          string `json:"PartitionType"`
    PartitionState         string `json:"PartitionState"`
    RMCState               string `json:"RMCState"`
    OperatingSystemVersion string `json:"OperatingSystemVersion"`
}
```

---

## Error Handling

### HTTP Status Codes

| Code | Meaning | Description |
|------|-----------|--------|
| 200 | OK | Success |
| 400 | Bad Request | Invalid request |
| 401 | Unauthorized | Authentication failed |
| 403 | Forbidden | No permission |
| 404 | Not Found | Resource not found |
| 500 | Internal Server Error | Server error |

### Error Wrapping

```go
if err != nil {
    return fmt.Errorf("failed to get systems: %w", err)
}
```

### Error Examples

**Login error:**
```go
token, err := client.Login("user", "wrong-pass")
// err: "no token found in response: <response body>"
```

**API error:**
```go
body, err := client.Get("/invalid/path", "application/json")
// err: "HTTP 404: <response body>"
```

**JSON parse error:**
```go
var systems []ManagedSystem
err := client.GetJSON("/path", &systems)
// err: "failed to parse JSON: invalid character..."
```

---

## Security

### TLS Configuration

```go
Transport: &http.Transport{
    TLSClientConfig: &tls.Config{
        InsecureSkipVerify: true,
    },
}
```

**Note:** `InsecureSkipVerify` is common in internal HMC environments with self-signed certificates.

### Session Management

- Tokens have a limited lifetime
- Tokens should be stored securely
- Tokens should not appear in logs

### Best Practices

1. **Do not hardcode credentials**
   ```go
   username := os.Getenv("HMC_USER")
   password := os.Getenv("PASS")
   ```

2. **Do not ignore errors**
   ```go
   if err != nil {
       return fmt.Errorf("operation failed: %w", err)
   }
   ```

3. **Set timeouts**
   ```go
   HTTPClient: &http.Client{
       Timeout: 30 * time.Second,
   }
   ```

4. **Use context** (for future extensions)
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
   defer cancel()
   ```

---

## API Limits and Quotas

- **Concurrent Requests:** A maximum of 10 concurrent requests is recommended
- **Rate Limiting:** No official limits, but reasonable use is recommended
- **Session Timeout:** Typically 30-60 minutes of inactivity
- **Max Response Size:** Depends on the HMC configuration

---

## Debugging

### Debug Flag

`--debug` (`-d`) logs all requests and responses, including the response body. This can include session tokens:

```bash
hmc-cli sysinfo -H hmc.example.com -t $TOKEN --debug
```

### Logging HTTP Traffic

```go
// In client.go for debugging
import "net/http/httputil"

req, _ := http.NewRequest("GET", url, nil)
dump, _ := httputil.DumpRequestOut(req, true)
fmt.Printf("%s\n", dump)
```

### Testing with curl

```bash
curl -vk \
  -H "X-API-Session: $TOKEN" \
  -H "Accept: application/json" \
  "https://hmc.example.com:443/rest/api/uom/ManagedSystem/quick/All"
```

---

## Further Resources

- **IBM PowerVM REST API documentation:** [IBM Knowledge Center](https://www.ibm.com/docs/en/power-systems)
- **HMC version:** Check the HMC version for API compatibility
- **API changes:** Watch for breaking changes between HMC versions

## Support

If you have API problems:
1. Check the HMC logs: `/var/hsc/log/`
2. Check the API version: `GET /rest/api/web/`
3. Contact IBM Support for API-specific questions
