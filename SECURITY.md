# 安全 / Security

当前维护版本为 0.1.1。请通过仓库的私密漏洞报告入口联系维护者。如入口尚未启用，请先向维护方索取私密渠道，仅公开请求联系方式。请提供版本、平台、影响和最小合成复现。不要公开凭证、原始日志、业务 ID 和本地路径。

The current maintained version is 0.1.1. Use private vulnerability reporting when enabled. Otherwise request a private channel without disclosing details. Maintainers should acknowledge the report privately, triage impact and coordinate a fix before disclosure.

每个账号独立启动服务，限制可执行文件和目录写权限。外部 CLI 继承环境且可能联网。审查模型与客户端数据保留策略。Use a least-privilege account and trusted local executables. See [distribution boundaries](docs/BOUNDARIES.md).
