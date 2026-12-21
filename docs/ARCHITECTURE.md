# 架构 / Architecture

客户端 → internal/server → internal/tools → internal/cliadapter → 外部 rft

每行一条 JSON-RPC 消息。初始化后收到 initialized 通知才开放工具。固定参数数组直接启动子进程，禁止任意命令、附加参数和 shell。只输出经过字段筛选的数据。单行输入上限约 1 MiB，单次 CLI 输出上限 2 MiB，并发上限 4。

One process per trusted client session. The server handles framing, negotiation and cancellation. Tools validate inputs, select fixed arguments and project allowed fields. The adapter runs a trusted executable with inherited environment and RFT_STATS=0. Backend stderr is discarded. Cancellation targets the direct child. No HTTP listener, resource discovery or credential management.

参考 [stdio](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)、[生命周期](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle) 和 [工具](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)。
