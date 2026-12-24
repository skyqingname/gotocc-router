## GoToCC 0.2.32+custom.001

### 模型广场与账号指纹

- 模型广场的厂商目录由 293 条更新至 295 条，新增 Claude Opus 5.6 和 Sonnet 5.6，另更新 28 条。可用模型仍由账号、分组和访问权限决定。
- 账号模型指纹参考库从 84 款扩充至 89 款，新增 Claude Opus 5.6、Claude Sonnet 5.6、Kimi K3.2 Flash、Mistral 5 Flash 和 Mistral 5 Nano。采样会跳过图片模型、排除 Gemini 思考内容，并拒收缺少结束事件的 Claude 和 Gemini 样本。识别结果仅供参考。

### Gemini 和图片任务

- 支持 `POST /v1beta/interactions`，接入智能密钥、内容审计和用量记录。分组和渠道可设置 8K 图片单价，显式定价后在模型广场展示。
- Interactions 的图片计数以实际图片输出为准。缺少图片内容时，只有成功响应报告图片输出用量才会按图片模型推算张数。分多次返回的用量按字段更新。中断的流会标记为未完成，保留已收到的用量，不绑定临时会话 ID。
- 修复图片上传完成与超时判定同时发生时，后写入的状态可能覆盖已完成记录的问题。任务中心也会核对执行期限。

### 升级说明

基于 `LuckyKuang/sub2api-plus v0.2.32+custom.001`（`4c61310307`），提供 Linux arm64 和 amd64 安装包。从 `0.2.30+custom.005` 升级会执行 `360_group_image_price_8k.sql`，新增可空的 8K 图片单价字段。升级前请备份数据库，回退程序不会撤销迁移。
