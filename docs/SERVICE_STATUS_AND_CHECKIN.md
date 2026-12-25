# 福利中心与服务状态

## 福利中心 `/checkin`

用户端页面与菜单叫「福利中心」（路径不变），从上到下是每日签到、福利包、月历与规则；管理端同名页面（`/admin/checkin`）管理福利包、签到规则和彩蛋。

### 每日签到

每天签到一次，奖励立即加到个人余额（`users.balance`，由 `dailyCheckinRepository.Credit` 入账，不计入累计充值）。本自然月累计签到满 7 / 14 / 30 天的那一次签到，当天额外再得里程碑奖励；按自然月累计，不要求连续。日期和月份边界按站点时区（`timezone` 配置）。

开启条件：本自然月内有过任意金额的入账，来源是 `redeem_codes` 中 `type` 在参数列表里且 `value > 0` 的单次兑换与管理员加余额（记在 `used_by`/`used_at`）、共享兑换码的兑换记录（`redeem_code_usages`），以及状态在参数列表里的支付订单（`payment_orders.completed_at`）。站长客户的额度由站长管理，接口返回 `CHECKIN_UNAVAILABLE`，前端路由在 `reseller-defaults.json` 的 `customer_hidden_routes` 里。

每日奖励和月累计里程碑在管理端「福利中心」（`/admin/checkin`）设置，存在系统设置 `gotocc_daily_checkin_rules`（`daily_reward`、`milestones[]` 的 `days`、`reward`），签到时读取，读不到就报错。首次启动时这个键不存在，按根目录 `daily-checkin.json` 的 `initial_rules` 写入一次，之后以系统设置为准，重启不覆盖。保存只影响之后的签到，`daily_checkins` 每条记着当时的金额。天数是 1–31 的整数且不重复（`CHECKIN_MILESTONE_DAYS_INVALID`、`CHECKIN_MILESTONE_DAYS_DUPLICATE`），金额不小于 0（`CHECKIN_REWARD_NEGATIVE`），里程碑按天数排好保存。

开启条件只在参数文件：`unlock.redeem_code_types`、`unlock.payment_order_statuses`。修改 `daily-checkin.json` 后执行 `python3 tools/generate_daily_checkin.py`，生成 `backend/internal/service/daily_checkin_config_gotocc.go`。

| 方法与路径 | 行为 |
| --- | --- |
| `GET /api/v1/checkin?month=YYYY-MM` | 本月是否开启（`unlocked`、`lock_reason`）、今天是否已签、今天签到能拿多少；`month`（默认本月，不能晚于本月）每天的签到与金额、该月天数与所得、累计所得、三个里程碑的达成、还差几天和本月是否还来得及 |
| `POST /api/v1/checkin` | 签今天；返回本次奖励、触发的里程碑、本月第几天、新余额。未充值 `CHECKIN_RECHARGE_REQUIRED`（403），今天已签 `CHECKIN_ALREADY_DONE`（409） |
| `GET /api/v1/admin/checkin` | 管理员：当前规则（`rules`）和全站统计（`stats`）：领取人数（去重用户）、签到次数、合计送出与其中每日奖励、里程碑奖励，各档 `milestone_days` 的领取次数（含规则里已删掉的档） |
| `PUT /api/v1/admin/checkin` | 管理员：保存 `daily_reward` 和 `milestones`，返回与读取相同的内容 |

一次签到在同一事务里写 `daily_checkins` 并加余额，提交后失效该用户的认证缓存与余额缓存。`(user_id, checkin_date)` 唯一，同一天的并发请求只有一次写入，其余返回 409。

迁移 `346_daily_checkins.sql` 新建 `daily_checkins` 表（只新增，不改旧表）。

### 福利包

开放时段含开始、不含结束，各期不能重叠。新期号为现有最大期号加一。默认所有主站用户点击即可领取，可按期打开「仅限本月充值过的用户」，判定与签到相同。站长客户不能使用。每人每期只能领一份，领取时锁住本期，在同一事务中检查时间、库存、重复领取和资格，写领取记录，并按当时的每份金额发一个单次码。按设定的百分比抽中翻倍时发两个同面额的码，仍占一份。未领取的份数不生成码。修改期次不影响已发金额，份数不能低于已领数量，有领取记录的期不能删除。

`POST /api/v1/redeem` 核销 `welfare_balance` 时只增加兑换人的个人余额，提交后失效认证和余额缓存。福利码无到期时间，不生成订单、不计入累计充值、不返佣、不返现，也不能解锁签到。发放统计按已发码的面额汇总，核销统计只算已使用的码。后台兑换码列表、余额历史和最近活动可查，手动生成入口不提供该类型。

