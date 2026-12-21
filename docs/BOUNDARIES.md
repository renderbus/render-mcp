# 许可与商业边界 / Distribution boundaries

| 内容 | 发行包 | 许可及限制 |
|---|---|---|
| 自有 MCP 协议服务、六项查询映射、测试与文档 | 源码 | [Apache-2.0](../LICENSE) |
| Go 标准库和运行时 | 编译进入程序 | 随包保留 [Go 许可](../licenses/go/LICENSE) |
| rft、daemon、商业 SDK、传输组件、插件 | 不包含 | 用户通过授权渠道另行取得。安装凭证、品牌及服务权限不随源码转让 |
| 账号、生产配置、API 目录、用户资产、原仓库历史 | 不包含 | 不得放入示例、日志或发布物 |
| CI Actions、Python、审计工具 | 仅引用或在验证环境运行 | 依各自条款使用，未打包其实现 |

Redistribute covered material with LICENSE and applicable notices. Retain attribution and mark modified files when required by [Apache-2.0 sections 4 and 6](https://www.apache.org/licenses/LICENSE-2.0). This project grants no separate brand endorsement, access to cloud services or permission to redistribute the external CLI.

MCP 通过用户指定的可执行文件运行查询。CLI 继承进程环境，可能访问网络和本地状态。任务和作业 ID 可能传给模型服务。部署前应单独确认数据处理授权。
