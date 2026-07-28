# KubeFlare

[![Go Report Card](https://goreportcard.com/badge/github.com/raihankhan/kubeflare)](https://goreportcard.com/report/github.com/raihankhan/kubeflare)
[![GitHub Workflow Status](https://img.shields.io/github/actions/workflow/status/raihankhan/kubeflare/ci.yml?branch=main)](https://github.com/raihankhan/kubeflare/actions/workflows/ci.yml)
[![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/raihankhan/kubeflare)](https://github.com/raihankhan/kubeflare/releases)

A polished terminal UI for Kubernetes — context & namespace management, secret/configmap/pod browsing, log streaming, RBAC viewer, and a heatmap of cluster health. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and Go.

## Features

*   **Context & namespace management** — switch kubeconfig contexts, browse and switch namespaces, persist the last selection across runs.
*   **Secrets & ConfigMaps** — view, create, edit, delete. TLS secrets are validated against PEM rules before they're sent to the API server.
*   **Pods** — list, drill down to per-pod detail (containers, conditions, recent events), stream logs with follow, delete.
*   **Port forwards** — discover candidate ports and copy the `kubectl port-forward` invocation.
*   **RBAC viewer** — list Roles, RoleBindings, and ClusterRoles visible in the current namespace.
*   **Heatmap** — one-glance view of pod status across the namespace.
*   **Multi-watch** — merged feed of pods + recent events.
*   **YAML viewer** — press `y` in any list to see the raw manifest.
*   **Confirm dialog** — destructive actions (delete) prompt for confirmation by default.
*   **Cluster health pre-flight** — warns about NotReady nodes, unreachable API servers, etc.
*   **Persistent config** — last context/namespace remembered at `~/.config/kubeflare/config.json`.

## Installation

### From Source (Go)

Requires Go 1.25+.

```bash
go install github.com/raihankhan/kubeflare/cmd/kubeflare@latest
```

### From GitHub Releases

```bash
curl -sfL https://raw.githubusercontent.com/raihankhan/kubeflare/main/install.sh | sh
```

Options:

```bash
# Pin to a specific version
curl -sfL https://raw.githubusercontent.com/raihankhan/kubeflare/main/install.sh | sh -s -- --version=v0.1.0

# Install without sudo (to ~/.local/bin)
curl -sfL https://raw.githubusercontent.com/raihankhan/kubeflare/main/install.sh | sh -s -- --no-sudo

# Custom destination
curl -sfL https://raw.githubusercontent.com/raihankhan/kubeflare/main/install.sh | sh -s -- --dest=/opt/bin
```

The installer downloads the archive, verifies the SHA-256 checksum against `checksums.txt`, and installs the binary.

### Docker

```bash
docker pull ghcr.io/raihankhan/kubeflare:latest
docker run -it --rm -v ~/.kube:/home/nonroot/.kube:ro ghcr.io/raihankhan/kubeflare:latest
```

## Usage

```bash
kubeflare                       # Launch the TUI
kubeflare --kubeconfig foo     # Use a non-default kubeconfig
kubeflare --context staging    # Pre-select a context
kubeflare --namespace payments # Pre-select a namespace
kubeflare --log-level=debug    # Debug logs to stderr
kubeflare --log-format=json    # JSON logs (default: text on TTY)
kubeflare version              # Print version and exit
kubeflare ctx <name>           # Switch context and exit
kubeflare ns <namespace>       # Switch namespace and exit
```

### Key bindings

| Key       | Action                                  |
| --------- | --------------------------------------- |
| `tab`     | Toggle focus between nav and content    |
| `↑↓ / jk` | Navigate                                |
| `↵`       | Select / confirm                        |
| `/`       | Filter the active list                  |
| `a`       | Add a new resource (secrets, configmaps)|
| `e`       | Edit the selected resource              |
| `x`       | Delete the selected resource            |
| `y`       | Show YAML                               |
| `l`       | Stream logs (pod view)                  |
| `r`       | Refresh                                 |
| `q` / `ctrl+c` | Quit                                |
| `esc`     | Back                                    |

## Configuration

Persistent settings live at `$XDG_CONFIG_HOME/kubeflare/config.json` (default `~/.config/kubeflare/config.json`). The schema is:

```json
{
  "last_context": "production",
  "last_namespace": "payments",
  "last_view": "Secrets",
  "confirm_deletes": true,
  "verbose_logs": false
}
```

The file is written atomically with `0600` permissions. A corrupt file is logged and the app falls back to defaults.

## Building from source

```bash
make build          # builds ./bin/kubeflare with version stamping
make test           # runs the test suite (with -race)
make lint           # runs golangci-lint
make release-snapshot  # uses goreleaser to build all targets
```

## Development

* `cmd/` — Cobra commands (root, version, ctx, ns)
* `internal/ui/` — Bubble Tea models, views, and components
* `internal/kube/` — Kubernetes client wrapper, validation, health checks
* `internal/config/` — JSON-backed user preferences
* `internal/logging/` — slog wrapper
* `pkg/version/` — ldflags-injected version string

Layout follows the standard `cmd / internal / pkg` separation; nothing in `internal/` is part of the public API.

## License

Apache 2.0 — see [LICENSE](LICENSE).