| 接口（前缀 `/api/v1`） | 内容 |
| --- | --- |
| `GET /welfare` | 本期福利包与本人领取情况。优先当前开放期，其次最近将开放的一期、最近结束的一期，无期次时 `pack` 为空 |
| `POST /welfare/:id/claim`、`GET /welfare/history` | 领取并返回兑换码，分页查看已结束期次和本人兑换状态 |
| `GET`、`POST /admin/checkin/welfare` | 全站统计与倒序期次列表，新建一期 |
| `PUT`、`DELETE /admin/checkin/welfare/:id` | 编辑或删除一期 |
| `GET /admin/checkin/welfare/:id/claims` | 分页查看领取人、翻倍、每个码的核销人和时间 |

迁移 `361_welfare_packs.sql` 新增 `welfare_packs`、`welfare_claims`、`welfare_claim_codes`。回滚前停止新领取，保留三表和关联兑换码。旧程序无法核销福利码，有未兑换的码时须保留支持该类型的程序或前向修复。已入账余额不回写。

### 节日主题

根目录 `festive-theme.json` 的 `christmas.dates` 列出生效日期，前端直接读取，与签到接口返回的站点日期 `today` 匹配。页面使用 `next_day_in_ms` 在站点午夜重新读取签到状态。当天福利中心换成圣诞配色，出现飘雪、彩灯、圣诞树和台历上的圣诞帽，领取弹窗换成雪夜开礼盒；过了当天自动恢复。`snow` 是飘雪的片数、大小、速度和摆幅。系统开启「减少动态效果」时雪花静止，其余动画停在最后一帧。

后台新建福利包的表单初值在根目录 `welfare-pack.json`，前端直接读取，只在还没有任何一期时使用；之后沿用上一期的设置，开放时间接着上一期的截止时间。

## 控制台彩蛋

用户端控制台里的橙色像素小家伙偶尔从一块面板的边缘探出来：大屏（与控制台三块浮板同一断点，1024 像素起）先随机挑侧栏、顶栏、正文纸面，再挑边，侧栏是右边，顶栏是下边（倒挂探头，脸保持正着），正文是底边和左右两边；窄屏只从正文区的边出来。它走出来一点朝用户招手，停留一段时间没人点就缩回去。点中后笑（眼睛变成 ^ ^）、招手；领到额度时弹出一个裂开冒彩纸的像素彩蛋，提示「恭喜你发现彩蛋！额度 +金额，祝你每天都有好心情」，余额立即加上、页眉同步刷新；名额刚被别人领完时提示「今天的彩蛋刚被别人领走了，明天再来碰碰运气」，不发额度。系统开启「减少动态效果」时不滑动、不换帧。

只挂在用户端控制台：管理端页面、管理员代看用户、登录注册等公开页都不挂。站长客户的额度由站长管理，接口对他们返回不能出现，领取返回 `EASTER_EGG_UNAVAILABLE`（403）。

出现的节奏在根目录 `easter-egg.json` 的 `cadence`，前端直接读取：打开控制台 `first_delay_seconds`（120）秒后，每 `roll_interval_seconds`（60）秒抽一次，抽中概率 `appear_chance`（0.06），页面在后台、小家伙正在场上时不抽；抽中后先问后端这个人现在能不能领，能领才出来，停留 `stay_seconds`（12）秒。按这组值，在前台开着控制台平均约 18 分钟碰到一次（等满 120 秒后，平均第 17 次左右抽中），10 分钟内碰到的机会约四成，30 分钟内约八成。整个应用一个计时器，换页不重来。

规则在管理端「福利中心」的「彩蛋」一块设置，存在系统设置 `gotocc_easter_egg_rules`（`daily_limit` 每天全站最多被发现几次，0 即关闭；`reward` 每次送多少额度），领取时在事务里读取，读不到就报错。首次启动时这个键不存在，按 `easter-egg.json` 的 `initial_rules`（每天 10 次、每次 1）写入一次，之后以系统设置为准，重启不覆盖。次数是不小于 0 的整数（`EASTER_EGG_LIMIT_INVALID`），金额不小于 0（`EASTER_EGG_REWARD_NEGATIVE`），金额按余额精度取整。修改初始值后执行 `python3 tools/generate_easter_egg.py`，生成 `backend/internal/service/easter_egg_config_gotocc.go`。日期按站点时区，与签到同一套日历。

