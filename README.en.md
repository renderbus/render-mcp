# Renderbus MCP · 0.1.1

A local stdio server for six read-only queries. Build with Go 1.27.5 using only the standard library. No account or rft installation is required for discovery or offline tests.

    go build -trimpath -o renderbus-mcp ./cmd/renderbus-mcp
    go test -count=1 ./...
    python scripts/smoke.py

Replace both absolute paths in an [example](examples/) and call rft_version first. On Windows use .exe filenames. Install rft separately. Cloud queries use the active CLI account. IDs and progress can reach the model provider. Use approved hosts only.

[Install](docs/INSTALL.md) · [Tools](docs/TOOLS.md) · [Architecture](docs/ARCHITECTURE.md) · [Compatibility](docs/COMPATIBILITY.md)

Licensed under Apache-2.0. No commercial CLI, SDK, service access or trademark rights are included.

[Distribution boundaries](docs/BOUNDARIES.md) · [Release builds](docs/RELEASE.md) · Python 3.11+ for release verification.
