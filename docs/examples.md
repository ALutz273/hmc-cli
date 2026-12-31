# Examples

Practical examples of common use cases for the HMC CLI Tool.

## Basic Workflows

### 1. Daily System Overview

```bash
#!/bin/bash
# daily-check.sh - Daily check of all systems

export HMC=hmc.example.com
export HMC_USER=admin
export PASS='password'

# Login
echo "=== Login ==="
TOKEN=$(hmc-cli login)
export TOKEN

# Managed Systems
echo -e "\n=== Managed Systems ==="
hmc-cli sysinfo

# LPARs
echo -e "\n=== LPARs ==="
hmc-cli lpar

echo -e "\n=== Check complete ==="
```

### 2. Monitor LPAR Status

```bash
#!/bin/bash
# monitor-lpars.sh - Monitors LPAR status

HMC=hmc.example.com
TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Show running LPARs only
hmc-cli lpar -H $HMC -t $TOKEN | grep "running"

# Number of running LPARs
running_count=$(hmc-cli lpar -H $HMC -t $TOKEN | grep -c "running")
echo "Running LPARs: $running_count"
```

### 3. Show LPARs with All Details

```bash
#!/bin/bash
# lpar-details.sh - Shows all LPAR details

HMC=hmc.example.com
TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Show all fields in JSON format
hmc-cli lpar -H $HMC -t $TOKEN -a

# Running LPARs only, with all details
hmc-cli lpar -H $HMC -t $TOKEN -a | jq '.[] | select(.PartitionState=="running")'

# Details of a specific LPAR
hmc-cli lpar -H $HMC -t $TOKEN -a | jq '.[] | select(.PartitionName=="my-lpar")'

# LPARs with more than 4 GB RAM
hmc-cli lpar -H $HMC -t $TOKEN -a | jq '.[] | select(.CurrentMemory > 4096) | {Name: .PartitionName, Memory: .CurrentMemory, State: .PartitionState}'

# Group LPARs by system
hmc-cli lpar -H $HMC -t $TOKEN -a | jq 'group_by(.SystemName) | .[] | {System: .[0].SystemName, Count: length, LPARs: [.[].PartitionName]}'

# Memory overview
hmc-cli lpar -H $HMC -t $TOKEN -a | jq '[.[] | {Name: .PartitionName, Memory: .CurrentMemory, CPUs: .CurrentProcessors, State: .PartitionState}]'
```

### 4. Create a System Inventory

```bash
#!/bin/bash
# inventory.sh - Creates a system inventory

HMC=hmc.example.com
TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')
DATE=$(date +%Y%m%d)

# Save managed systems to a file
hmc-cli sysinfo -H $HMC -t $TOKEN > "inventory-systems-${DATE}.txt"

# Save LPARs to a file
hmc-cli lpar -H $HMC -t $TOKEN > "inventory-lpars-${DATE}.txt"

echo "Inventory created:"
echo "  - inventory-systems-${DATE}.txt"
echo "  - inventory-lpars-${DATE}.txt"
```

## LPAR Profiles

### 5. Export LPAR Profiles

```bash
#!/bin/bash
# export-lpar-profiles.sh - Exports all profiles of an LPAR

HMC=hmc.example.com
LPAR_UUID="abcd1234-5678-90ab-cdef-123456789012"
LPAR_NAME="prod-lpar1"

TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Formatted JSON
echo "Exporting profiles..."
hmc-cli lpar-profiles -H $HMC -t $TOKEN -l $LPAR_UUID \
  > "${LPAR_NAME}-profiles.json"

echo "Profiles exported:"
echo "  - ${LPAR_NAME}-profiles.json"
```

## Automation

### 6. Nightly Backup Script