| 方法与路径 | 行为 |
| --- | --- |
| `GET /api/v1/easter-egg` | `available`：不是站长客户、今天全站还有名额、这个人今天还没领过 |
| `POST /api/v1/easter-egg` | 领今天的彩蛋：`found` 为真时返回本次额度和新余额；今天名额刚被领完时 `found` 为假、不发额度；今天已领过 `EASTER_EGG_ALREADY_FOUND`（409） |
| `GET /api/v1/admin/checkin/easter-egg` | 管理员：当前规则（`rules`）和统计（`stats`）：今天（站点时区）已被发现几次、累计发现次数、累计送出 |
| `PUT /api/v1/admin/checkin/easter-egg` | 管理员：保存 `daily_limit` 和 `reward`，返回与读取相同的内容 |

一次领取在同一事务里先锁住系统设置里的彩蛋规则行（全站的领取在这一行上排队），确认这个人今天没领过、今天全站的发现次数还没到上限，写一条 `easter_egg_finds` 并把额度加到余额（`users.balance`，不计入累计充值），提交后失效该用户的认证缓存与余额缓存。两个人同时抢最后一个名额只有一个写入；`(user_id, found_date)` 唯一，同一人同一天只有一条。管理员看用户余额记录时，彩蛋按每次发现一行列出（类型 `easter_egg`，来源「彩蛋」）。

迁移 `349_easter_egg_finds.sql` 新建 `easter_egg_finds` 表（只新增，不改旧表）。

## 服务状态 `/monitor`

快照里每个分组带 `popular_rank`：近 24 小时有用量记录的用户数在本人可见分组里的名次，1 最多，没人用为 0，人数相同按管理员的分组顺序。接口只给名次，不给人数。新建密钥用它推荐分组。

按分组的被动检测，只看真实用户请求，不发探测，也不依赖渠道监控开关（管理员的渠道监控页与它无关）。原 V1/V2/V3 三种用户展示和「可用渠道」页已删除，`/available-channels` 重定向到 `/monitor`；每张分组卡带倍率和可用模型。

口径（窗口内，按请求的最终结果）：

- 成功：一条用量记录（`usage_logs`），中途换号后成功的也算；中途断流（`completion_status=incomplete`）算失败。客户端主动断开（`client_disconnected`）和被上游内容策略拦下（`request_type=4`）的不计入。
- 失败：客户端收到错误（`status_code >= 400`）且归因为平台或上游（`error_owner` 为 `provider`/`platform`）的运维错误记录（`ops_error_logs`），不含业务限制（余额、并发、参数、鉴权、内容审核等）；唯独「没有可用账号」虽被标成业务限制，阶段是 `routing`，仍算平台失败。同一请求号已有用量记录的错误是换号前的中间失败，以最终结果为准；同一请求号的多条错误只算一次。
- 当前状态看最近 N 次请求的成功率：≥ 正常阈值为「正常」，≥ 波动阈值为「波动」，更低为「异常」。窗口内没有请求就没有报错，同样是「正常」；状态只有这三种。
- 状态条每格一个时段，最后一格是当前时段；格子按该时段的成功率用同样的阈值着色，没有请求的时段是正常的绿色，出了平台或上游失败才变色。
- 首字中位数只看成功请求；缓存命中率 = 缓存读 ÷（新输入 + 缓存读 + 缓存写），没有输入时显示「—」。

参数在根目录 `service-status.json`：`recent_requests`、`normal_success_rate`、`degraded_success_rate`、`bucket_count`、`bucket_minutes`、`cache_seconds`（服务端全站共用的统计缓存）、`refresh_seconds`（页面自动刷新）。修改后执行 `python3 tools/generate_service_status.py`，生成 `backend/internal/service/service_status_config_gotocc.go`；前端直接读取根 JSON。

| 方法与路径 | 行为 |
| --- | --- |
| `GET /api/v1/service-status` | 当前用户能用的分组（与可用渠道同一套可见性，专属分组只给被授权的人）及各自状态、倍率、指标和状态条 |
| `GET /api/v1/service-status/groups/:id/models` | 该分组可调用的模型，取自可用渠道同一份目录 |

倍率是该用户实际生效的倍率（含用户专属倍率）。站长客户拿到的分组已换成站长给他的客户价，不含站长成本。管理员代看用户时两个接口也在 `/api/v1/admin/support/users/:user_id/` 下提供只读版本。
