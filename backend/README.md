# Go 后端

按 `go-microservice-standard` 建立 Go 多模块工程：共享 `common` 和 `portal/identity` 身份服务。使用 Gin、GORM/PostgreSQL、Redis v8、Viper、Logrus、Resty；显式装配依赖，controller → service → repository。完整响应 helper 沿用规范资产，不在 controller 自定义业务响应。

## 启动

需要 Go 1.25、PostgreSQL、Redis，以及与小程序一致的微信 AppID / AppSecret。这里不包含数据库或 Redis 的自动安装。新安装在 `jushe` 数据库执行 `script/pg.sql`，所有表直接创建在 `public`，不会启动时自动修改表结构。旧版两个 schema 的升级使用 `psql -d jushe -v identity_schema=原用户模式名 -v base_schema=原语言模式名 -f script/002_move_identity_to_public.up.sql`，运行前用 `\dn` 确认并填写实际名称（两个参数均须提供，仅用于尚未迁入 public 的旧库）：保留数据迁表后删除空 schema，不使用 CASCADE。`script/legacy` 只保留已执行过的历史记录，不用于新安装。

从 `backend/portal/identity` 目录运行。默认读取 `config/config.yaml`；配置值可通过以下环境变量覆盖：

| 变量 | 用途 |
| --- | --- |
| APP_POSTGRES_DSN | PostgreSQL DSN，包含数据库与凭据 |
| APP_REDIS_ADDR / APP_REDIS_PASSWORD / APP_REDIS_DB | Redis 连接配置 |
| APP_WECHAT_SUBSCRIPTIONS | [微信订阅消息配置](../docs/WECHAT-SUBSCRIPTIONS.md)，缺省关闭 |
| APP_WECHAT_APP_ID / APP_WECHAT_APP_SECRET | 微信服务端登录凭据 |
| APP_HTTP_PORT | HTTP 端口，默认 8081 |
| APP_SESSION_TTL | 会话有效期，默认 2h，允许 1m–24h |
| APP_LOG_LEVEL | 日志等级，默认 info |

`APP_ENV=local` 时读取 `config/config.local.yaml`，此文件已忽略。不要提交真实凭据；生产使用部署环境注入。H5 联调需要在 YAML `server.origins` 中明确允许前端 origin，如 `http://127.0.0.1:5173`，不使用通配符。

```bash
cd backend/portal/identity
GOWORK=off go mod download
GOWORK=off go run .
```

本机现有 Docker 联调配置保存在已忽略的 `config/config.local.yaml`，对应 PostgreSQL `127.0.0.1:5432/jushe` 和 Redis `127.0.0.1:6379`；密码仅在本地文件中。启动该配置：

```bash
cd backend/portal/identity
APP_ENV=local GOWORK=off go run .
```

前端 `.env.local` 指向 `http://127.0.0.1:8081`，仅限电脑开发模式；需重启前端开发编译。手机预览不能使用该回环地址，生产构建也不能使用 HTTP。

### VS Code 调试启动

用 VS Code 打开整个 `jushe` 项目根目录，安装推荐的 Go 扩展（`golang.go`）。进入「运行和调试」，选择「局社后端 · identity（本地）」后按 F5；首次提示安装 Delve 调试器时按扩展提示安装。

`.vscode/launch.json` 已设置服务工作目录、`APP_ENV=local` 与 `GOWORK=off`，读取 `config/config.local.yaml`，不在调试配置中保存密钥。先保持 PostgreSQL / Redis 容器运行，并完成数据库迁移。默认监听 8081，停止按钮会结束本次调试进程；不要同时用终端启动另一份占用同一端口的服务。

缺少配置、迁移、数据库、Redis 或语言资源时启动失败。`/health/live` 检查进程，`/health/ready` 检查 PostgreSQL 与 Redis；编译通过不代表真实微信联调完成。

## 登录接口契约

### 微信原生手机号注册 / 登录

