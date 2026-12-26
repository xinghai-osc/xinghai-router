# Xinghai Router

支持 OpenAI、Anthropic 与 JEV / TypeSafe System One 格式的 LLM 网关与运营后台。管理员可管理用户、密钥、渠道、路由和模型价格；用户通过一个 API Key 调用模型，并获取自己的用量、余额和账本。

## Included

- PostgreSQL migrations for users、哈希 API Key、加密渠道凭据、不可变钱包账本、用量、路由和审计记录；奖励风控的默认阈值、审核、解封、可信代理和隐私边界见[奖励风控说明](docs/reward-risk.md)。
- 基于用户会话、管理员角色和细粒度权限保护的管理 API。
- 多工作空间：个人/团队空间切换、成员角色管理、API 密钥与用量隔离；钱包和订阅仍归个人，平台管理沿用全站权限。详见[多工作空间说明](docs/workspaces.md)。
- OpenAI-compatible `GET /v1/models`、`POST /v1/chat/completions`、`POST /v1/responses`，Anthropic-compatible `POST /v1/messages`，以及 TypeSafe-compatible `POST /v1/systemone`。
- OpenAI 兼容语音中转支持 `POST /v1/audio/transcriptions`（ASR，上传 WAV 或 MP3）和 `POST /v1/audio/speech`（TTS，返回音频）。[接入与 cURL 示例](docs/media-generation.md)
- 透明 SSE、每 Key 每分钟基础限流、请求 ID、安全响应头、panic 恢复、模型别名和同优先级权重路由。
- 渠道支持独立的并发上限（`channels.max_concurrency`，留空或 0 表示不限）：达到上限的渠道只被跳过并改用其他可用渠道；全部候选渠道都满时返回 429 `channel_concurrency_exceeded`，不会把渠道繁忙记为渠道失败。
- 渠道支持配置独立的 HTTP/HTTPS/SOCKS5 出站代理（`channels.proxy_url`，代理账号密码可另填并以 `ENCRYPTION_KEY` 加密存储）：上游推理、拉取模型、渠道测试、余额查询和视频任务轮询都会走该代理；留空时保持原有直连或环境变量代理行为。
- 控制台“并发监控”页实时显示渠道、用户与分组的并发占用（`GET /admin/concurrency`，需 `logs.read`），页面打开时每 5 秒自动刷新；未设置上限的实体只要有请求进行中也会列出。单实例模式下计数来自本进程；集群模式下已设上限的实体取自共享 Redis 租约、覆盖全部副本，未设上限的实体因为没有租约可共享而只统计本副本，页面对两者分别标注。
- 对可重试上游错误自动切换备用渠道；连续失败三次的渠道冷却一分钟。管理员可在站点设置中开启故障渠道自动检测：系统会重试检测三次，全部失败后自动停用渠道。
- “路由可靠性”分组支持独立的请求重试配置（重试次数 0-10、逗号分隔的状态码与包含性范围）、后台渠道健康检查（定时全量测试或仅被动恢复、可配置频率、渠道 ID 白名单、检查成功后自动恢复上线），以及自动禁用规则（测试失败禁用、慢响应秒数阈值、状态码和上游错误关键字匹配，关键字不区分大小写）。
- 请求日志关联用户、Key、模型和最终渠道；非流式请求记录 token、按定价结算，并在上游调用前预留余额以避免并发透支。
- 支持彩虹易支付兼容接口自助充值；管理员可配置平台并动态管理支付渠道，异步通知验签后幂等入账。
- 订阅系统：按「订阅产品 → 等级 → 周期价格」组织，同一订阅的月付/年付是同一等级下的多行周期价格；等级定义赠送额度、分组、模型白名单与每周期上限，周期价格可覆盖该周期的额度。用户在同一等级上只保留一条订阅，重复购买顺延到期时间并重置本周期额度；订阅支付复用易支付，订阅期内对白名单内模型的调用跳过钱包扣费。

设置 `REDIS_URL` 后，API Key 限流使用 Redis 固定窗口计数（每 Key 每分钟）。默认 `DEPLOYMENT_MODE=single`，用户/分组/渠道并发只在单进程内计数，Redis 故障默认回退内存；这不等于多实例行为一致。多副本必须显式使用 `DEPLOYMENT_MODE=cluster`，详见下文的共享租约、配置通知和故障策略。流式响应解析上游 SSE 用量并结算；完全缺少用量的成功文本流保留请求估算兜底，并标记 `usage_source=request_estimate`，明确返回零用量则不再替换成估算。多维计量、图片计费配置与账单复算规则见 [统一用量与计费](docs/billing.md)。

## Run locally

1. Create local infrastructure: `docker compose up -d`.
2. Create configuration: `cp .env.example .env`, then replace both secrets with unique random values.
3. Export the environment variables in `.env` using your shell or an environment loader.
4. Run: `go run ./cmd/router`.
5. Check: `curl http://localhost:8080/healthz`.

## Docker deployment

Copy `.env.example` to `.env`, set unique values for `ENCRYPTION_KEY` (≥24 chars, not a docs placeholder), `POSTGRES_PASSWORD` (URL-safe), and `REDIS_PASSWORD`, then start the complete stack:

```sh
cp .env.example .env
# edit .env — compose refuses to start if required secrets are missing
docker compose up -d --build
```

