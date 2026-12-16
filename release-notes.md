## GoToCC 0.2.29+custom.001

- 跟进 LuckyKuang/sub2api-plus v0.2.29+custom.001，引入复合账号池、分时段额度、Ollama Cloud 渠道及监控，更新 Gemini 流式响应与支付履约处理。
- 钱包充值改为两排六档常用金额，优惠直接显示在金额按钮上。保留自定义金额、原有优惠和支付规则。
- 模型广场更新 models.dev 目录和中文介绍。价格展示仍按第一方条目匹配，目录收录不代表账号拥有调用权限。
- 模型指纹参考库更新至 Ikaleio/dubias 720dadf，覆盖 83 个模型，新增 DeepSeek V4.1 Flash 1214，移除两个 OpenPangu 2.0 旧样本。
- CC Switch 的九应用导入界面增加 Codex HTTP 和 WebSocket 选择。更新默认 OpenAI 出站身份及托管 Codex CLI 版本至 0.177.3，保留显式配置。
- 支持指定分组的余额兑换码和到账有效期，分组余额与通用余额分开显示。保留三代返佣，按收款人去重。可选的订单返利模式按实收本金计算，订阅不参与余额充值返佣。

### 升级说明

- 从 0.2.27+custom.006 升级会执行 352–357 六项数据库迁移。升级前备份数据库，回退时一并恢复对应备份。
- 已安装的托管 Codex CLI 需要单独更新。Ollama Cloud Responses 无状态，续聊需携带完整历史。
- 本次发行提供 Linux arm64、amd64 两个架构的安装包和配套清单。
