# Quick Start

This guide walks you through your first steps with the HMC CLI Tool.

## Prerequisites

- HMC CLI Tool installed (see [Installation](installation.md))
- Access to an HMC via hostname/IP
- Valid HMC credentials (username and password)

## Basic Usage

### 1. Log In and Obtain a Token

```bash
# Using command-line flags
token=$(./hmc-cli login -H hmc.example.com -u ansible -p 'password')

# Show the token
echo $token
```

**Output:**
```
K1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7q8r9s0
```

### 2. List Managed Systems

```bash
./hmc-cli sysinfo -H hmc.example.com -t $token
```

**Output:**
```
UUID                                  SystemName  MTMS              State      Firmware   Location
12345678-1234-1234-1234-123456789012  server1     9009-22A*1234567  operating  VH950_099  Room 1
87654321-4321-4321-4321-210987654321  server2     9009-42A*1234567  operating  VH950_099  Room 2
```

### 3. List LPARs

```bash
./hmc-cli lpar -H hmc.example.com -t $token
```

**Output:**
```
UUID                                  ID  Name        Type       State          RMC       IP            OS
abcd1234-5678-90ab-cdef-123456789012  1   prod-lpar1  AIX/Linux  running        active    192.168.1.20  AIX 7.2
efab5678-90ab-cdef-1234-567890abcdef  2   test-lpar1  AIX/Linux  not activated  inactive                Unknown
```

## Using Environment Variables

For frequent use, you can set environment variables:

```bash
# Set environment variables
export HMC=hmc.example.com
export HMC_USER=ansible
export PASS='password'

# Log in without flags
token=$(./hmc-cli login)

# Token as environment variable
export TOKEN=$token

# Commands without flags
./hmc-cli sysinfo
./hmc-cli lpar
```

## Retrieving LPAR Profiles

### All Profiles of an LPAR (JSON)

```bash
# Determine the LPAR UUID
./hmc-cli lpar -H $HMC -t $token

# Retrieve the profiles
./hmc-cli lpar-profiles \
  -H $HMC \
  -t $token \
  -l abcd1234-5678-90ab-cdef-123456789012
```

### Specific Profile (by Name or UUID)

```bash
./hmc-cli lpar-profiles \
  -H $HMC \
  -t $token \
  -l abcd1234-5678-90ab-cdef-123456789012 \
  -p default_profile
```

### Names and UUIDs Only

```bash
./hmc-cli lpar-profiles \
  -H $HMC \
  -t $token \
  -l abcd1234-5678-90ab-cdef-123456789012 \
  -n
```

## Querying Multiple HMCs

Copy `hmc.example.json` to `hmc.json`, enter your HMCs and pass the file with `-f`. No separate login is needed:

```bash
./hmc-cli sysinfo -f hmc.json
./hmc-cli lpar -f hmc.json
```

## Tips and Tricks

### 1. Token Management

```bash
# Save the token to a file only you can read
umask 077
./hmc-cli login -H $HMC -u $HMC_USER -p $PASS > ~/.hmc-token

# Read the token from a file
token=$(cat ~/.hmc-token)
```

### 2. Using Pipes

```bash
# Filter JSON output with jq
./hmc-cli lpar -H $HMC -t $token -a | jq '.[] | select(.PartitionState=="running")'
```

### 3. Error Handling

```bash
# Check the exit code
if ./hmc-cli login -H $HMC -u $HMC_USER -p $PASS > /dev/null 2>&1; then
    echo "Login successful"
else
    echo "Login failed"
    exit 1
fi
```

### 4. Formatting Output

```bash
# Pretty-printed JSON (built in)
./hmc-cli lpar-profiles -H $HMC -t $token -l $LPARUUID

# Tabular output (built in)
./hmc-cli sysinfo -H $HMC -t $token
./hmc-cli lpar -H $HMC -t $token
```

## Common Errors

### "error: missing required variables"

Make sure that all required parameters are set:
- `-H` or `$HMC` for the HMC hostname
- `-t` or `$TOKEN` for the session token
- `-u` or `$HMC_USER` for the username (login only)
- `-p` or `$PASS` for the password (login only)

### "error: no token received"

Check that:
- The HMC is reachable
- The credentials are correct
- The network connection works

### "HTTP 401: ..."

The token has expired or is invalid. Log in again:

```bash
token=$(./hmc-cli login -H $HMC -u $HMC_USER -p $PASS)
```

## Next Steps

- [Command Reference](commands.md) - Detailed description of all commands
- [Examples](examples.md) - More practical examples
- [API Reference](api-reference.md) - Technical API details
