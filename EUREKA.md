# Eureka 个人下游：进度与维护

本仓库是 `OpenTodoApp/OpenTodo` 的个人下游 fork，用于把 OpenTodo 的原助手界面接入 Deep Eureka。它仍是一个私人服务，不作为独立发行版维护。

## 当前进度（2026-12-29）

当前已经完成 **OpenTodo 普通文字消息与 Deep Eureka 的真实闭环**，临时 Echo 已退出。最终部署只构建和运行一个 DIY OpenTodo 主镜像，不包含 connector 或第二个 OpenTodo 镜像。

```text
Android / Web 原助手 UI（/ask）
  → OpenTodo 登录、账号状态、consent、turn 校验
  → Deep Eureka OpenTodo Source（Docker 私网）
  → 500ms 短防抖 → Trigger → Binding → DSH Native Session / Run
  → opentodo_reply Action
  → SSE status + text + done / error
  → 原助手 UI 与设备本地 Thread
```

### 当前发布

- 标签：`v1.29.0-eureka.3`
- 工作流：<https://github.com/LorewalkerAlex/OpenTodo/actions/runs/52437423218>（测试与单主镜像发布均通过）
- 主镜像：`ghcr.io/lorewalkeralex/opentodo:v1.29.0-eureka.3`
- 生产 digest：`sha256:88c2845467e8dd77be7b0404a34d39e1ca6719c7224f75e160b17d9f99698884`

### 当前行为

- 复用 OpenTodo 原助手 UI、登录、consent、设备本地 Thread 和 Android WebView，没有新增聊天前端、Android 补丁或服务端 Chatlog。
- 每次普通发送生成独立 `turn_id`，与既有 `thread_id` 一起交给 Source；重复 `(binding_id, turn_id)` 不创建第二个 Run。
- 每个 Thread 对应独立 Binding 和 DSH Native Session。续轮只向模型提交最新用户文字，不重复回放前端附带历史。
- OpenTodo IndexedDB 是用户可见 Chatlog，沿用原生单设备、50 Thread、30 天保留策略，不同步、不进入备份；DSH Native Session 是模型上下文事实源。Source Fact 只用于去重、Trigger 和审计。
- Deep Eureka `eureka-opentodo` Preset 只有 `opentodo_reply`，不接 MCP、任务读写、Skill、Mnemon、Schedule、订阅或网页工具。
- Source 校验独立连接器凭据和配置的 Owner 用户白名单，仅在 Docker 私网网关监听；UFW 只允许 OpenTodo 子网，没有公网入口。
- 编辑/重新生成对 Native Session 的重写、跨设备 Chatlog、图片、语音、changeset 和 UI/文案优化均不在本阶段。

## 代码位置

### OpenTodo 下游

- `web/src/lib/assistant.ts`：`thread_id`、`turn_id`、客户端信息和 SSE client。
- `web/src/app/assistant/useAssistantConversation.ts`：每次普通发送生成 `turn_id`，继续保存设备本地 Thread。
- `internal/config/assistant_backend.go`：后端 URL 和连接器凭据文件配置。
- `internal/httpapi/assistant.go`：保留原认证/consent，并在外部模式跳过 OpenTodo 自己的 Provider/Agent Loop；外发前执行 turn 校验。
- `internal/httpapi/assistant_backend.go`：构造内部请求、连接器鉴权和 SSE 转发，允许完整模型回合。
- `.github/workflows/eureka.yml`：个人下游的定向测试和单主镜像发布。
- `openspec/changes/eureka-assistant-backend/`：本阶段行为契约与验收任务。

### Deep Eureka

- `plugin/opentodo-source.js`：私有 HTTP 入口、用户白名单、turn 去重、Thread/Binding、SSE 和 Action。
- `plugin/opentodo-preset.js`、`plugin/prompts/opentodo.md`：最小文字对话能力，仅 `opentodo_reply`。
- `plugin/source.js`、`plugin/source-store.js`：复用 Trigger、Native Session、Run Coordinator 和 Action 审计。
- `plugin/test/opentodo.test.js`：短防抖、去重、Thread 隔离、SSE 和 Preset 范围测试。

## 已验证范围

- Deep Eureka OpenTodo 定向测试及受影响的 QQ、微信、Trigger 回归通过，插件语法检查通过。
- OpenTodo 前端定向测试、TypeScript 类型检查、生产构建、Go 配置与 Assistant HTTP 测试通过。
- 真实 Source HTTP 回合返回 `status + text + done`。
- 通过正式 OpenTodo API 连续两轮使用同一 Native Session，第二轮正确读取第一轮上下文；重复 `turn_id` 返回 409，未产生第三个 Run。
- 业务库核对同一 Binding 的 Native Session 不变，两个 Run 各有一条成功 Action。
- 单主镜像容器 healthy，Source 和 OpenTodo 健康检查通过，QQ 等其他 Source 保持运行。

临时 Chromium 的 CDP 验证环境异常，本轮不把浏览器内 IndexedDB 回读列为已验收；本地 Thread 的原生能力由现有类型、存储测试和生产构建覆盖。实体 Android 的新版本会话仍按当次用户确认记录。

## 本地开发

固定目录：`/srv/apps/opentodo/src`，属主 `eureka:eureka`。

- `origin`：`https://github.com/LorewalkerAlex/OpenTodo`
- `upstream`：`https://github.com/OpenTodoApp/OpenTodo`
- `main` 保留上游默认分支历史。
- `eureka` 是下游默认稳定分支。
- 日常功能使用短生命周期分支，验证后合入 `eureka`；不在共享分支 rebase 或强推。
- 上游 merge 前若 `git rev-parse --is-shallow-repository` 为 `true`，先通过可用网络执行 `git fetch --unshallow origin`；普通提交和推送不要求重复补全。
- 凭据、数据库、Session、附件和本地构建产物不进入 Git。

本地构建使用部署目录的开发覆盖，只生成 `local/opentodo:dev` 一个镜像：

```sh
cd /srv/apps/opentodo
sudo env HTTP_PROXY=http://192.168.1.120:5780 HTTPS_PROXY=http://192.168.1.120:5780 \
  docker compose -f compose.yaml -f compose.dev.yaml build
sudo docker compose -f compose.yaml -f compose.dev.yaml up -d --remove-orphans
```

恢复正式 digest 镜像：

```sh
sudo docker compose -f compose.yaml up -d
```

生产永远使用经过测试的下游标签或 digest，不使用 `latest`。

## 发布

1. 在 `eureka` 提交并推送运行代码，确认 `Eureka downstream` 测试通过。
2. 新建 `vX.Y.Z-eureka.N` 标签；`X.Y.Z` 是上游基线，下游修订号在上游升级后从 1 重新开始。
3. 推送标签，由同一个工作流运行测试并构建一个 amd64 主镜像。
4. 拉取镜像、记录 digest，更新生产 Compose 后执行 `pull` 和 `up -d`。
5. 验证健康、账号状态和真实连续对话，保留上一版 digest 供回退。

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
- 连接器凭据：`/srv/persistent/secrets/opentodo/eureka_token`，不得提交、输出或写入助手回复
- Deep Eureka 正式架构：`deep-eureka/docs/architecture.md`