```bash
#!/bin/bash
# nightly-backup.sh - Nightly backup of all configurations

BACKUP_DIR="/backup/hmc-configs"
DATE=$(date +%Y%m%d-%H%M%S)
HMC=hmc.example.com

# Create the backup directory
mkdir -p "${BACKUP_DIR}/${DATE}"
cd "${BACKUP_DIR}/${DATE}"

# Login
TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Back up managed systems
echo "Backing up managed systems..."
hmc-cli sysinfo -H $HMC -t $TOKEN > managed-systems.txt

# Back up LPARs
echo "Backing up LPARs..."
hmc-cli lpar -H $HMC -t $TOKEN > lpars.txt

# Back up LPAR profiles
echo "Backing up LPAR profiles..."
hmc-cli lpar -H $HMC -t $TOKEN | tail -n +2 | while read line; do
    LPAR_UUID=$(echo $line | awk '{print $1}')
    LPAR_NAME=$(echo $line | awk '{print $3}')
    
    echo "  - $LPAR_NAME"
    hmc-cli lpar-profiles -H $HMC -t $TOKEN -l $LPAR_UUID \
      > "profile-${LPAR_NAME}.json" 2>/dev/null || true
done

# Create the archive
cd ..
tar czf "hmc-backup-${DATE}.tar.gz" "${DATE}"
rm -rf "${DATE}"

echo "Backup complete: hmc-backup-${DATE}.tar.gz"

# Delete old backups (older than 30 days)
find "${BACKUP_DIR}" -name "hmc-backup-*.tar.gz" -mtime +30 -delete
```

### 7. Health Check with Notification

```bash
#!/bin/bash
# health-check.sh - Checks system health and sends a notification

HMC=hmc.example.com
ALERT_EMAIL="admin@example.com"

TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Check systems
SYSTEMS=$(hmc-cli sysinfo -H $HMC -t $TOKEN)
SYSTEM_COUNT=$(echo "$SYSTEMS" | tail -n +2 | wc -l)

# Check LPARs
LPARS=$(hmc-cli lpar -H $HMC -t $TOKEN)
TOTAL_LPARS=$(echo "$LPARS" | tail -n +2 | wc -l)
RUNNING_LPARS=$(echo "$LPARS" | grep -c "running")
INACTIVE_LPARS=$(echo "$LPARS" | grep -c "not activated")

# Create the report
REPORT=$(cat << EOF
HMC Health Check Report
=======================
Date: $(date)
HMC: $HMC

Managed Systems: $SYSTEM_COUNT
Total LPARs: $TOTAL_LPARS
  - Running: $RUNNING_LPARS
  - Inactive: $INACTIVE_LPARS

Systems:
$SYSTEMS

LPARs:
$LPARS
EOF
)

# Print the report
echo "$REPORT"

# Send an email if there are problems
if [ $RUNNING_LPARS -lt 5 ]; then
    echo "$REPORT" | mail -s "HMC Alert: Few running LPARs" $ALERT_EMAIL
fi
```

## Integration with Other Tools

### 8. Ansible Integration

```yaml
# playbook.yml - Ansible playbook using the HMC CLI
---
- name: HMC Management
  hosts: localhost
  vars:
    hmc_host: hmc.example.com
    hmc_user: admin
    hmc_pass: password
  
  tasks:
    - name: Login to HMC
      shell: hmc-cli login -H {{ hmc_host }} -u {{ hmc_user }} -p '{{ hmc_pass }}'
      register: hmc_token
      no_log: true
    
    - name: Get Managed Systems
      shell: hmc-cli sysinfo -H {{ hmc_host }} -t {{ hmc_token.stdout }}
      register: systems
    
    - name: Display Systems
      debug:
        msg: "{{ systems.stdout_lines }}"
    
    - name: Get LPARs
      shell: hmc-cli lpar -H {{ hmc_host }} -t {{ hmc_token.stdout }}
      register: lpars
    
    - name: Display LPARs
      debug:
        msg: "{{ lpars.stdout_lines }}"
```

### 9. Monitoring with Prometheus

