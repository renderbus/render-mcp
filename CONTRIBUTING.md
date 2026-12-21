# Contributing / 贡献

Read [governance](GOVERNANCE.md) and the [code of conduct](CODE_OF_CONDUCT.md). Keep the fixed read-only tool list. Include synthetic fixtures, rejection tests and documentation for contract changes. Do not include CLI binaries or live data. 使用合成样例验证参数、拒绝路径与输出过滤。

    gofmt -w cmd internal testdata
    go build ./...
    go vet ./...
    go test -count=1 ./...
    python scripts/smoke.py
    python -B scripts/test_release.py
    python scripts/release.py --check

新增或移除文件时，逐项检查 scripts/source.txt，按相对路径排序并同步 Git 索引。Review every new file before changing the packaging allowlist. Check the [release guide](docs/RELEASE.md) before packaging.
