# VIO Command Examples

The `hmc-cli vio` command lists all Virtual I/O Servers with three different output modes.

## Default Mode (Compact)

Clean, compact output similar to `sysinfo` command:

```bash
hmc-cli vio -H hmc.example.com -t <token>
```

**Output:**
```
ID  Name   State    RMC     OS Version  CPU  Memory(GB)
1   vios1  running  active  3.1.2.21    2    8.0
2   vios2  running  active  3.1.2.21    4    16.0
```

## Verbose Mode (-v)

Extended information including UUID, IP address, and system name:

```bash
hmc-cli vio -H hmc.example.com -t <token> -v
```

**Output:**
```
UUID        ID  Name   State    RMC     IP Address    OS Version  CPU  Memory(GB)  System
vio-uuid-1  1   vios1  running  active  192.168.1.10  3.1.2.21    2    8.00        Server1
vio-uuid-2  2   vios2  running  active  192.168.1.11  3.1.2.21    4    16.00       Server2
```

## JSON Mode (-a)

Complete JSON output with all available fields (optional):

```bash
hmc-cli vio -H hmc.example.com -t <token> -a
```

**Output:**
```json
[
  {
    "UUID": "vio-uuid-1",
    "PartitionID": 1,
    "PartitionName": "vios1",
    "PartitionType": "Virtual IO Server",
    "PartitionState": "running",
    "RMCState": "active",
    "OperatingSystemVersion": "3.1.2.21",
    "ResourceMonitoringIPAddress": "192.168.1.10",
    "SystemName": "Server1",
    "CurrentProcessors": 2,
    "CurrentMemory": 8192.0,
    "VirtualSCSIAdapters": [],
    "VirtualFibreChannelAdapters": [],
    "VirtualEthernetAdapters": []
  }
]
```

## Environment Variables

You can use environment variables instead of flags:

```bash
export HMC=hmc.example.com
export TOKEN=your-session-token

hmc-cli vio           # Default compact mode
hmc-cli vio -v        # Verbose mode
hmc-cli vio -a        # JSON mode
```
