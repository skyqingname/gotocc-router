# GoToCC 0.2.27+custom.003

本版包含自 0.2.27+custom.002 发布以来的改动，并并入上游 Plus `v0.2.27+custom.001`，上游基线改为 Plus `v0.2.27+custom.001`。

## 本版

- 充值与订阅：侧栏的「充值与订阅」改成和「推广返利」一样的展开分组，下面依次是小铺充值、充值、我的订阅、我的订单、兑换，各对应充值与订阅页的一个选项卡（地址 `/wallet?tab=…`）。哪些子项出现与页面里的选项卡同一规则：小铺充值看后台「第三方兑换码购买」开着且填了地址，充值看在线支付开着且没关余额充值，我的订阅看订阅功能，我的订单看在线支付，兑换始终有。页面里的选项卡条保留，侧栏子项和它同步选中；地址不带 `tab` 或 `tab` 不存在时补成实际显示的那个。侧栏收起时点图标弹出子项，⌘K 里每个子项各一条；头像菜单和仪表盘快捷入口仍是「充值与订阅」一项。简易模式和站长客户仍看不到这一组，管理员代看用户时子项走代看路径。
- 服务状态：没有请求的分组和时间格按「正常」显示绿色，去掉灰色的「暂无请求」这一档；有平台或上游失败、成功率低于 `service-status.json` 的阈值才变成「波动」「异常」。整页总评相应只有全部正常、有分组波动、有分组异常三种。接口 `/api/v1/service-status` 里分组和时间格的 `status` 只有 `normal`、`degraded`、`outage` 三个取值。
- API 密钥详情与创建结果：修复 Safari/WebKit 下掩码圆点（`•`）不折行导致密钥文本超出框体的问题。
- Gemini 兼容流（`/v1/chat/completions`、`/v1/responses`、`/v1/messages` 转 Gemini）：上游回了 200 响应头却迟迟不出内容时，等待期间给客户端发保活；首个有效内容到达前上游空流关闭、超时或回带内错误，可以换到组内其他账号；流里只发过保活就失败或换号耗尽时补发错误结束帧，并解除这次会话对失败账号的粘性绑定，客户端重试能重新选号。保活间隔和分片超时沿用 `gateway.stream_keepalive_interval`、`gateway.stream_data_interval_timeout`。Gemini 原生 `/v1beta/models/*:streamGenerateContent` 不变。
- OpenAI API Key 中转账号处理 Codex 请求时返回 400 `codex_session_identity_conflict`：去掉可选的会话元数据后在同一账号重试一次（普通 HTTP、HTTP 透传、WebSocket 转 HTTP 每个账号每轮最多一次，会话 ID、历史、缓存键不变），仍冲突再走原有的换号流程；转发时同步清理与 Guardian 角色头配对的子代理标记。
- 管理端使用记录：「更多筛选」展开后恢复横向多列排布和顶部分隔线（用量明细、错误请求、用户排行、客户端中断四个页签）。

## 上游 Plus 0.2.27

- 按入口域名设总超时：后台「系统设置 → 网关服务 → 入口域名超时」按域名填写，默认为空，不填与原来一样（说明见 `docs/GATEWAY_INGRESS_TIMEOUTS.md`）。使用记录和批量图片任务新增记录入口域名的 `inbound_domain` 列，与 GoToCC 原有的「服务端点」并存，管理端仍只显示「服务端点」。
- OpenAI 账号可单独关闭图片生成（默认开），调度出图请求时只挑能出图的账号。
- 回给客户端的 `Retry-After` 只在上游明确返回 429 时带，最长 300 秒（`gateway.retry_after_max_seconds`）。
- 输出前连接被重置时可重放请求，默认关闭（`gateway.openai_retry_on_connection_reset_before_output`）；打开有重复计费的风险。
- Chat Completions 的会话 ID 可按账号开启（默认不发）；Codex WebSocket 接受字符串输入；WebSocket 转 HTTP 桥接的重放历史设上限；安全审核详情脱敏；模型目录按 ETag 更新；配额手动重置取最早到期；调度缓存不重复写。
- 新增 StepFun step-5 与 StepFun OAuth 账号的用量监控和调度、Grok imagine 2.0 与 video 1.5 lite 价格；Gemini Argon、Carbon、Cyber 的兜底价按上游写法，与原价等价，只多一处：Cyber 新增优先档，按标准价的 1.8 倍计。
- 管理端 WebSearch 测试保留失败原因；内容审核 worker 可重复停止；「使用密钥」弹窗的 Codex `config.toml` 模板去掉 `disable_response_storage`、改用 `[sandbox_workspace_write] network_access = true`；DOMPurify 升到 3.5.1。
- 用户端使用记录：错误列表较早发出的请求晚返回时不再覆盖新结果。
- 未采用：上游管理端仪表盘的分布卡片改版（仪表盘保持 GoToCC 版式）、Codex 请求压缩、上游的 CI 与发布流程文件。用户端控制台、公开页和全局样式保持 GoToCC 自己的设计。

## 数据库与回退

- 上游迁移 320 顺延为 351（`351_gateway_ingress_domains.sql`）：给 `usage_logs`、`batch_image_jobs` 各加一列 `inbound_domain`。回退换回旧程序时新列留着不读。
- 上游新增系统设置键 `gateway_ingress_timeouts`（入口域名超时规则），在后台保存过规则才会写入，没有规则时与原来一样；账号的图片生成开关、Chat 会话 ID 存在账号自己的配置里，不设置即保持原行为。
- 小铺充值：后台「设置 → 支付设置」的「第三方兑换码购买」开着并填了小铺地址时，侧栏分组里才有「小铺充值」（打开方式选「站内嵌入」时页面里直接显示小铺，选「新开窗口」时是一张卡片加「打开小铺」）；侧栏原来那条同名自定义菜单在「设置 → 自定义菜单」里删除。
