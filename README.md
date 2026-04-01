# KubeFlare

[![Go Report Card](https://goreportcard.com/badge/github.com/raihankhan/kubeflare)](https://goreportcard.com/report/github.com/raihankhan/kubeflare)
[![GitHub Workflow Status](https://img.shields.io/github/actions/workflow/status/raihankhan/kubeflare/ci.yml?branch=main)](https://github.com/raihankhan/kubeflare/actions/workflows/ci.yml)
[![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/raihankhan/kubeflare)](https://github.com/raihankhan/kubeflare/releases)

KubeFlare is a powerful command-line interface (CLI) tool designed to streamline Kubernetes context and namespace management, offering an intuitive Text User Interface (TUI) for enhanced interaction. It aims to simplify the day-to-day operations for developers and operators working with multiple Kubernetes clusters and environments.

## Features

### Currently Available
*   **Context Management**: Easily view, switch, and manage your Kubernetes contexts.
*   **Namespace Navigation**: Quickly list and change between namespaces within your current context.
*   **Interactive TUI**: A user-friendly Text User Interface for seamless navigation and operation.

### Planned Features (Future)
*   **Resource Visualization**: Display key Kubernetes resource information directly within the TUI.
*   **Configuration Editor**: In-TUI editing of `kubeconfig` files.
*   **Plugin System**: Allow for community-driven extensions and custom functionalities.
*   **Advanced Filtering**: Enhanced filtering and searching capabilities for contexts, namespaces, and resources.
*   **Multi-cluster Operations**: Commands to manage resources across multiple clusters simultaneously.

## Installation

### From Source (Go)

Ensure you have Go 1.22+ installed.

1.  Clone the repository:
    ```bash
    git clone https://github.com/raihankhan/kubeflare.git
    cd kubeflare
    ```
2.  Install the CLI:
    ```bash
    go install .
    ```
3.  Ensure your `GOPATH/bin` is in your system's `PATH`.

### From GitHub Releases (Pre-built Binaries)

Pre-built binaries are available for various operating systems and architectures.

#### One-Liner Install

To quickly install KubeFlare, run the following command in your terminal:

```bash
curl -sfL https://raw.githubusercontent.com/raihankhan/kubeflare/main/install.sh | sh
```
This script will detect your operating system and architecture, download the latest release, and install it to `/usr/local/bin`. `sudo` permissions may be required.

#### Manual Download

Alternatively, you can manually download the appropriate archive from the [KubeFlare Releases page](https://github.com/raihankhan/kubeflare/releases) and extract the `kubeflare` executable to a directory in your system's `PATH` (e.g., `/usr/local/bin`).

### Docker

A Docker image is available on GitHub Container Registry.

```bash
docker pull ghcr.io/raihankhan/kubeflare:latest
docker run -it ghcr.io/raihankhan/kubeflare:latest
```

## Usage

Once installed, you can run KubeFlare using the `kubeflare` command.

```bash
kubeflare # Launches the interactive TUI
```

For specific commands, refer to the in-built help:

```bash
kubeflare --help
kubeflare ctx --help
kubeflare ns --help
```

## Contributing

We welcome contributions! Please see our `CONTRIBUTING.md` (to be created) for more details.

## License

KubeFlare is licensed under the Apache 2.0 License. See the [LICENSE](LICENSE) file for more details.

---
**Note**: This project is under active development. Features and commands may change.
---