```bash
#!/bin/bash
# hmc-exporter.sh - Prometheus exporter for HMC metrics

HMC=hmc.example.com
METRICS_FILE="/var/lib/prometheus/node-exporter/hmc.prom"

# Login
TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Collect metrics
TOTAL_SYSTEMS=$(hmc-cli sysinfo -H $HMC -t $TOKEN | tail -n +2 | wc -l)
TOTAL_LPARS=$(hmc-cli lpar -H $HMC -t $TOKEN | tail -n +2 | wc -l)
RUNNING_LPARS=$(hmc-cli lpar -H $HMC -t $TOKEN | grep -c "running")

# Prometheus format
cat > "$METRICS_FILE" << EOF
# HELP hmc_managed_systems Total number of managed systems
# TYPE hmc_managed_systems gauge
hmc_managed_systems{hmc="$HMC"} $TOTAL_SYSTEMS

# HELP hmc_lpars_total Total number of LPARs
# TYPE hmc_lpars_total gauge
hmc_lpars_total{hmc="$HMC"} $TOTAL_LPARS

# HELP hmc_lpars_running Number of running LPARs
# TYPE hmc_lpars_running gauge
hmc_lpars_running{hmc="$HMC"} $RUNNING_LPARS
EOF

echo "Metrics updated: $METRICS_FILE"
```

### 10. JSON Processing with jq

```bash
#!/bin/bash
# analyze-profiles.sh - Analyzes LPAR profiles with jq

HMC=hmc.example.com
LPAR_UUID="abcd1234-5678-90ab-cdef-123456789012"

TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password')

# Retrieve profiles
PROFILES=$(hmc-cli lpar-profiles -H $HMC -t $TOKEN -l $LPAR_UUID)

# Analyze with jq
echo "=== Profile Analysis ==="

# Number of profiles
echo "Number of profiles: $(echo "$PROFILES" | jq '.feed.entries | length')"

# Profile names
echo -e "\nProfile names:"
echo "$PROFILES" | jq -r '.feed.entries[].content.LogicalPartitionProfile.ProfileName'

# Memory configuration
echo -e "\nMemory configuration:"
echo "$PROFILES" | jq -r '.feed.entries[].content.LogicalPartitionProfile | "\(.ProfileName): \(.ProfileMemory.DesiredMemory) MB"'

# CPU configuration (shared processors)
echo -e "\nCPU configuration:"
echo "$PROFILES" | jq -r '.feed.entries[].content.LogicalPartitionProfile | "\(.ProfileName): \(.ProcessorAttributes.SharedProcessorConfiguration.DesiredVirtualProcessors) virtual processors"'
```

## Best Practices

### 11. Error Handling

```bash
#!/bin/bash
# robust-script.sh - Script with robust error handling

set -euo pipefail  # Strict error handling

HMC=hmc.example.com
LOG_FILE="/var/log/hmc-script.log"

# Logging function
log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

# Error handling
error_exit() {
    log "ERROR: $1"
    exit 1
}

# Log in with error handling
log "Logging in to HMC..."
TOKEN=$(hmc-cli login -H $HMC -u admin -p 'password' 2>&1) || error_exit "Login failed"
log "Login successful"

# Retrieve systems with error handling
log "Retrieving managed systems..."
if ! SYSTEMS=$(hmc-cli sysinfo -H $HMC -t $TOKEN 2>&1); then
    error_exit "Error retrieving systems: $SYSTEMS"
fi
log "Systems retrieved successfully"

# Retrieve LPARs with error handling
log "Retrieving LPARs..."
if ! LPARS=$(hmc-cli lpar -H $HMC -t $TOKEN 2>&1); then
    error_exit "Error retrieving LPARs: $LPARS"
fi
log "LPARs retrieved successfully"

log "Script completed successfully"
```

### 12. Credential Management

```bash
#!/bin/bash
# secure-credentials.sh - Secure credential management

# Read credentials from a secure vault
HMC=$(vault kv get -field=hostname secret/hmc)
HMC_USER=$(vault kv get -field=username secret/hmc)
HMC_PASS=$(vault kv get -field=password secret/hmc)

# Or from an encrypted file
# source <(gpg -d ~/.hmc-credentials.gpg)

# Set environment variables
export HMC
export HMC_USER
export PASS=$HMC_PASS

# Login
TOKEN=$(hmc-cli login)
export TOKEN

# Remove credentials from the environment
unset HMC_PASS
unset PASS

# Further commands...
hmc-cli sysinfo
hmc-cli lpar
```

## Further Resources

- [Command Reference](commands.md) - Detailed command documentation
- [API Reference](api-reference.md) - HMC REST API details
