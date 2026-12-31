# HMC REST API CLI Tool - Documentation

Welcome to the documentation of the HMC REST API CLI Tool. This tool is a Go implementation for interacting with the IBM PowerVM Hardware Management Console (HMC) REST API.

## Table of Contents

1. [Installation](installation.md)
2. [Quick Start](quickstart.md)
3. [Command Reference](commands.md)
4. [API Reference](api-reference.md)
5. [Development](development.md)
6. [Examples](examples.md)
7. [VIO Examples](vio-examples.md)

## Overview

The HMC CLI Tool provides a unified interface for:

- **Authentication**: Login and session management
- **System management**: Querying managed systems
- **LPARs**: Listing logical partitions
- **Profile management**: Retrieving LPAR profiles
- **Virtual I/O Servers**: Listing all VIOS
- **Multiple HMCs**: Querying several HMCs with one command

## Key Features

- ✅ **Single Binary**: No external dependencies required
- ✅ **Cross-Platform**: Linux, AIX, macOS, Windows
- ✅ **Type-Safe**: Structured JSON processing
- ✅ **Environment Variables**: Flexible configuration
- ✅ **Easy Migration**: Replaces the original Bash scripts

## Quick Start

```bash
# Installation
make build

# Login
token=$(./hmc-cli login -H hmc.example.com -u admin -p 'password')

# List managed systems
./hmc-cli sysinfo -H hmc.example.com -t $token

# List LPARs
./hmc-cli lpar -H hmc.example.com -t $token
```

## Support

If you have questions or problems:
- See [Examples](examples.md) for common use cases
- See the [API Reference](api-reference.md) for detailed information

## License

This project is licensed under the Apache License 2.0.
