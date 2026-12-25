# 管理员使用记录界面

`/admin/usage` 沿用 GoToCC `0.2.18+custom.002`（`84e723ed9`）的连续页面布局：

- 顶部四张统计卡，下方为日期范围、粒度和两行分布/趋势图。
- 用量明细接在图表下方，页内使用下划线标签切换明细类型。
- 使用实色卡片和带横向分隔线的普通表格，不拆成「图表统计 / 用量列表」工作区，不使用每行圆角边框。

外观限定在 `frontend/src/views/admin/UsageView.vue` 的 `#admin-usage` 内。
侧栏、顶部导航、用户使用记录及其他页面继续使用当前外观，共享图表和表格组件不回退。

保留当前版本的实时请求、筛选、排序、分页快照、列设置、导出、用户排行、错误详情和客户端中断记录。
管理员服务端点、金额口径、接口和数据库结构保持当前契约。自动刷新沿用当前读取状态保护，并识别页面滚动容器。

此调整不改变版本身份或上游基线；正式发布与生产更新分别按发行流程执行。

## 团队用量

以下管理接口的前缀为 `/api/v1/admin`。`GET /usage`、`/usage/stats` 及 `/dashboard/` 下的 `snapshot-v2`、`stats`、`trend`、`models`、`groups`、`user-breakdown`、`users-trend`、`api-keys-trend`、`users-ranking` 支持正整数 `team_id`，与已有筛选叠加。用量按 `usage_logs.team_id` 归属，带团队条件时读取明细、精确计数，缓存键包含筛选条件。`GET /ops/errors` 按错误对应的 API Key 所属团队过滤。`POST /usage/cleanup-tasks` 携带 `team_id` 返回 400。

- `GET /usage/team-options` 返回团队、状态及负责人邮箱，包含曾有用量的已解散团队。
- `GET /usage/teams` 按实际扣费从高到低列出团队、用量和趋势，未解散且无用量的团队排在最后。
- `GET /usage/teams/:id/dashboard` 返回团队资料、本期与紧邻等长上期的合计和趋势、本期周内时段分布、成员、密钥、模型与分组。成员包含所有在队成员和本期有用量的离队成员。已解散团队可查历史，不存在的团队返回 404。

两项看板查询按 `timezone` 解释 `start_date` 和 `end_date`（含结束日），`granularity` 为 `day` 或 `hour`。团队排行和详情均支持使用记录的用户、密钥、账号、分组、模型、请求类型、流式、原生压缩、计费类型与模式、模型不符、完成状态及用量来源筛选。`actual_cost` 为实际扣费，`total_tokens` 包含输入、输出、缓存创建和缓存读取。`recent_daily_cost` 取请求时区最近七个完整自然日的实际扣费总和除以七，独立于日期范围和其他筛选。`member_count` 与团队管理页一致，只计在队普通成员。