登录按钮使用 `open-type="getPhoneNumber"`，仅微信原生授权弹窗，不再在登录后显示自定义头像昵称弹层。拒绝或取消授权不会请求注册接口；H5仅提示在微信小程序中操作，不模拟成功。头像昵称可稍后通过「我的 → 编辑资料」自愿设置。

客户端获取两个不同的一次性凭证：`uni.login` 的 `code` 用于获取 OpenID；原生 `getphonenumber` 事件的 `detail.code` 作为 `phoneCode` 换取手机号。登录接口二者均为必填，不接受手机号字符串替代授权。Go 在两次微信验证都成功后才创建账号或更新已验证手机号，并签发 Redis 会话；失败时不创建账号、不发会话。

现有数据库先执行 `script/003_wechat_phone.up.sql`，为 `public.auth_user` 增加可空 `phone_number` 和 `phone_verified_time`；历史用户及其 ID、昵称、头像保留，下次手机号登录时补全。新装仍用 `pg.sql`。账号以 AppID + OpenID 唯一关联，不因手机号相同自动合并账号；手机号不通过 user DTO、日志或公开信息卡片返回。

服务端使用 `stable_token` 获取应用访问令牌，进程内缓存至提前60秒到期并合并并发刷新；微信明确返回令牌失效时最多刷新重试一次。此令牌只在后端使用，和用户会话 token 不同。整条登录链路超时15秒；前端等待20秒。密钥、code、令牌及微信原始响应不得写日志。

真实联调需确保微信后台已具备手机号能力及可用额度，隐私保护指引中声明手机号用途，并按微信要求配置服务器 IP 白名单、合法域名。使用真机验证原生授权；浏览器不能弹出微信手机号选择界面。后端变更后请在 VS Code 停止并重新 F5，前端重新编译微信小程序。本实现没有代替你开通微信平台能力。

### 可选头像与昵称编辑

仅「我的 → 编辑资料」显示 `WeChatProfileSheet`。微信使用 `button open-type="chooseAvatar"` 与 `input type="nickname"`；选择头像回调获取 `e.detail.avatarUrl` 临时路径，确认时用 `uni.uploadFile` 将文件和昵称提交当前用户接口，保存成功后更新资料。不是调用旧的用户资料授权接口，也不强制用户在手机号注册时填写。

`POST /v1/auth/me/profile` 需要 Bearer 会话及 member 角色。首次提交使用 multipart/form-data，字段 `nickname` 与文件 `avatar`；已存在头像时可以只用 form-urlencoded 提交 `nickname`。用户 ID 始终从会话取，忽略客户端传入的账号/头像 URL。返回标准成功 envelope 的 user，字段与 `/me` 一致。

昵称去除首尾空白后需2–20个 Unicode 字符、不含控制符，不接受初始占位名「微信用户」。头像只接受2MiB以内的真实 JPG/PNG，校验解码尺寸，中心裁成正方形并重编码为最大512px JPEG，原文件名不使用。公开读取路径 `/v1/media/avatars/<随机文件名>.jpg`；该相对路径由前端按接口 origin 解析，本地 HTTP 仅开发模式允许。头像是公开资料，不上传敏感图片。

文件保存位置由 `media.avatar_dir` 配置，默认服务目录 `./storage/avatars`，已被 Git 忽略；用户表沿用现有 nickname/avatar_url，无需新增迁移。数据库更新失败会移除本次新文件，历史头像不自动清理。部署必须持久化该目录，多实例需共享文件存储或后续迁移对象存储；只备份数据库不能恢复头像。小程序上线还需配置 uploadFile / 图片访问相关合法域名。当前完成格式校验，不等于已接入服务端违规图片/文本审核；生产开放资料前需接入相应内容安全能力。

- `POST /v1/auth/wechat/login`：JSON `{"code":"uni.login 返回的一次性 code","phoneCode":"原生手机号授权返回的一次性 code"}`。
- `GET /v1/auth/me`：`Authorization: Bearer <accessToken>`。
- `POST /v1/auth/logout`：同上，撤销当前会话。

