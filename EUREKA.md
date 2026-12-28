# Eureka 个人下游：进度与维护

本仓库是 `OpenTodoApp/OpenTodo` 的个人下游 fork，用于逐步把 OpenTodo 的 Web/Android 助手界面接入 Eureka。它仍是一个私人服务，不作为独立发行版维护。

## 当前进度（2026-12-28）

当前已经完成 **OpenTodo 侧的 Echo 闭环和个人工程化链路**，尚未接入 Eureka 模型运行时。

```text
Android / Web 原助手 UI（/ask）
  → OpenTodo 登录、账号状态、consent
  → 外部助手后端分支
  → Compose 内网 Echo 服务
  → SSE text + done
  → 原助手 UI 与设备本地历史
```

现阶段能够验证：用户从正式 OpenTodo 发送消息后，请求经过补丁到达独立服务，服务把脱敏后的用户、Thread、消息、客户端和页面上下文作为诊断回复返回。Echo 不调用模型、不读写任务、不挂载业务数据库，也不访问 Eureka、DSH、MCP 或 Mnemon。

### 已完成

- 复用 OpenTodo 原助手 UI、登录、consent、设备本地 Thread 和 Android WebView，没有新增聊天前端或 Android 补丁。
- 前端请求增加稳定 `thread_id` 与客户端诊断 `client`。
- OpenTodo 在原有 `assistantAccess` 后支持外部后端，转发服务端认证用户和原始 turn，不转发用户 Cookie/Token。
- 临时 Echo 服务提供连接器鉴权、请求脱敏和 SSE 回复，无公网或宿主机端口。
- 建立个人 fork、`eureka` 稳定分支、完整本地 Git 开发目录和 `compose.dev.yaml`。
- 一个精简 GitHub Actions 工作流负责定向测试和标签镜像发布；只构建正式服务器需要的 linux/amd64。
- 生产 Compose 已切换到固定 GHCR digest，不再依赖服务器本地源码构建。
- 镜像切换保留同一数据目录、Owner 和既有 Session；没有执行密码或账号重置。

### 首个发布

- 上游基线：`v1.29.0`
- 下游标签：`v1.29.0-eureka.1`
- 发布运行：<https://github.com/LorewalkerAlex/OpenTodo/actions/runs/52296945502>
- 主镜像：`ghcr.io/lorewalkeralex/opentodo:v1.29.0-eureka.1`
- 主镜像 digest：`sha256:6c2070d704abaa6e4d3b1b020b27518c8d270aca983f751dedc10dc8ab04a13d`
- Echo 镜像：`ghcr.io/lorewalkeralex/opentodo-echo:v1.29.0-eureka.1`
- Echo digest：`sha256:190b18172005580f6051069d0cf12b9ae6a9c1746342b607fb9ef1d603b8a1d7`

分支测试和标签测试/镜像发布均已通过。后续只修改本文档不需要重新发布镜像；运行代码变化才需要新下游标签。

## 代码位置

- `web/src/lib/assistant.ts`：`thread_id`、`client` 类型和客户端信息采集。
- `web/src/app/assistant/useAssistantConversation.ts`：把当前 Thread 和客户端信息放入 turn。
- `internal/config/assistant_backend.go`：后端 URL 和连接器凭据文件配置。
- `internal/httpapi/assistant.go`：保留原认证/consent，并在外部模式跳过 OpenTodo 自己的 Provider/Agent Loop。
- `internal/httpapi/assistant_backend.go`：构造内部请求、连接器鉴权和 SSE 转发。
- `cmd/opentodo-echo/`：临时 Echo 服务及其测试。
- `.github/workflows/eureka.yml`：个人下游的定向测试和标签镜像发布。
- `Dockerfile.echo`：临时 Echo 镜像；正式接 Eureka 后随 Echo 一起退出。

## 已验证范围

- Go 配置、Echo 和 Assistant 相关 HTTP 测试通过。
- 前端 20 项定向测试、TypeScript 类型检查、文档检查和生产构建通过。
- 使用隔离临时账号跑通注册、consent、中文/换行/图片/页面上下文、SSE、匿名 401 和脱敏。
- Chromium 实际打开助手页面，桌面 Web 连续两轮保持 Thread，第二轮包含三条历史。
- 390px 移动 WebView 模拟正确上报 Android Shell 版本和 capabilities。
- 正式实例产生成功 Echo turn。
- 生产 GHCR 切换前后 `/srv/persistent/data/opentodo` 挂载与 inode 不变；`setupRequired=false`，只读核对仍有 1 个 Owner 和 4 条 Session 记录。
- 当前两个生产容器 healthy，回环与内部 Caddy 健康检查通过。

移动 WebView 模拟不等于每次发布都做实体 Android 验收；真实设备结果仍按当次用户确认记录。

## 当前限制与技术债

