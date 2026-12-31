# hmc-cli Command Parameters

## Global Flags
- `-H, --hmc string` - HMC hostname/IP (can use HMC env var)
- `-t, --token string` - X-API-Session token (can use TOKEN env var)
- `-f, --hmc-file string` - JSON file with multiple HMC targets (can use HMC_FILE env var)
- `-d, --debug` - Enable debug logging
- `-v, --version` - Show version information (only without a command)

## Commands and Their Parameters

### login
Authenticates with the HMC REST API and returns an X-API-Session token
- `-u, --user string` - HMC username (can use HMC_USER env var)
- `-p, --password string` - HMC password (can use PASS env var)

### sysinfo
Lists all Managed Systems via HMC REST API (Quick Properties)
- No specific flags

### lpar
Lists all Logical Partitions via HMC REST API (Quick Properties)
- `-a, --all` - Show all fields in JSON format

### lpar-profiles
Retrieves all profiles or a specific profile of an LPAR via HMC REST API
- `-l, --lpar string` - UUID of the LPAR (can use LPARUUID env var)
- `-p, --profile string` - Profile name or UUID (can use LPARPROFILE env var, empty retrieves all profiles)
- `-n, --list-names` - List only profile names and UUIDs
- `-o, --output string` - Output format: `default` (pretty JSON) or `json`

### vio
Lists all Virtual I/O Servers via HMC REST API
- `-v, --verbose` - Show extended information including UUID and System name
- `-a, --all` - Show all fields in JSON format
