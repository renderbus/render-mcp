# 安装与接入 / Installation

1. 解压对应平台的二进制包，核对 SHA256SUMS。也可按 README 从源码构建。Unpack and verify the archive or build from source.
2. 单独安装可信 rft。云端查询前在 MCP 外完成登录，本机作业查询需可用的 daemon。Install rft separately. Sign in outside MCP for cloud queries and check the local daemon for jobs.
3. 从 examples 选择配置片段，合并到客户端现有配置，保留其他服务。Windows 路径示例为 C:/Tools/renderbus-mcp.exe 和 C:/Tools/rft.exe。Merge a template into your client configuration and replace both paths. Client configuration formats may vary.
4. 重启客户端，确认列出六项工具，再调用 rft_version。Restart the client, check six tools and request rft_version.

    renderbus-mcp --version
    renderbus-mcp --rft /absolute/path/rft --timeout 30s

--version 只显示桥接程序版本。--rft 优先于 RFT_CLI_PATH。未配置时可列工具，调用返回 CLI_NOT_CONFIGURED。超时范围 1s 至 2m。The flag overrides RFT_CLI_PATH. Discovery works without rft. Default timeout is 30 seconds.

离线验证需 Python 3.9+ 和 Go。Run python scripts/smoke.py from the module root. An optional absolute rft path adds only a local version probe.