1. 外部后端目前临时强制显示为 `compatible / echo`，以便不配置模型 Key 就能测试。长期应改为明确的 `external` 类型和准确 consent。
2. Echo 回显完整历史，多轮后会膨胀；它只用于诊断，不能作为正式聊天实现。
3. 当前 Echo 立即完成，尚未验证长模型回合所需的逐事件 Flush、取消、超时和中断恢复。
4. 没有真实 usage 时不伪造 token 数据；当前也没有工具状态、Proposal 或 changeset。
5. Web 和 Android 的设备本地 Thread 默认不跨设备同步；跨设备历史是独立需求。
6. 当前 Admin API Token 不等于 MCP 写权限；MCP、agent scope 和写入开关均未配置。
7. 本阶段不是 Eureka 接入验收，不证明自然对话质量或任务操作能力。
8. 本地开发目录是有效的浅 clone，当前分支与远端一致；补全历史时曾遇到代理传输长时间无进展，因此上游 merge 前再按需补齐，不在日常开发中重复拉取全历史。

## 下一阶段顺序

1. 把 Echo 专用设置收敛为通用 `external` 后端，保留现有认证和测试。
2. 用独立 Eureka 适配服务替换 Echo，先完成纯文本、稳定 DSH 原生 Session、取消和错误闭环。
3. 在 `deep-eureka` 增加 OpenTodo Source/Preset/Binding；OpenTodo fork 不保存 Eureka Prompt 或业务逻辑。
4. 增加 OpenTodo Skill 和只读 MCP，再按 Owner/用户/agent token 三重授权开放写入。
5. 确有需求时再实现 Proposal/Apply 或跨设备历史；同一动作不能同时由 MCP 和浏览器重复写入。
6. Eureka 正式替换 Echo 时，从发布工作流和生产 Compose 一并移除 Echo 镜像。

## 本地开发

固定目录：`/srv/apps/opentodo/src`，属主 `eureka:eureka`。

- `origin`：`https://github.com/LorewalkerAlex/OpenTodo`
- `upstream`：`https://github.com/OpenTodoApp/OpenTodo`
- `main` 保留上游默认分支历史。
- `eureka` 是下游默认稳定分支。
- 日常功能使用短生命周期分支，验证后合入 `eureka`；不在共享分支 rebase 或强推。
- 上游 merge 前若 `git rev-parse --is-shallow-repository` 为 `true`，先通过可用网络执行 `git fetch --unshallow origin`；普通提交和推送不要求重复补全。
- 凭据、数据库、Session、附件和本地构建产物不进入 Git。

本地构建使用部署目录的开发覆盖：

```sh
cd /srv/apps/opentodo
sudo env HTTP_PROXY=http://192.168.1.120:5780 HTTPS_PROXY=http://192.168.1.120:5780 \
  docker compose -f compose.yaml -f compose.dev.yaml build
sudo docker compose -f compose.yaml -f compose.dev.yaml up -d
```

恢复正式 digest 镜像：

```sh
sudo docker compose -f compose.yaml up -d
```

开发镜像只使用 `local:dev` 等本地标签。生产永远使用经过测试的下游标签或 digest，不使用 `latest`。

## 发布

1. 在 `eureka` 提交并推送运行代码，确认 `Eureka downstream` 测试通过。
2. 新建 `vX.Y.Z-eureka.N` 标签；`X.Y.Z` 是上游基线，下游修订号在上游升级后从 1 重新开始。
3. 推送标签，由同一个工作流运行测试并构建两个 amd64 镜像。
4. 拉取镜像、记录 digest，更新生产 Compose 后执行 `pull` 和 `up -d`。
5. 验证健康、账号状态和真实助手闭环，保留上一版 digest 供回退。

不移动已有标签，不自动更新生产，不用旧数据库快照覆盖升级后的新数据。

## 上游同步

只跟随上游稳定标签，不自动跟随上游 `main`：

```sh
cd /srv/apps/opentodo/src
git fetch upstream --tags
git switch -c sync/upstream-vX.Y.Z
# merge 上游稳定标签，处理冲突并运行定向测试
```

审核上游 auth、assistant、Web、sync 和 Docker 变化后，再合入 `eureka` 并按新基线发布。上游工作流保留在源码中，但在个人 fork 默认禁用，避免夜间任务和无关发布；需要时单独恢复。

## 数据与运行文档

- 正式部署说明：`/srv/apps/opentodo/docs/README.md`
- 权威运行事实：`/srv/apps/opentodo/docs/service.yaml`
- 生产数据：`/srv/persistent/data/opentodo`
- 凭据：`/srv/persistent/secrets/opentodo/`，不得提交、输出或写入助手回复
- Eureka 正式架构仍由 `deep-eureka/docs/architecture.md` 维护；实际接 Eureka 时同步更新该文档。
