# Installation

## Prerequisites

- Go 1.27.5 or later (for building from source)
- Access to an IBM PowerVM HMC

## Installing from Source

### 1. Clone the Repository

```bash
git clone https://github.com/ALutz273/hmc-cli.git
cd hmc-cli
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Build the Binary

```bash
# Simple build
go build -o hmc-cli

# Or using the Makefile
make build
```

### 4. Install the Binary (Optional)

```bash
# Install to $GOPATH/bin
make install

# Or copy manually
sudo cp hmc-cli /usr/local/bin/
```

## Pre-built Binaries

You can download the binaries from the [releases page](https://github.com/ALutz273/hmc-cli/releases). Choose the file for your platform:

| Platform | File |
|----------|------|
| Linux (amd64) | `hmc-cli-linux-amd64` |
| Linux (arm64) | `hmc-cli-linux-arm64` |
| Linux (ppc64le - IBM Power) | `hmc-cli-linux-ppc64le` |
| AIX (ppc64, POWER8 or later) | `hmc-cli-aix-ppc64` |
| macOS (Intel) | `hmc-cli-darwin-amd64` |
| macOS (Apple Silicon) | `hmc-cli-darwin-arm64` |
| Windows (amd64) | `hmc-cli-windows-amd64.exe` |

To verify the download, also download `SHA256SUMS` to the same directory and run:

```bash
sha256sum --check --ignore-missing SHA256SUMS
```

On Linux, AIX and macOS, make the file executable and move it to a directory in your PATH:

```bash
chmod +x hmc-cli-linux-amd64
sudo mv hmc-cli-linux-amd64 /usr/local/bin/hmc-cli
```

On Windows, rename the file to `hmc-cli.exe` and copy it to a directory in your PATH.

## Cross-Compilation

Build for all platforms at once:

```bash
make cross-compile
```

This creates the binaries in the `build/` directory:
- `hmc-cli-linux-amd64`
- `hmc-cli-linux-ppc64le`
- `hmc-cli-linux-arm64`
- `hmc-cli-aix-ppc64`
- `hmc-cli-darwin-amd64`
- `hmc-cli-darwin-arm64`
- `hmc-cli-windows-amd64.exe`

## Verification

After installation:

```bash
# Show version
hmc-cli --version

# Show help
hmc-cli --help

# Show available commands
hmc-cli
```

## Uninstalling

```bash
# Remove the binary
sudo rm /usr/local/bin/hmc-cli

# Or, if installed with 'go install'
rm $GOPATH/bin/hmc-cli
```

## Troubleshooting

### "command not found"

Make sure that the binary is in your PATH:

```bash
# Show the current PATH
echo $PATH

# Move the binary to a directory in PATH
sudo mv hmc-cli /usr/local/bin/
```

### Permission Errors

```bash
# Set execute permissions
chmod +x hmc-cli
```

### SSL/TLS Errors

The tool uses `InsecureSkipVerify` for TLS connections to the HMC. This is common in internal HMC environments, as they often use self-signed certificates.

## Next Steps

- [Quick Start](quickstart.md) - First steps
- [Command Reference](commands.md) - All available commands
- [Examples](examples.md) - Practical usage examples