The web console is available at `http://localhost:3000`; the OpenAI/Anthropic gateway is available at `http://localhost:8080`. PostgreSQL and Redis are internal-only (no published ports). Data paths default to `/mnt/data/AI-Router/{postgres,redis}` and can be overridden with `POSTGRES_DATA_PATH` / `REDIS_DATA_PATH`. Redis requires a password (`REDIS_PASSWORD`); the router receives `REDIS_URL=redis://:${REDIS_PASSWORD}@redis:6379/0` by default. Migrations run automatically when the router starts. On a fresh install, set both `BOOTSTRAP_ADMIN_EMAIL` and a unique `BOOTSTRAP_ADMIN_PASSWORD` before the first start to claim reserved user id 1. Change the password on first sign-in and remove the bootstrap variables from the deployment. Public registrations create normal user accounts.

For an external reverse-proxy network (e.g. Baota `baota_net`):

```sh
docker network create baota_net   # once
docker compose -f docker-compose.yml -f docker-compose.baota.yml up -d --build
```

Stop the stack with `docker compose down` (use `docker compose down -v` only when intentionally deleting named volumes).

### SSH 节点部署许可

`NODE_DEPLOYMENT_TARGETS` 是由部署方设置的 JSON 数组。默认 `[]` 禁止通过 SSH 下发节点配置；如仅登记节点，创建时显式传 `deploy: false`。部署会向获准主机发送数据库、Redis 连接串和集群加密密钥。请通过可信渠道确认 SSH 主机指纹和镜像摘要，然后在每个负责部署的控制端副本上配置同一份列表并重新创建或重启服务。

```dotenv
NODE_DEPLOYMENT_TARGETS='[{"ssh_host":"node.example.com","ssh_port":22,"ssh_user":"deploy","ssh_host_key":"SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","router_image":"ghcr.io/xinghai-osc/xinghai-router@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]'
```

示例中的指纹和摘要仅用于展示格式。登记时的主机、端口、用户、指纹和完整镜像引用必须与同一条记录逐项匹配。已有节点若使用 `:latest` 等标签，须先更新为获准的摘要引用。修改 SSH 主机、端口、用户、指纹或认证方式时，须在同一请求中提交该目标的 SSH 密码或私钥。移除绑定并重启负责部署的副本，可阻止之后的部署；已下发的凭据需在相应系统单独轮换。

### 单实例与多副本部署边界

已运行 `router-a`、`router-b` 和 HAProxy 的集群可用[滚动更新脚本](deploy/rolling-update.sh)逐台发布。每台通过 HAProxy 就绪检查和业务验收后才继续，旧请求沿用应用的排空协议。首次从单实例切入、部署前提及回退步骤见[滚动更新与应用迁移](docs/rolling-updates.md)。

| 配置 | 单实例 `single`（默认） | 集群 `cluster` |
| --- | --- | --- |
| 用户/分组/渠道并发 | 进程内计数，副本之间不共享 | Redis 原子获取用户、分组与渠道租约，全副本共享 |
| Redis 故障策略 | 默认 `memory` 保可用；可选 `deny` | 必须 `deny`，不允许悄悄切换本地计数 |
| 配置缓存失效 | 本地失效 + TTL | PostgreSQL 事务提交通知 + 重连清空 + TTL |
| 本地 prompt 折扣缓存 | 可选 | 必须关闭，避免副本命中差异影响计费 |

集群模式示例（所有副本使用相同数据库、Redis 数据库、密钥和模式配置）：

```dotenv
DEPLOYMENT_MODE=cluster
REDIS_URL=redis://:your-secret@your-redis:6379/0
REDIS_FAILURE_POLICY=deny
CONCURRENCY_LEASE_TTL=30s
LOCAL_PROMPT_CACHE=false
```

