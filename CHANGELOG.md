# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v0.1.1] - 2026-12-31

### Added
- Binary for AIX on IBM Power (`hmc-cli-aix-ppc64`, requires POWER8 or later)
- Prebuilt binaries for all platforms with SHA-256 checksums on the GitHub releases page

## [v0.1.0] - 2026-12-31

### License
- Released under the Apache License 2.0

### Added
- Initial release of hmc-cli Go implementation
- Port of the Bash scripts for querying the HMC to Go
- `login` command - Authenticate with HMC and obtain session token
- `sysinfo` command - List all Managed Systems
- `sysinfo` shows hypervisor firmware level and location
- `vio` command - List Virtual I/O Servers
- `--hmc-file` / `-f` flag - Query multiple HMCs from a JSON file
- `--debug` / `-d` flag - Enable debug logging
- `lpar` command - List all Logical Partitions with IP address
- `lpar -a` flag - Show all LPAR fields in JSON format (30+ fields)
- `lpar-profiles` command - Retrieve LPAR profile information (JSON)
- Version flag `--version` / `-v` to display version information
- Support for environment variables (HMC, TOKEN, HMC_USER, PASS, etc.)
- Cross-platform support (Linux, macOS, Windows)
- Comprehensive documentation (8 files in docs/)
- Unit tests for client and commands
- Makefile for build automation
- .gitignore with security patterns

### Features
- Single binary with no external dependencies
- Structured JSON parsing with type safety
- TLS support with InsecureSkipVerify for self-signed certificates
- Cookie-based session management
- Tabular output for human readability
- JSON output for machine processing
- Error handling with meaningful messages

### Documentation
- README.md - Main project documentation
- docs/installation.md - Installation guide
- docs/quickstart.md - Quick start guide
- docs/commands.md - Complete command reference
- docs/examples.md - 12 practical examples
- docs/vio-examples.md - VIO command examples
- docs/api-reference.md - HMC REST API reference
- docs/development.md - Developer guide

### Technical Details
- Go 1.27.5
- Cobra v1.10.2 for CLI framework
- HTTP client with custom TLS configuration
- Support for scientific notation in API responses (CurrentMemory as float64)

### Migration from Bash
- Flag change: `-H` instead of `-h` for HMC hostname (due to help flag)
- `LPAR_UUID` and `PROFILE_UUID` renamed to `LPARUUID` and `LPARPROFILE`
- XML output of LPAR profiles is no longer available
- All errors return exit code 1

[v0.1.1]: https://github.com/ALutz273/hmc-cli/releases/tag/v0.1.1
[v0.1.0]: https://github.com/ALutz273/hmc-cli/tree/v0.1.0
