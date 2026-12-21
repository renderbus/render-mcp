# Dependencies / 依赖清单

| Component | Scope | Terms |
|---|---|---|
| Go 1.27.5 standard library and runtime | Linked into release binaries | [Go BSD-style license](licenses/go/LICENSE) |
| rft and daemon | External, installed separately | Separate commercial terms, excluded |
| Python 3.11+ | Optional testing and packaging | Interpreter excluded |
| GitHub Actions and govulncheck | Verification infrastructure | Tool implementations excluded |

No third-party Go modules are imported by the bridge. No go.sum is required. 本项目对外部程序的调用不提供其再分发许可。详见 [许可边界](docs/BOUNDARIES.md)。