- `CONCURRENCY_LEASE_TTL` 支持 `5s`–`5m`，默认 `30s`。每个请求使用唯一令牌，在一个 Lua 操作中检查并占用用户/分组槽位，以 Redis 时间计算过期；每 TTL/3 续租，完成后按令牌幂等释放。崩溃或释放失败的槽位在租约过期后回收；降低上限不驱逐现有请求，但阻止继续超额准入。集群模式每次准入从 PostgreSQL 读取用户/分组并发上限，读取失败返回 503，不把故障解释为无限制。渠道上限随渠道配置缓存加载（写入后由事务通知即时失效），租约同样按渠道 ID 全局共享；渠道满只跳过该候选，因此单渠道繁忙不会让请求失败。并发监控页显示的占用在集群模式下对全部副本一致，单实例模式下只是本进程的数字。
- `deny` 优先保障共享限额：Redis 启动检查失败即拒绝启动；运行时 API Key 限流或并发后端故障返回 503，确实达到限制才返回 429。续租失败或租约丢失会取消正在进行的上游请求；已发送响应头的流式请求只能中断流，不能再改写为 503。`/readyz` 在此策略下同时检查 PostgreSQL 和 Redis；`/healthz` 仍是进程存活检查。
- `memory` 只用于单实例可用性优先场景：故障时使用独立的本地固定窗口，恢复后重新连接 Redis。两套窗口不合并，故障/恢复切换会改变限额语义，不能当作严格全局额度。日志 `event=redis_degraded` / `event=redis_recovered` 标明组件和策略，按状态变化发出；应在日志平台配置告警，日志本身不是外部告警投递。`event=concurrency_lease_lost` 表示在途请求因失去租约被取消。
- 迁移 `098_config_invalidation.sql` 为定价、渠道与密钥、路由/分组、并发上限、配额定义、站点/内容策略及订阅配置安装事务通知触发器。回滚不发送通知；各集群副本使用专用 PostgreSQL 连接监听，通知到达时清空相关缓存，重连成功后再次清空，加载中的旧数据不会重新填回已失效缓存。通知不包含配置值或秘密。数据库代理必须支持会话级 `LISTEN`（不能使用事务池模式），每副本额外预留一个连接。后续迁移 `113_channel_max_concurrency_invalidation.sql` 把 `channels.max_concurrency` 补进同一触发器，避免只在改动渠道并发上限时漏发通知。订阅目录重做后，`114_subscription_tiers.sql` 负责三层表结构与旧套餐归并，`115_subscription_invalidation.sql` 把新表与 `user_subscriptions` 重新挂上同一套触发器（可重复执行）。
- **配置通知是最终一致，不是跨副本同步屏障。** 通知处理前、网络断开或加载已经在途时仍可能读到旧配置；现有缓存 TTL（通常 5–30 秒）作为兜底，TTL 从加载完成时起算，嵌套的渠道列表/密钥缓存可能叠加到约 60 秒再加查询耗时，不承诺自提交起严格固定延迟。停用渠道、改价等需要立即一致的操作，应先排空流量并等待所有副本刷新，再恢复接入。静态环境变量不经通知更新，须一致地重启副本。
- **租约不是上游执行的 fencing 保证。** Redis 丢失数据、异步复制故障切换、管理员清空/驱逐键、进程长暂停或上游忽略取消，都可能造成短暂重叠执行。Redis 应使用独立数据库、`noeviction` 与适当持久化/高可用策略；丢失限流状态后先停止准入并排空旧请求，再恢复流量。客户端使用一个 Redis endpoint，不自动发现 Sentinel，也不处理 Redis Cluster 的 MOVED/ASK 跳转；这里的 `cluster` 指应用多副本，不表示支持 Redis Cluster 拓扑。
- 每个受限在途请求占用一个 Redis 连接，应为最大并发预留连接/文件描述符并压测。未设并发上限的请求不创建租约，只在进程内计数（供并发监控页显示本副本占用），不产生 Redis 开销。不要混跑 `single` 与 `cluster`，升级时先排空旧实例；不同项目应使用不同 Redis 数据库，避免固定命名空间冲突。
- 本地会话 JSON 文件、公开榜单/性能聚合、后台定时任务、订阅与渠道软额度仍有各自的多实例边界；本次不承诺调度器单主、文件跨副本可见或所有软额度都变为严格额度。现有 Compose 是单机启动模板（固定宿主端口），不是直接 `--scale` 的生产集群编排。生产扩容仍需负载均衡、共享数据方案与独立压测验收。

可用独立测试基础设施验证（`TEST_DATABASE_URL` 对应数据库会被集成测试清空，切勿指向业务库）：

```sh
go build ./...
go vet ./...
go test ./...
TEST_REDIS_URL=redis://127.0.0.1:6379/15 go test ./internal/app -run 'TestConcurrencyLease' -count=1
TEST_DATABASE_URL='postgres://test:password@localhost:5432/router_test?sslmode=disable' go test -tags integration ./internal/app -run 'TestIntegration.*ConfigInvalidation' -count=1
```

### Admin web console

The Vue 3 management console is in `web/`. Start the Go service first, then run:

```sh
cd web
pnpm install --frozen-lockfile
API_INTERNAL_URL=http://127.0.0.1:8080 pnpm run dev
```

Open `http://localhost:5173/auth` and create an account or sign in with email and password. The first registered account is a normal user; the administrator is bootstrapped from `BOOTSTRAP_ADMIN_EMAIL`/`BOOTSTRAP_ADMIN_PASSWORD` in the environment (see `.env.example`). Later public registrations create normal user accounts; administrators can promote users or grant individual permissions. Browser sessions use server-managed seven-day HttpOnly cookies (Secure by default); JavaScript never receives the session credential. Local HTTP development requires explicitly setting `SESSION_COOKIE_SECURE=false` on the router. Upgrades revoke old browser sessions once; see [security migration](SECURITY_MIGRATION.md). Nuxt proxies browser requests from `/api/*` to `http://127.0.0.1:8080/*`, so this development setup does not require a CORS policy. `pnpm run generate` emits single-version static pages for preview.

For the production frontend, install both apps and build from the repository root:

```sh
(cd web-legacy && pnpm install --frozen-lockfile)
(cd web && pnpm install --frozen-lockfile && pnpm run build && pnpm run test:frontend-dispatch)
API_INTERNAL_URL=http://127.0.0.1:8080 HOST=127.0.0.1 PORT=3000 node web/.output/server/index.mjs
```

Deploy the entire `web/.output` directory. The entry serves the frontend chosen by the public `/site-settings` response at the original URL. A missing or unavailable setting selects V2. Use `docker compose build web` for the same bundle in the Web image. For a split rolling deployment, point `API_INTERNAL_URL` at the stable HAProxy address. Route HTML to the Node entry. When retaining old hashed assets at the edge, publish both `web/.output/public/_nuxt/v2/` and `web/.output/v1/public/_nuxt/v1/` under their original URL prefixes.

