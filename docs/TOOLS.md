# 工具契约 / Tool contract

| Tool | Arguments | Returned fields |
|---|---|---|
| rft_version | {} | version |
| rft_task_list | limit?, offset? | task_id, status, optional progress and frame counts |
| rft_task_get | task_id | task_id, status, progress?, frames?, frames_done?, frames_failed? |
| rft_task_frames | task_id, limit? | frame, status, progress? |
| rft_job_list | limit? | job_id, status, progress? |
| rft_job_get | job_id | job_id, status, terminal?, progress? |

列表返回 items 和本页 count。Lists return items and page count. limit 1–100 (20), offset 0–1000000 (0). task_id is a positive signed 64-bit decimal string without leading zeros. job_id is job_ plus an uppercase ULID. 未知状态返回 unknown。

合成调用示例 / Synthetic request after initialization

    {"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"rft_task_get","arguments":{"task_id":"3"}}}

未知工具或非法参数返回 -32602。Backend failures set isError. LOGIN_REQUIRED requires local login. PERMISSION_DENIED requires access review. E_DAEMON_UNREACHABLE requires checking the daemon. INCOMPATIBLE_RESPONSE means the CLI output did not match the expected format. No raw backend errors are forwarded.
