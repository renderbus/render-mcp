# Renderbus MCP · 0.1.1

[English](README.en.md) · [安装](docs/INSTALL.md) · [工具](docs/TOOLS.md) · [架构](docs/ARCHITECTURE.md) · [兼容性](docs/COMPATIBILITY.md)

本地 stdio 服务提供六项只读查询，覆盖版本、云渲染任务、帧和本机作业。仅使用 Go 标准库。构建、发现工具和模拟测试均无需账号、原仓库或 CLI。

    go build -trimpath -o renderbus-mcp ./cmd/renderbus-mcp
    go test -count=1 ./...
    python scripts/smoke.py

将 [examples](examples/) 里的两个路径替换成可信的绝对路径，在客户端启动服务，先调用 rft_version。Windows 构建时给输出名加 .exe。直接启动会等待标准输入。

实际查询需要单独安装兼容的 rft。云端查询沿用当前 CLI 用户权限，可能把业务标识和进度发送给模型服务。仅在获准的客户端和账号中使用。未提供提交、取消、传输或通用命令执行。

本项目采用 [Apache-2.0](LICENSE)，范围限本项目自有代码和文档。CLI、商业 SDK、账号、服务及品牌授权均不随包提供。

发行构建使用 Go 1.27.5 和 Python 3.11+。[许可与商业边界](docs/BOUNDARIES.md) · [发行检查](docs/RELEASE.md)
