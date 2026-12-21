## GoToCC 0.2.30+custom.005

### 额度触发 RPM 排队与 Codex 安装入口

- API 密钥新增额度触发 RPM 队列开关、额度阈值和每分钟请求数。额度超过阈值后，请求在共享 Redis 队列中等待并按 RPM 间隔放行，不返回限速错误。
- 修正额度与速率限制输入框的货币符号和文字对齐，补齐中英文设置提示。
- 开始使用弹窗新增「选择智能体」区域，推荐 Codex，并提供 Codex 镜像站最新 Mac、Windows 下载入口及镜像仓库链接。
- 新增数据库迁移 `359_add_api_key_quota_rpm.sql`。

### 升级说明

从 `0.2.30+custom.004` 升级需要执行 359 号数据库迁移。本次提供 Linux arm64 和 amd64 安装包。

## GoToCC 0.2.30+custom.004

### 刷新模型指纹 Worker 构建哈希以绕过历史 immutable 缓存

- 更新账号模型指纹检测 Worker 构建产物哈希（替代旧版被浏览器及 CDN `immutable` 缓存锁死旧 CSP 响应头的 `fingerprint.worker-BqN5DXg8.js`），确保在线升级后无需手动清理 Cloudflare 或浏览器缓存即可直接拉取带 `'wasm-unsafe-eval'` 响应头的新 Worker 完成 WebAssembly 重排识别。

### 升级说明

从 `0.2.30+custom.003` 升级无新增数据库迁移。本次提供 Linux arm64 和 amd64 安装包。

## GoToCC 0.2.30+custom.003

### 音视频理解网关适配、模型指纹修复与上游基线同步

- 同步上游基线至 `LuckyKuang/sub2api-plus v0.2.30+custom.002`（`943bd3e2e5`），并在发行通道检查中加入自有版本不低于上游基线的硬校验。
- 修复账号模型指纹检测（Dubias）在三轮采样完成后 Worker 阶段因 CSP 拦截 WebAssembly 导致的报错：默认与自定义 `Content-Security-Policy` 自动补齐 `script-src 'wasm-unsafe-eval'`，无需手工改写现有 `config.yaml`。
- 零配置音频理解自适应：`/v1/chat/completions` 与 `/v1/responses` 支持直接传入 `input_audio`、`audio_url` 及 `.mp3/.wav/.m4a/.aac/.ogg/.flac/.webm` 文件附件，自动识别并保留/转换为目标上游协议所需的音频结构，同时保留工具输出中的音频块。
- 接入 MuxSense 音视频理解网关接口与内联视频自动桥接：新增 `POST /v1/media/videos`、`complete`、`read` 路由（含 Redis 3700 秒调用方 Key 与原账号粘性绑定、分组隔离、智能路由 Key 自动选组及 36 MiB 读取上限）；对直接附带 `data:video/...`（≤ 32 MiB）的请求自动调度音视频能力账号代跑抽取并执行 HTTPS 公网 IP 校验。
- 管理端 OpenAI API Key 账号新增「支持音视频理解（MuxSense 媒体接口）」开关；密钥接入弹窗 Codex 页签默认模型更新为 `gpt-6.3-astra`，新增「开启音视频理解支持」开关一键生成 `[mcp_servers.muxsense]` 配置。

### 升级说明

从 `0.2.29+custom.004` 升级无新增数据库迁移；若从 `0.2.29+custom.002` 或更早版本跨版升级，请先备份数据库并核对中间版本迁移说明（含 `327_channel_monitor_daily_window.sql` 与 `358_ops_upstream_error_rate_alert.sql`）。本次提供 Linux arm64 和 amd64 安装包。

## GoToCC 0.2.29+custom.004

### 运维监控移除视频分组并增加上游错误率提醒

- 运维监控的概览、趋势、错误列表、请求明细、系统日志、实时并发和账号可用性均不再展示 `video` 平台及其分组。
- 视频请求仍按原有网关路由处理，原始运维记录继续保留，过滤只作用于运维监控查询和页面筛选器。
- 新增「上游报错率过高」默认告警。上游错误率（不含 429 / 529）连续 5 分钟超过 5% 时触发 P1 提醒，按现有运维通知配置发送。
- 新增数据库迁移 `358_ops_upstream_error_rate_alert.sql`。

### 升级说明

从 0.2.29+custom.003 升级需要执行 358 号数据库迁移。本次提供 Linux arm64 和 amd64 安装包。

## GoToCC 0.2.29+custom.003

### 修复任务中心部分视频无法下载的问题

- 当网关到视频存储站的连接反复中断时，任务中心现在可以让浏览器直接从该存储站下载和预览视频。
- 只有登录后的任务所有者可以领取对应文件的临时链接。链接最长有效 15 分钟，请勿转发。上游 API 密钥留在网关。
- 升级后请刷新任务中心，在原来的已完成任务上重新点击「下载」。无需重新生成，下载不扣费。文件需仍在存储站保留，浏览器需能访问该站点。
- 其他存储站及 API 下载继续使用网关原有的传输和续传逻辑。

### 升级说明

从 0.2.29+custom.002 升级无新增数据库迁移。更早版本请先备份数据库并核对中间版本的迁移说明。本次提供 Linux arm64 和 amd64 安装包。