成功返回 `{"code":"1000000","msg":"…","data":…, "time":"Unix 秒"}`。登录 data 为 `{accessToken,tokenType:"Bearer",expiresIn,user:{id,nickname,avatarUrl}}`；`expiresIn` 单位秒，用户 ID 为十进制字符串。普通业务失败仍为 HTTP 200，请检查业务 code；身份失效为 HTTP 401。前端不得凭 code 自行创建登录状态。

微信交换由服务端调用 `jscode2session` 和 `getuserphonenumber`，不会返回 openid、session_key、完整手机号或 AppSecret。32 字节随机不透明 token 的 SHA-256 摘要保存在 Redis；支持过期与注销，账号禁用/删除检查在请求时执行。两种一次性 code 分开防重复、每 IP 每分钟最多 10 次登录，Redis 故障时拒绝登录。日志不记录 token、code、凭据或微信请求 URL。

生产接口必须使用 HTTPS，并在微信后台配置 request 合法域名。手机号仅在用户主动原生授权后获取；头像、昵称不自动读取。

## 工程边界与测试

活动及报名接口见下节。支付尚未接入，微信订阅消息需配置模板并完成真机验证。普通活动用户只具有 member 角色；未来管理角色/菜单权限、OAuth2 授权服务及内部服务接口需要独立实现，不允许客户端请求头绕过鉴权。

分别在两个模块运行检查（backend 根目录不是模块，不能使用 `GOWORK=off go test ./...`）：

```bash
cd backend/common
GOWORK=off go test -race ./...
GOWORK=off go vet ./...
# 另一个终端，项目根目录开始
cd backend/portal/identity
GOWORK=off go test -race ./...
GOWORK=off go vet ./...
```

测试覆盖微信失败、code 并发重放、会话撤销、账户禁用、权限拦截和响应格式。使用注入替身的单元测试不代替真实 PostgreSQL/Redis/微信端到端验收。

## 活动与报名

新库使用 `script/pg.sql`。从 003 起升级时，按顺序执行缺少的迁移 `script/004_meetups.up.sql`、`script/005_chat.up.sql`、`script/006_favorites.up.sql`、`script/007_locations.up.sql`、`script/008_subscriptions.up.sql`。迁移后重新启动 identity。启动会检查新表，服务不会自动修改表结构。微信小程序开发环境和 H5 共用 `VITE_IDENTITY_BASE_URL`。

| 路由 | 作用 |
| --- | --- |
| POST /v1/meetup-discovery | 可匿名，JSON 传 latitude、longitude 和 offset。返回与发现列表相同的活动和可选的 distanceM，单位为米 |
| GET /v1/meetups | 公开列表，按创建时间倒序。offset 从 0 起，每页 50 条。登录后 scope=hosted 或 mine 可查发起或报名历史，scope=favorites 按收藏时间倒序返回未取消的收藏。favorited 为本人收藏状态，hostedCount 为局主未取消的发起场次 |
| GET /v1/meetups/:id | 返回包含单个活动的数组，集合细节仅对局主、正式成员、收费审核通过待付款者开放。取消后仅局主保留集合细节 |
| POST /v1/meetup-images | 登录后使用 multipart 字段 image，最大 10 MiB，JPEG、PNG 或 WebP，最长边 8192 像素，最多 2000 万像素。服务解码并重编码为 JPEG |
| GET /v1/meetup-images/:name | 只读已绑定且活动未取消的图片，文件位于 media.avatar_dir 下的 meetups 子目录 |
| POST /v1/meetups | 使用 requestId 对同一局主的创建请求去重。pictures 是上传返回的有序文件名数组，首图为封面，最多 9 张 |
| POST /v1/meetups/:id | 局主凭 revision 修改，活动开始或存在有效申请、待付款、已加入成员时禁止修改 |
| GET /v1/meetups/:id/members | 仅局主可读报名人昵称、头像、发起场次、留言和状态 |
| POST /v1/meetups/:id/action | action 取 apply（带 revision、可选 note）、withdraw、approve 或 reject（带字符串 userId）、cancel、favorite 或 unfavorite。收藏与取消收藏按登录身份幂等处理，不改变报名关系 |