The service performs migrations automatically at startup. `base_url` for a channel must be an HTTPS origin or path prefix without `/v1`; for example, `https://api.openai.com`. Loopback HTTP URLs are also accepted for local services such as Ollama, for example `http://127.0.0.1:11434`. Channel credential storage remains `plaintext` by default for operational compatibility. Opt in with `CHANNEL_CREDENTIAL_STORAGE=encrypted` and explicitly migrate existing rows as described in [SECURITY_MIGRATION.md](SECURITY_MIGRATION.md). Encrypted channel, merchant and service secrets depend on `ENCRYPTION_KEY`; keep it stable and securely backed up.

### 易支付充值

本项目使用彩虹易支付兼容的页面支付协议。在线充值是可选功能，由具有 `system.manage` 权限的管理员在控制台“支付设置”页面配置，不使用支付环境变量。管理员可以设置启用状态、易支付平台地址、控制台公网地址、商户 ID 和商户密钥；商户密钥使用 `ENCRYPTION_KEY` 加密保存，不会通过查询 API 返回。

管理员还可以自行新增、修改、停用和删除支付渠道。渠道代码会原样作为易支付的 `type` 参数提交，例如可添加 `alipay / 支付宝`、`wxpay / 微信支付`，具体代码以使用的易支付平台文档为准。删除渠道不会删除已产生的支付订单。

假设控制台公网地址配置为 `https://router.example.com`，易支付商户后台应允许服务端通知地址：

```text
https://router.example.com/api/payments/epay/notify
```

Nuxt 会将 `/api/*` 转发给 Go 服务。若绕过 Nuxt 直接暴露 Go 服务，则通知路径为 `/payments/epay/notify`。生产环境的平台地址和控制台公网地址必须使用 HTTPS；只有 `localhost` 和 `127.0.0.1` 可使用 HTTP。

支付管理 API 为 `GET|PUT /admin/payment-settings`、`POST /admin/payment-methods`、`PUT /admin/payment-methods/{id}` 和 `DELETE /admin/payment-methods/{id}`，均要求 `system.manage` 权限。

用户可在钱包页面发起充值，也可使用账户 API：

```sh
curl -X POST http://localhost:8080/account/payments \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' \
  -H 'Content-Type: application/json' \
  -d '{"amount":"10.00","type":"alipay"}'
```

响应中的 `pay_url` 用于跳转易支付收银台。可通过 `GET /account/payments` 查询最近订单，或通过 `GET /account/payments/{order_no}` 查询单笔状态。浏览器同步返回不会触发入账；只有签名、商户 ID、成功状态和订单金额均通过校验的异步通知才会入账。重复通知会返回 `success`，但不会重复增加余额。

## 订阅系统

订阅采用三层结构：**订阅产品 → 等级 → 周期价格**。管理员在“订阅产品”页面创建一个订阅（如“星海会员”），为它添加若干等级（基础版/高级版/旗舰版），再为每个等级配置一个或多个计费周期价格（小时/天/周/月/年）。同一订阅的月付、季付、年付因此是同一等级下的多行周期价格，不再需要拆成多个彼此独立的套餐。

等级承载权益：赠送额度（激活时一次性充值进用户钱包并写入账本 `subscription_topup`，可叠加按量计费）、自动加入分组、模型白名单（留空表示全部模型可用）、每周期最大请求数与最大额度，以及额度耗尽策略。周期价格除了金额与币种，还可以单独覆盖赠送额度、每周期请求数与每周期额度；留空表示继承等级默认值，这是“年付给一年额度、月付给一月额度”的表达方式。

同一等级允许存在多个订阅实例（例如管理员单独发放的多份额度）。普通购买/续费会顺延一个当前有效实例的到期时间，并将其本周期额度重置为所购周期的额度；管理员新增订阅时可创建同等级的独立实例。已持有同产品较低等级的有效实例时，购买更高等级会被识别为升级：等级就地切换，计费周期与到期时间不变，只按当前周期剩余时长支付差价（差价为 0 时直接生效，不生成支付订单），本周期额度重置为新等级该周期的额度并补发等级间额度差额。创建或编辑 API Key 时可绑定其中一个有效实例：绑定后该 Key 只使用该实例的订阅权益与额度，不会借用同等级的其他实例；留空则沿用系统自动选择。订阅期内，对该实例等级白名单内（或白名单为空时的全部模型）的调用会跳过钱包结算，达到本周期上限后按 `overage_policy` 处理。

订阅相关 API：

```sh
# 浏览对外可见的订阅产品（无需登录）
curl http://localhost:8080/subscription-plans

# 用户订阅某个等级的某个周期
curl -X POST http://localhost:8080/account/subscriptions \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"tier_id":"TIER_UUID","billing_period":"month","payment_type":"alipay","auto_renew":false}'

# 余额直付（立即生效）
curl -X POST http://localhost:8080/account/subscriptions/balance \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"tier_id":"TIER_UUID","billing_period":"year"}'

# 查询升级报价（非升级场景返回 data: null）
curl "http://localhost:8080/account/subscription-upgrade?tier_id=TIER_UUID&billing_period=month" -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1'

# 查询我的订阅与订单
curl http://localhost:8080/account/subscriptions -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1'
curl http://localhost:8080/account/subscription-orders -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1'
# 取消订阅（不再续费，当前周期内仍有效）
curl -X POST http://localhost:8080/account/subscriptions/{id}/cancel -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1'
```

