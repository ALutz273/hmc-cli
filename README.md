# HMC REST API CLI Tool

A command-line tool, written in Go, for managing the IBM PowerVM Hardware Management Console (HMC) via its REST API.

**Status:** v0.1.1

## ✨ Features

- ✅ **Single binary** - No `curl`, `jq` or other external tools required
- ✅ **Cross-platform** - Linux (amd64, arm64, ppc64le), AIX (ppc64), macOS, Windows
- ✅ **Multiple HMCs** - Query several HMCs with one command
- ✅ **Table or JSON output** - Readable in the terminal, easy to process in scripts
- ✅ **Environment variables** - Flexible configuration

## 📦 Installation

Download the binary for your platform from the [releases page](https://github.com/ALutz273/hmc-cli/releases), or build it from source with Go 1.27.5 or later:

```bash
# Build ./hmc-cli
make build

# Show the version
./hmc-cli --version
```

`make install` installs the binary to `$GOPATH/bin`. See the [Installation Guide](docs/installation.md) for details.

## 🚀 Quick Start

```bash
# Log in and store the session token
token=$(./hmc-cli login -H hmc.example.com -u admin -p 'password')

# List managed systems
./hmc-cli sysinfo -H hmc.example.com -t $token

# List LPARs
./hmc-cli lpar -H hmc.example.com -t $token
```

**Output of `lpar`:**
```
UUID                                  ID  Name        Type       State    RMC     IP            OS
abcd1234-5678-90ab-cdef-123456789012  1   prod-lpar1  AIX/Linux  running  active  192.168.1.20  AIX 7.2
```

## 🔧 Commands

| Command | Description |
|---------|-------------|
| `login` | Log in and print a session token |
| `sysinfo` | List managed systems |
| `lpar` | List logical partitions |
| `lpar-profiles` | Retrieve LPAR profiles |
| `vio` | List Virtual I/O Servers |

Run `./hmc-cli <command> --help` for help, or see the [Command Reference](docs/commands.md) for all flags.

## 💡 Usage

### Environment Variables

With environment variables, you can omit the flags:

```bash
cp .env.example .env    # then adjust the values
source .env
export TOKEN=$(./hmc-cli login)

./hmc-cli sysinfo
./hmc-cli lpar
```

The following examples assume that `HMC` and `TOKEN` are set.

### Multiple HMCs

No separate login is needed; the credentials are read from the file:

```bash
cp hmc.example.json hmc.json    # then enter your HMCs
./hmc-cli sysinfo -f hmc.json
```

`.env` and `hmc.json` contain passwords. Both are listed in `.gitignore`; never commit them.

### LPARs and Virtual I/O Servers

```bash
# All LPAR fields as JSON
./hmc-cli lpar -a

# Running LPARs only
./hmc-cli lpar -a | jq '.[] | select(.PartitionState=="running")'

# Virtual I/O Servers, with extended information
./hmc-cli vio -v
```

### LPAR Profiles

```bash
# All profiles
./hmc-cli lpar-profiles -l "$LPARUUID"

# Names and UUIDs only
./hmc-cli lpar-profiles -l "$LPARUUID" -n

# Specific profile, by name or UUID
./hmc-cli lpar-profiles -l "$LPARUUID" -p default_profile
```

More examples in [docs/examples.md](docs/examples.md).

## 🔒 Security Notes

- TLS certificates are **not verified**, because HMCs often use self-signed certificates. Use the tool only in trusted networks.
- `--debug` logs complete HMC responses, which can include session tokens.

## 📖 Documentation

- [Quick Start](docs/quickstart.md) - First steps
- [Command Reference](docs/commands.md) - All commands and flags
- [Examples](docs/examples.md) - Practical use cases
- [VIO Examples](docs/vio-examples.md) - Output modes of the `vio` command
- [API Reference](docs/api-reference.md) - Technical details
- [Development](docs/development.md) - For developers
- [Changelog](CHANGELOG.md) - Version history

## 🔄 Differences from the Bash Scripts

This tool replaces an earlier collection of Bash scripts, which is no longer maintained:

- `-H` instead of `-h` for the HMC hostname (because `-h` is reserved for help)
- `LPAR_UUID` and `PROFILE_UUID` are now called `LPARUUID` and `LPARPROFILE`
- Profiles are available as JSON only, not as XML
- All errors return exit code `1`

## 🛠️ Development

```bash
make test             # Run the tests
make lint             # Run go vet and check formatting
make cross-compile    # Build for all platforms
```

See the [Development Guide](docs/development.md) for details.

## 📝 License

Copyright (C) 2026 Andre Lutz

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for the full text.

Unless required by applicable law or agreed to in writing, this software is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