所有写请求使用登录会话。活动时间按北京时间传输，格式为 YYYY-MM-DD HH:mm。feeCents 为整数分，capacity 为招募名额，不计局主。收费活动不提供付款确认接口。发布失败产生的未绑定图片暂不公开，未启用定时清理。部署时需要持久化媒体目录。

### 地图选点和距离

活动保存时可传 city、district。使用微信选点时需同时传 city、placeName、latitude、longitude（GCJ-02），编辑清除标记时省略点名及坐标。area 为公开区域，meeting 为私密集合说明。点名和坐标仅在可查看集合信息的详情响应中返回。未选点的活动没有 distanceM。

发现请求在 JSON 正文传入近似位置，不保存用户位置。计算时两端经纬度各取三位小数，球面直线距离取整到百米。客户端拉取各页后做范围筛选和推荐。请避免在生产环境记录请求正文。可用 `node scripts/check-location.cjs` 检查筛选、推荐及拒绝定位行为。

## 消息与私聊

以下接口均要求登录。用户和消息 ID 按字符串传递。

| 接口 | 用途 |
| --- | --- |
| GET /v1/inbox | 获取当前用户的通知、邀请及会话 |
| GET /v1/inbox/unread | 查询未读数 |
| POST /v1/inbox/read | 将截至 through 的活动通知标为已读 |
| POST /v1/meetups/:id/invite | 局主传 userId 和 1 至 120 字的 note，邀请有效报名者 |
| GET /v1/chats/:id | 限会话双方，默认最近 50 条，before 和 after 只能选一个 |
| POST /v1/chats/:id/action | action 支持 accept、reject、send、read、block、report。send 需 clientId 去重，send 和 report 的 text 限 1 至 500 字 |

## 数据库回归测试

数据库回归测试需要独立、已初始化的测试库，库名以 `jushe_test_` 开头。把其连接串通过 `MEETUP_TEST_DSN` 注入，在 portal/identity 运行 `GOWORK=off go test -race -count=1 ./internal/service -run 'Test(Meetup|Chat)DB'`。测试会写入测试用户和活动，不能指向业务库。

## 本地目录与微信图片审核

部署时将 APP_AVATAR_DIR 指向服务可写的持久化目录，例如 /srv/jushe/media。默认路径为 identity 工作目录下的 storage/avatars。头像位于根目录，活动图位于 meetups 子目录，待审图位于 .review。换目录时先复制原头像及 meetups 子目录。只对外代理 Go 接口，禁止将该目录直接映射为静态站点。备份正式目录时排除 .review。多实例需挂载同一文件系统并共用 Redis。

1. 设置 APP_REVIEW_ORIGIN 为微信可以访问的 HTTPS 源站，例如 https://api.example.com，设置 APP_REVIEW_TOKEN 为微信消息推送后台填写的独立随机 Token，重启 identity。两项均为空时新图片上传会返回 image_unavailable。
2. 微信消息推送选择明文模式，配置该源站下的 /v1/review/wechat，支持 GET 验证和 POST JSON/XML。该入口只处理图片审核事件。已用其他事件回调的环境应先合并分发。反向代理允许微信 GET /v1/review/images/ 下的临时链接，关闭该路径缓存和访问日志。
3. 先用测试账号分别提交普通头像和活动图，确认微信返回 trace_id、回调成功、正式图片可访问。接口需要小程序有内容安全权限和有效用户身份。公网访问和微信审核权限应在部署环境验证。

只审核新上传并重新编码后的 JPEG。原有已发布图片继续使用原地址。微信下载凭证有效 35 分钟，待审文件超过 1 小时后每半小时清理一次。请求最多等待审核结果 5 秒，超时后保留原图重试。相同 AppID、用户、场景和文件摘要可以在 35 分钟内复用审核任务。只有 pass 可以保存，review 和 risky 提示换图，错误或无结果时阻止写入。没有人工复核队列。审核记录暂存在 Redis。已有服务使用的订阅消息和头像接口与图片审核共用服务端微信客户端。