易支付异步通知通过签名、商户 ID 与金额校验后激活订阅：顺延当前周期、把赠送额度充值进钱包、按需加入分组，并重置本周期额度；同一订单重复通知幂等返回 `success` 但不重复发放。

管理员 API：`GET|POST /admin/subscription-products`、`PUT|DELETE /admin/subscription-products/{id}`（`system.manage`）管理整个三层目录，`DELETE` 默认拒绝删除仍有用户订阅的订阅（可用 `?force=1` 强制），以及 `GET /admin/subscriptions`（`users.read`）查看全站订阅。产品请求体示例：

```json
{
  "name": "星海会员",
  "description": "适合个人开发者",
  "sort_order": 10,
  "enabled": true,
  "tiers": [
    {
      "level": 1,
      "name": "基础版",
      "credit_amount": "30",
      "group_id": "",
      "model_whitelist": [],
      "max_requests_per_period": 1000,
      "max_credit_per_period": null,
      "overage_policy": "allow_wallet",
      "model_quotas": [],
      "sort_order": 0,
      "enabled": true,
      "prices": [
        { "billing_period": "month", "price": "29.00", "currency": "CNY", "sort_order": 0, "enabled": true },
        { "billing_period": "year", "price": "299.00", "currency": "CNY", "max_requests_per_period": 12000, "sort_order": 1, "enabled": true }
      ]
    }
  ]
}
```

等级上的 `max_requests_per_period` 限制每个计费周期的请求数；`max_credit_per_period` 按成本限制周期内订阅覆盖请求的总消耗（数值来自定价规则）。`overage_policy` 为 `allow_wallet`（默认，额度耗尽后按钱包计费）或 `block`（耗尽后拒绝请求，返回 402 `subscription_quota_exceeded`）。`model_quotas` 可按模型单独设置 `max_requests_per_period` / `max_credit_per_period`，未填写的维度继承等级值。周期价格里的同名字段是该周期的覆盖值，留空即继承等级。


## Administration API

All `/admin` endpoints require an authenticated account session cookie. Console writes also require `X-Xinghai-Request: 1`; use a private curl cookie jar (`-b cookies.txt -c cookies.txt`), not an account Bearer token. An `admin` user has every permission. Other users must be individually granted the permission required by each endpoint, except authorization changes remain admin-only.

| Permission | Access |
| --- | --- |
| `users.read` | List users |
| `users.manage` | Manage ordinary user profiles, not roles or permissions |
| `users.authorize` | Change other users' roles/permissions; admin-only, never self-service |
| `keys.manage` | Create, list, and revoke API keys |
| `channels.read`, `channels.manage` | View or manage upstream channels |
| `logs.read`, `audit.read` | View request or audit logs |
| `pricing.read`, `pricing.manage` | View or edit pricing |
| `wallets.manage`, `routes.manage`, `quotas.manage` | Manage balances, model routes, or quotas |
| `system.manage` | Manage system settings, plans and groups; not authorization |

Promote a user or grant permissions using `POST /admin/users/{id}/role` with `{"role":"admin"}`, and `PUT /admin/users/{id}/permissions` with `{"permissions":["channels.read","logs.read"]}`. These operations require `users.authorize`, an admin actor, a different target account and password reauthentication within five minutes. `users.manage` does not grant authorization authority, and profile edits cannot be used by ordinary managers to take over privileged accounts.

## Account API

Register an account. Passwords must have at least eight characters; the service stores only bcrypt password hashes. A successful registration or login sets a seven-day HttpOnly session cookie and returns only its expiry. The default Secure flag requires HTTPS; set `SESSION_COOKIE_SECURE=false` only for local HTTP development.

```sh
umask 077
curl -c cookies.txt -X POST http://localhost:8080/auth/register \
  -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","name":"Example User","password":"a-strong-password"}'
```

Log in with `POST /auth/login` using `{"email":"user@example.com","password":"a-strong-password"}` and `X-Xinghai-Request: 1`, saving `Set-Cookie` in a private cookie jar. Use that cookie for `GET /account/me`, and revoke the current session using `POST /auth/logout`. Before revealing stored keys or changing users, call `POST /auth/reauthenticate` with `{"password":"a-strong-password"}` and save its rotated cookie (`-b cookies.txt -c cookies.txt`); verification lasts five minutes. OAuth-only users need a local password (via verified-email password reset) before these sensitive operations.

Create an API key. The full `key` in the response is displayed only at creation time:

```sh
curl -X POST http://localhost:8080/admin/keys \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"USER_UUID","name":"development"}'
```

Restrict the models a key may call with `allowed_models`. An empty list allows every model the key's group reaches; entries are exact model names or `*` wildcard patterns. The gateway rejects any other model with `403 model_not_allowed`, and `GET /v1/models` lists only the allowed ones.

```sh
curl -X PUT http://localhost:8080/account/keys/KEY_UUID/models \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' \
  -H 'Content-Type: application/json' \
  -d '{"allowed_models":["gpt-4o","gpt-4o-mini","claude-3*"]}'
```

API Key 可以用 `allowed_models` 限制可调用的模型：留空表示允许分组内的全部模型，条目可以是精确模型名或带 `*` 的通配符。调用未授权的模型会返回 `403 model_not_allowed`，`GET /v1/models` 也只返回允许的模型。

Create an OpenAI-compatible upstream channel:

