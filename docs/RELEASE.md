# 发行构建 / Release builds

在干净的独立仓库根目录运行。Use Python 3.11+ and the exact Go release pinned in go.mod. Set temporary directories outside the source tree.

    python scripts/release.py

The script stages only files in scripts/source.txt, tests an extracted source archive offline and packages Windows amd64, Linux amd64 and macOS arm64. Output goes to dist under the server version. Existing versions are preserved. Use a fresh checkout for a repeat build. Compare SHA256SUMS across clean builds with the same toolchain. Checksums do not authenticate a publisher.

## 复核与放行

1. 检查源文件清单、[许可边界](BOUNDARIES.md)、NOTICE、Go 许可及 SBOM。确认权属、品牌、维护人及有效的私密反馈渠道。
2. 在三个平台运行 CI，审查漏洞检查与变更记录。离线测试不代替授权环境验收。
3. 手动工作流仅构建候选并核对摘要，无发布步骤。发布需独立授权，并对最终校验清单签名。禁止上传本机工作目录、真实账号数据或外部 CLI。

Manual CI builds are verification-only. No release creation, registry push or deployment is configured.
