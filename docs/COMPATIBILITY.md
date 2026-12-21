# 兼容性 / Compatibility

- MCP stdio only. Negotiation supports 2025-06-18, 2025-03-26 and 2024-11-05. JSON text is always returned for tool results. The June version also receives structuredContent.
- Windows amd64 本地验证了 rft 26.1215.398-community.2 的版本查询。Only version was checked against that binary. No general CLI version range is guaranteed.
- 六项查询通过模拟 CLI 验证。Cloud permissions, live jobs, client templates and non-Windows runtime behavior require separate validation. An isolated CLI may lack service endpoints.
- 外部 CLI 必须支持 --json 和 ok/data 信封。See testdata/fakerft for synthetic response shapes. Job type, raw error messages, file names and user labels are deliberately omitted.