```sh
curl -X POST http://localhost:8080/admin/channels \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' \
  -H 'Content-Type: application/json' \
  -d '{"name":"openai","base_url":"https://api.openai.com","api_key":"PROVIDER_KEY","models":["kimi-k3-mini"],"priority":100}'
```

创建渠道时可选 `provider`：`openai`、`ollama`、`kimi`、`opencode_go`、`anthropic` 或 `jev` 等。Ollama、Kimi 和 OpenCode Go 使用各自的 OpenAI-compatible 接口；Anthropic 渠道会转换为 Messages API。JEV / TypeSafe 可直接使用 `provider:"jev"`，省略 `upstream_format`（管理后台保留“自动”）即可使用 JEV 协议，无需选择 Custom。旧的 `provider:"custom"` + `upstream_format:"jev"` 配置仍然兼容。`base_url` 不要包含末尾的 `/v1`：

```sh
# 本机 Ollama，API Key 会被 Ollama 忽略
curl -X POST http://localhost:8080/admin/channels \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"name":"ollama","provider":"ollama","base_url":"http://127.0.0.1:11434","api_key":"ollama","models":["qwen3-coder:30b"],"priority":100}'

# Kimi / Moonshot
curl -X POST http://localhost:8080/admin/channels \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"name":"kimi","provider":"kimi","base_url":"https://api.moonshot.cn","api_key":"MOONSHOT_API_KEY","models":["kimi-k2.6"],"priority":100}'
```

OpenCode Go 使用相同方式创建渠道并设置 `"provider":"opencode_go"`，填写其 OpenAI-compatible API origin、订阅 API Key 和可用模型 ID。Anthropic 上游使用 `"provider":"anthropic"`、`https://api.anthropic.com` 和 Anthropic API Key。TypeSafe JEV 渠道示例：

```sh
curl -X POST http://localhost:8080/admin/channels \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"name":"typesafe-jev","provider":"jev","base_url":"https://api.typesafe.ai","api_keys":"TYPESAFE_API_KEY","models":["jev-latest"],"test_model":"jev-latest","priority":100}'
```

JEV 用户端调用 `POST /v1/systemone`，使用网关 API Key 的 `Authorization: Bearer` 认证。请求体保持 TypeSafe System One JSON：`model`、`state` 和 `questions`；`questions` 可混合 `noul`、`choice`、`score`。网关只选择有效上游格式为 JEV 的渠道（`provider:"jev"` 默认使用 JEV，也兼容显式 `upstream_format:"jev"`），转发到 `/v1/systemone`，使用上游 Bearer Key，并原样返回同步 JSON 响应和上游错误（包括状态码和 `Retry-After`）。不做 OpenAI / Anthropic 与 JEV 的语义转换，其他协议的请求也不会选择 JEV 渠道。

配置与兼容说明：

