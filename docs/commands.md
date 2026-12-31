# Command Reference

Complete reference for all `hmc-cli` commands. Run `hmc-cli <command> --help` for the built-in help.

## Overview

| Command | Description |
|---------|-------------|
| [`login`](#login) | Log in to the HMC and print a session token |
| [`sysinfo`](#sysinfo) | List all managed systems |
| [`lpar`](#lpar) | List all logical partitions |
| [`lpar-profiles`](#lpar-profiles) | Retrieve LPAR profiles |
| [`vio`](#vio) | List all Virtual I/O Servers |
| `completion` | Generate a shell completion script |

## Global Flags

These flags are available for all commands:

| Flag | Short | Description | Environment Variable |
|------|-------|-------------|----------------------|
| `--hmc` | `-H` | HMC hostname or IP address | `HMC` |
| `--token` | `-t` | X-API-Session token | `TOKEN` |
| `--hmc-file` | `-f` | JSON file with multiple HMC targets | `HMC_FILE` |
| `--debug` | `-d` | Enable debug logging | - |
| `--help` | `-h` | Show help | - |

`hmc-cli --version` (`-v`) shows the version. This flag is only available without a command; for `vio`, `-v` means `--verbose`.

> **Warning:** `--debug` logs complete HMC responses, which can include session tokens. Do not share debug output unchecked.

## Multiple HMCs

With `--hmc-file`, a command runs against every HMC listed in a JSON file. See [hmc.example.json](../hmc.example.json) for a template:

```json
[
  { "host": "hmc1.example.com", "user": "your-username", "password": "your-password" },
  { "host": "hmc2.example.com", "user": "your-username", "password": "your-password" }
]
```

```bash
hmc-cli sysinfo -f hmc.json
```

- The tool logs in to each HMC with the credentials from the file. `--hmc` and `--token` are ignored.
- The output of each HMC starts with a `=== <host> ===` header.
- If an HMC fails, a message is written to stderr and the next HMC is processed. If at least one HMC failed, the exit code is `1`.
- The file contains passwords. Restrict its permissions (`chmod 600 hmc.json`) and never commit it.

## Commands

### login

Authenticate with the HMC and print the session token.

| Flag | Short | Description | Environment Variable |
|------|-------|-------------|----------------------|
| `--user` | `-u` | HMC username | `HMC_USER` |
| `--password` | `-p` | HMC password | `PASS` |

```bash
# With flags
token=$(hmc-cli login -H hmc.example.com -u admin -p 'password')

# With environment variables
export HMC=hmc.example.com
export HMC_USER=admin
export PASS='password'
export TOKEN=$(hmc-cli login)
```

With `--hmc-file`, `login` still requires `--user` and `--password` to be set, but uses the credentials from the file.

---

### sysinfo

List all managed systems. This command has no flags of its own.

```bash
hmc-cli sysinfo -H hmc.example.com -t $token
```

**Output columns:** UUID, SystemName, MTMS, State, Firmware, Location

---

### lpar

List all logical partitions.

| Flag | Short | Description |
|------|-------|-------------|
| `--all` | `-a` | Show all fields in JSON format |

```bash
# Table
hmc-cli lpar -H hmc.example.com -t $token

# All fields as JSON
hmc-cli lpar -H hmc.example.com -t $token -a
```

**Output columns:** UUID, ID, Name, Type, State, RMC, IP, OS

**JSON fields (`-a`):**
UUID, PartitionID, PartitionName, PartitionType, PartitionState, RMCState, OperatingSystemVersion, OperatingSystemType, Description, MemoryMode, MigrationState, PowerManagementMode, IsVirtualServiceAttentionLEDOn, AllocatedVirtualProcessors, ResourceMonitoringIPAddress, HasPhysicalIO, SystemName, SharingMode, MigrationDisable, CurrentProcessors, LastActivatedProfile, CurrentUncappedWeight, RemoteRestartState, HasDedicatedProcessors, AssociatedManagedSystem, ReferenceCode, CurrentProcessingUnits, CurrentMemory, ProgressState

---

### lpar-profiles

Retrieve all profiles or a specific profile of an LPAR.

| Flag | Short | Description | Environment Variable |
|------|-------|-------------|----------------------|
| `--lpar` | `-l` | UUID of the LPAR | `LPARUUID` |
| `--profile` | `-p` | Profile name or UUID (all profiles if empty) | `LPARPROFILE` |
| `--list-names` | `-n` | List only profile names and UUIDs | - |
| `--output` | `-o` | `default` (formatted JSON) or `json` (JSON as returned by the HMC) | - |

```bash
# All profiles
hmc-cli lpar-profiles -H hmc.example.com -t $token -l $LPARUUID

# Names and UUIDs only
hmc-cli lpar-profiles -H hmc.example.com -t $token -l $LPARUUID -n

# Specific profile, by name or UUID
hmc-cli lpar-profiles -H hmc.example.com -t $token -l $LPARUUID -p default_profile

# Unformatted JSON
hmc-cli lpar-profiles -H hmc.example.com -t $token -l $LPARUUID -o json
```

XML output is not supported.

---

### vio

List all Virtual I/O Servers.

| Flag | Short | Description |
|------|-------|-------------|
| `--verbose` | `-v` | Also show UUID, IP address and system name |
| `--all` | `-a` | Show all fields in JSON format |

```bash
hmc-cli vio -H hmc.example.com -t $token
hmc-cli vio -H hmc.example.com -t $token -v
```

**Output columns:** ID, Name, State, RMC, OS Version, CPU, Memory(GB)

See [VIO Command Examples](vio-examples.md) for sample output.

## Environment Variables

| Variable | Flag | Used By |
|----------|------|---------|
| `HMC` | `--hmc` | All commands |
| `TOKEN` | `--token` | All commands except `login` |
| `HMC_FILE` | `--hmc-file` | All commands |
| `HMC_USER` | `--user` | `login` |
| `PASS` | `--password` | `login` |
| `LPARUUID` | `--lpar` | `lpar-profiles` |
| `LPARPROFILE` | `--profile` | `lpar-profiles` |

Command-line flags override environment variables. See [.env.example](../.env.example) for a template.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Error, e.g. missing parameters, failed login or HTTP error; with `--hmc-file`, also if at least one HMC failed |

## Tips

1. **Use a `.env` file:**
   ```bash
   cp .env.example .env    # then adjust the values
   source .env
   export TOKEN=$(hmc-cli login)
   ```

2. **Filter JSON output with `jq`:**
   ```bash
   hmc-cli lpar -a | jq '.[] | select(.PartitionState=="running")'
   ```

3. **Print selected fields as a table:**
   ```bash
   hmc-cli lpar -a | jq -r '.[]
     | select(.PartitionState=="running" and .OperatingSystemType=="Linux")
     | [.SystemName, .PartitionName, .CurrentProcessors, .CurrentMemory]
     | @tsv'
   ```
