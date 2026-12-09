# GoToCC 0.2.27+custom.004

本版包含自 0.2.27+custom.003 发布以来的网关改动，上游基线不变，仍为 Plus `v0.2.27+custom.001`。

## 本版

- API Key 账号的请求体压缩：所有 API Key 账号（中转站）的对话请求，即 Responses、Chat Completions、Claude Messages、Gemini `generateContent` / `streamGenerateContent`，请求体不小于 64KB 时以 gzip 压缩发出并声明 `Content-Encoding: gzip`。压缩在所有改写和出站观测之后、交给传输层之前进行，上游解开后与原样上传的内容逐字节相同。直连 OpenAI 官方接口（`api.openai.com`、`gov.api.openai.com`）的 API Key 账号原样发送（官方只接受原样或 zstd）；OAuth 账号不变；图片、视频、Embeddings、令牌计数、上下文压缩接口不变；已声明编码的请求（Grok 协商的 zstd）不再压缩。门槛、压缩级别和适用路径是根参数 `account-routing-defaults.json` 的 `api_key_request_gzip_min_bytes`（65536）、`api_key_request_gzip_level`（6）、`api_key_request_gzip_path_suffixes`。现有中转站均已用真实请求确认能解开 gzip；以后接入的 API Key 上游也须能解开 gzip 请求体。
- 中转站账号经 HTTP/1.1 上传：OpenAI 平台的中转站账号（API Key 且地址不是官方）的 Responses、透传、Chat Completions、图片、Embeddings、令牌计数改经 HTTP/1.1 连上游，OAuth 账号与直连官方的 API Key 账号仍走 HTTP/2。HTTP/2 的 64KB 流窗口在跨洋链路上把大请求体上传卡在约 350KB/秒，9MB 请求体在往返 180 毫秒的复现链路上从 26 秒降到 2.5 秒。连接数上限取默认连接池设置，同时在途的请求由账号并发数限制；开关为根参数 `openai_relay_upstream_http1`。
- 会话主账号改为偏好：同一会话的下一条请求先试主账号；主账号不能接，或刚在输出开始后让这个会话失败过（按根参数 `session_failed_account_avoid_seconds` 记 300 秒），选号时就交给能接的账号，请求不再因会话路由报 `Session routing is temporarily unavailable`、`Session takeover timed out`。接手的账号答出第一段内容时才把会话记到它名下，没答上来就保留原主账号。依赖主账号上保存的上下文的请求（`previous_response_id`、`item_reference`、缺调用的工具输出）仍留在主账号。
- 账号+模型连续失败冷却不再拦住最后一个账号：选号因冷却落空时，放开本分组为该模型冷却中的账号再选一次，连续失败次数保留，本次请求已试过的账号不放开。分组只剩一个可用账号时，上游短暂出错后请求不再全部在网关秒回 503 `Service temporarily unavailable`。
- GPT 图片模型的 `response_format`：API Key 账号发往官方接口时去掉该字段（含空值），客户端要 `url` 时把 base64 结果以 data URL 给出，上游已给 `url` 的原样返回，与 OAuth 账号一致；修复直连官方的账号图片请求带该字段时回 400 `Unknown parameter: 'response_format'`。发往中转站的请求保留该字段，流式不变，计费按上游原始响应。
- 图片接口认账号自己的模型映射：账号把图片模型映射到另一个图片模型（如 `gpt-image-2.6 → gpt-image-2.6-flare`）时，选号认这个账号，上游收到映射后的型号；使用记录同时记请求模型和上游模型，计费按请求模型。此前这类请求在选号阶段报 503 `No available compatible accounts`。
- Responses 请求的热路径：内容审核只做记录（观察模式、无哈希预查、无会话拦截）时不再挡在请求前面，在后台对副本照常记录，其余审核配置仍先审再放行；加密推理内容的恢复体与等待上游响应并行准备；Codex 引导改写与文件引用检测先做不解码整个请求体的排除判断。发往上游的请求体和审核记录不变。

## 数据库与回退

- 没有数据库迁移，没有新的系统设置键。新增的根参数编译进程序，改动见 `account-routing-defaults.json`。
- 回退换回 0.2.27+custom.003 即恢复原行为，没有数据需要处理。