- 创建渠道后，须关联用户 API Key 使用的分组（或设置个人渠道归属），配置 `jev-latest` 的启用定价规则，并确保余额或订阅额度可用；只创建渠道并不会绕过网关的路由、鉴权与计费检查。
- 管理后台直接选择 JEV / TypeSafe 提供商，空白接口地址会自动填入 `https://api.typesafe.ai`；上游格式保留“自动”即可，无需选择 Custom 或手动切换格式。“拉取模型”可读取 TypeSafe 原生模型列表；填写 `test_model` 后渠道测试会发送真实 JEV 请求。`upstream_path` 可覆盖默认路径，模型映射与请求参数覆写仍生效，JSON 数值精度保持不变。修改必填字段的覆写配置可能被上游拒绝。
- 以当前 [TypeSafe HTTP API](https://docs.typesafe.ai/api) 和 [服务端 OpenAPI](https://api.typesafe.ai/openapi.json) 为准：`model`、非 null 的 `state`（字符串、对象或数组）与非空 `questions` 必填；SDK 的默认模型在 SDK 端处理。Score 的 `criteria` 为非空数组且元素不能为 null；建议按官方示例使用至少两级评分。
- 官方 JEV 不提供 SSE 流式协议。省略 `stream` 或设为 `false`；其他值返回 422，转发时移除该字段。JEV 请求体上限 2 MiB，超限返回 413，参数校验失败返回网关 422 错误。
- 重试、Key 轮换、自动禁用、配额与内容审查复用网关配置，不额外套用 TypeSafe SDK 的重试策略；按 `usage.input_tokens` / `usage.output_tokens` 结算。客户端应设置请求超时；本次没有修改现有的全局超时策略。
- 本次支持 TypeSafe SDK 的 System One 调用，但网关公共 `GET /v1/models` 仍是 OpenAI 列表格式；不能直接用于 TypeSafe SDK 的原生 `models.list()`。可手动指定渠道配置的模型名。

```sh
curl http://localhost:8080/v1/systemone \
  -H "Authorization: Bearer $XINGHAI_API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"jev-latest","state":"I was charged twice","questions":{"refund":{"type":"noul","instructions":"Does the user request a refund?"},"department":{"type":"choice","instructions":"Which department?","criteria":{"billing":"Payments and refunds","technical":"Software bugs"}},"urgency":{"type":"score","instructions":"How urgent?","criteria":["Routine","Urgent","Emergency"]}}}'
```

List management data with `GET /admin/users`, `GET /admin/keys`, `GET /admin/channels`, `GET /admin/request-logs`, `GET /admin/pricing`, and `GET /admin/audit-logs`. Revoke a user key with `POST /admin/keys/{id}/revoke`; enable or disable a channel with `POST /admin/channels/{id}/status` and `{"enabled":true}` or `{"enabled":false}`.

Set a model price (currency units per million tokens), then top up or adjust a user's balance:

```sh
curl -X POST http://localhost:8080/admin/pricing \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"model":"kimi-k3-mini","input_per_million":0.15,"cached_input_per_million":0.075,"output_per_million":0.60,"multiplier":1}'

# 从 NewAPI 同步 token 模型定价；price_per_quota_unit 是 quota_per_unit 配额对应的本地货币价格
curl -X POST http://localhost:8080/admin/pricing/newapi/sync \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"base_url":"https://newapi.example.com","api_key":"NEWAPI_SESSION_OR_TOKEN","price_per_quota_unit":0.000002}'

curl -X POST http://localhost:8080/admin/wallets/adjustments \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"user_id":"USER_UUID","amount":10,"note":"initial credit"}'
```

同步会读取 NewAPI 的 `/api/status` 与 `/api/pricing`，将 token 计费模型的 `model_ratio`、`completion_ratio` 和 `cache_ratio` 换算为每百万 token 的本地价格。`price_per_quota_unit` 是 `quota_per_unit` 个 NewAPI 配额的本地货币价格，例如 NewAPI 的 `quota_per_unit` 为 500,000，且 500,000 配额兑换 1 元时填 `1`。按次计费模型不会被导入；已存在规则的结算倍率保持不变。

Create a public-model alias for a specific channel, or apply a request quota to a user/API key:

```sh
curl -X POST http://localhost:8080/admin/model-routes \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"public_model":"kimi-k3","upstream_model":"provider-kimi-k3","channel_id":"CHANNEL_UUID","priority":10,"weight":100}'

curl -X POST http://localhost:8080/admin/quota-limits \
  -b cookies.txt -c cookies.txt -H 'X-Xinghai-Request: 1' -H 'Content-Type: application/json' \
  -d '{"user_id":"USER_UUID","window":"day","max_requests":1000}'
```

## Gateway API

Call the gateway with the API key returned by `/admin/keys`:

```sh
curl http://localhost:8080/v1/models -H "Authorization: Bearer $XINGHAI_API_KEY"

curl -N http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer $XINGHAI_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"kimi-k3-mini","messages":[{"role":"user","content":"Hello"}],"stream":true}'
```

Anthropic 客户端（包括将 OpenCode 的 Anthropic provider 指向本服务）可使用 `x-api-key` 调用 `/v1/messages`。请求、非流式响应、SSE 和工具调用会在 Anthropic Messages 与上游 OpenAI Chat Completions 格式之间转换：

```sh
curl -N http://localhost:8080/v1/messages \
  -H "x-api-key: $XINGHAI_API_KEY" \
  -H 'anthropic-version: 2023-06-01' \
  -H 'Content-Type: application/json' \
  -d '{"model":"kimi-k2.6","max_tokens":1024,"messages":[{"role":"user","content":"Hello"}],"stream":true}'
```

OpenAI Responses 客户端可调用 `/v1/responses`。`instructions`、字符串或数组形式的 `input`（含 `message`、`function_call`、`function_call_output` 条目）、`tools`、`tool_choice`、`max_output_tokens` 和 `text.format` 会转换为上游 Chat Completions 请求；非流式响应和 SSE 事件（`response.created`、`response.output_text.delta`、`response.function_call_arguments.delta`、`response.completed` 等）会转换回 Responses 格式。Response Lite 使用同一路径并携带 `X-OpenAI-Internal-Codex-Responses-Lite: true`；其请求会自动补齐 `reasoning.context=all_turns` 和 `parallel_tool_calls=false`，不支持的 hosted tool 类型会被拒绝。

Responses 客户端也可以通过 `GET /v1/responses`（或 `/responses`、`/backend-api/codex/responses`）建立 WebSocket。首条消息使用 `{"type":"response.create","model":"MODEL","input":"Hello"}`；后续消息可以省略 `model` 并使用 `previous_response_id`。本系统接收客户端 WebSocket 后通过现有 HTTP/SSE 上游桥接，并直接发送 JSON Responses 事件；`response.append` 不支持。

```sh
curl -N http://localhost:8080/v1/responses \
  -H "Authorization: Bearer $XINGHAI_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"kimi-k3-mini","input":"Hello","instructions":"Be brief","stream":true}'
```

OpenCode 配置示例：

```json
{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "xinghai": {
      "npm": "@ai-sdk/anthropic",
      "name": "Xinghai Router",
      "options": { "baseURL": "http://localhost:8080/v1", "apiKey": "sk-xh-your-key" },
      "models": { "kimi-k2.6": { "name": "Kimi K2.6" } }
    }
  }
}
```

The router selects an enabled channel advertising the requested model. It tries the highest numeric priority first, distributes equal-priority traffic by weight, and retries a different eligible channel for connection errors and responses matching the configured retry status codes (by default every status except `2xx`, `408`, and `504`, up to 3 retries). Upstream errors matching the configured auto-disable status codes or keywords disable the channel immediately, and the optional background health check probes channels on a schedule (`scheduled_all`) or only after automatic disabling (`passive_recovery`), bringing recovered channels back online when configured. Manage these options through `GET|PUT /admin/reliability-settings` (`system.manage`).

## 安全升级

权限拆分、HttpOnly 会话、敏感操作再认证、渠道明文凭据的显式加密迁移，以及文本/图片/WS 资源上限见 [SECURITY_MIGRATION.md](SECURITY_MIGRATION.md)。上线前请确认 HTTPS、重新登录窗口和旧 SQL 运维流程，不能只替换后端二进制而保留旧前端。

## Production checklist

Use this before exposing the stack on a public host.

### Secrets and identity

1. Copy `.env.example` to `.env` and set unique values for `ENCRYPTION_KEY` (≥24 characters, not a documented placeholder), `POSTGRES_PASSWORD` (URL-safe), and `REDIS_PASSWORD`. Compose and the router refuse insecure/missing secrets. **Never rotate `ENCRYPTION_KEY` without re-encrypting provider and payment secrets** — lost keys make ciphertext unrecoverable.
2. Set `BOOTSTRAP_ADMIN_EMAIL` and `BOOTSTRAP_ADMIN_PASSWORD` before the first registration on a fresh database. Bootstrap closes permanently after initializing reserved id 1. Upgrades with existing accounts retain their current identities and administration settings. Remove the bootstrap settings from every replica before upgrading. Drain old router versions before applying migrations 146 and 147 so all replicas use the same recovery protocol. Ask users with pending password resets to request a fresh link after the upgrade. Each new link belongs to a specific account and expires on a password, email, role, or account activation change.
3. Prefer enabling Geetest and/or SMTP email verification for public registration (`GEETEST_*`, `SMTP_*` or admin site settings).

### Network and TLS

1. Terminate TLS at a reverse proxy (Nginx, Caddy, cloud LB). Forward `X-Forwarded-Proto: https` so the router can emit HSTS on API responses. Set `TRUSTED_PROXIES` to the proxy CIDRs (or `loopback,private`) so auth rate limits and audit logs use the real client IP from `X-Forwarded-For` / `X-Real-IP`; leave it empty to ignore spoofable proxy headers.
2. Expose only the web console and/or the gateway ports you need. Keep PostgreSQL and Redis off the public network (compose already binds them internally).
3. Channel `base_url` values must be HTTPS (HTTP only for loopback). Payment `base_url` / `public_base_url` must be HTTPS in production.

### Rate limiting and scale

1. Compose requires `REDIS_PASSWORD` and injects `REDIS_URL=redis://:${REDIS_PASSWORD}@redis:6379/0` so API-key and auth rate limits are shared across router replicas. Without Redis the limiter is process-local.
2. Horizontal scaling: run multiple router replicas behind the proxy only when Redis-backed limiting is enabled; wallet reservation already lives in PostgreSQL.
3. `API_KEY_RATE_LIMIT_PER_MINUTE` sets the gateway budget per API key (positive integer, default 60). Use the same value on all replicas. It does not change the login, registration, or email-code limits (10, 5, and 5 per minute), wallet checks, or user/group/channel concurrency limits.
4. Size `DB_MAX_CONNS` per replica within the PostgreSQL connection budget. Successful wallet requests send the request log and settlement in one synchronous database batch. To keep the pool responsive for new requests, the gateway limits competing settlement batches to the pool size. After 100 ms waiting for a slot, a batch goes directly to the pool rather than skipping settlement.
5. Requests spending from one wallet compete for a single PostgreSQL row. Each router replica normally admits five reservation writes and two settlement/release writes per wallet at a time, before taking a database connection. These slots are not held while streaming. After one second of contention a writer falls back to normal database admission. Balance checks, holds, and idempotent settlement are always enforced by PostgreSQL, including across replicas.

### Benchmark the gateway

Set `TEST_DATABASE_URL` to an isolated PostgreSQL test URL with `CREATEDB` and run:

```sh
go test ./internal/app -v -run '^$' -bench '^BenchmarkGateway(Concurrent|SharedWallet)Stream$' -benchtime=4096x -count=3 -benchmem
```

Each benchmark creates a temporary database, uses a 16-connection pool, and runs 64 and 256 HTTP clients against a local streaming upstream (128 output tokens with no generation delay). `Concurrent` gives each client a separate wallet. `SharedWallet` sends every request through the same API key and wallet. Both use a high in-memory test rate limit. Compare client time to first text, P95 completion time, and aggregate throughput including synchronous settlement. Pool metrics include background writes but exclude local queue time. The final counts include warm-up and calibration requests. Content audits are best-effort and use a separate bounded queue. The benchmark checks request logs, usage snapshots, charges, and reserved balances. These numbers are not estimates of provider generation speed or production capacity.

### Operations

1. Liveness: `GET /healthz` (process up). Readiness: `GET /readyz` (PostgreSQL ping). Compose healthchecks use `/readyz`.
2. Back up PostgreSQL regularly. Redis AOF is enabled in compose for limiter state durability, but Postgres is the source of truth for accounts and billing.
3. After deploy: confirm the bootstrap administrator can sign in, and check `docker compose logs -f router` for migration errors; run `go test ./...` and `go vet ./...` in CI.

### Known production limits

- Streaming (SSE) requests using wallet billing reserve funds before contacting the provider. Complete usage is settled when the stream closes; missing or incomplete usage is recorded without a wallet charge, and the unused hold is released.
- Browser payment return URLs never credit balances; only the signed `epay/notify` callback does (idempotent on `order_no`).

## Verify

Run `go test ./...` and `go vet ./...`.
