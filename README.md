# Antigravity for fnOS

**Antigravity for fnOS** 是专为飞牛私有云（fnOS）打造的 **Google Antigravity CLI (`agy`)** 原生 `.fpk` 工作台应用，集 **Web 图形化对话、内置 Web 终端与 QQ / 微信 / Telegram 远程消息通道**于一体。

## 核心特性

- **Go 单二进制零依赖**：前端 SPA 通过 `go:embed` 内嵌，无需在 NAS 宿主机预装 Node.js / Python，同时支持 `x86`（`amd64`）与 `ARM64`（`arm64`）架构。
- **Web Chat + 内置 Web 终端双引擎**：
  - **Web Chat（ACP 长连接）**：基于官方 `agy acp` JSON-RPC 2.0 协议长连接通信，支持流式 Markdown 渲染、思考过程（Thinking）折叠块、工具调用卡片、Token 统计、文件/图片上传与拖拽、`/` 快捷命令与交互式工具权限审批，全面适配桌面端与移动端。
  - **内置 Web 终端**：基于 `xterm.js` + WebSocket + `creack/pty`，无需 SSH 即可完成首次无头 NAS 的 `agy` OAuth 登录与原生 TUI 交互，支持从 Web Chat 一键切入终端继续当前会话，自动同步全局浅色/深色主题。
- **多端远程控制与远程消息通道**：
  - **官方 Remote Control 常驻托管**：后台直接守护 `agy remote-control serve`，异常自动拉起、随应用自启。
  - **多平台远程消息通道**：纯 Go 原生内置 **QQ 机器人**（扫码/凭据接入、交互审批）、**微信**（iLink 扫码直连、图片/文件加解密收发）与 **Telegram**（`@BotFather` Token 接入、内联按钮一键审批），无需公网域名，历史会话与 Web 端实时互通。
- **飞牛 NAS 专属适配与安全保护**：
  - **分类式设置中心**：按「CLI 与环境 / 远程控制 / 远程通道 / 网络与代理 / 对话与权限 / 访问安全」清晰分区管理。
  - **目录隔离与按需授权**：专用应用用户（`run-as: "package"`，用户 `antigravity-cli`）安全隔离，内置 NAS 存储卷目录选择器，支持主工作区与 `--add-dir` 附加目录。
  - **CLI 版本检测与一键升级**：自动对比当前已安装版本与官方最新版本，支持一键安装与在线升级，所有数据与登录态持久化保存在 `${TRIM_PKGVAR}`。
  - **应用级网络代理与访问安全**：支持独立配置 `HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY` 与连通性测试（不影响宿主机全局网络）；支持独立启动密码保护（`bcrypt` 哈希 + 防爆破限流 + `HttpOnly` Cookie + 一次性 WS Ticket）或无密码直进。

## 目录结构

```text
├── backend/                # Go 1.24 后端（鉴权、代理、agy ACP 管理、Remote Control、QQ/微信/Telegram 通道、PTY WS）
├── frontend/               # React 19 + TypeScript + Vite + Tailwind v4 + xterm.js
├── fpk/                    # fnOS 原生应用包模板（manifest、config/privilege、cmd/main 等）
├── scripts/build.sh        # 一键构建前端、交叉编译 Go 与组装 FPK
└── .github/workflows/      # GitHub Actions 自动构建 CI
```

## 快速开发与运行

### 1. 构建并启动单二进制服务

```bash
# 构建前端并输出到 backend/internal/server/dist
cd frontend && npm install && npm run build

# 编译并启动后端（默认监听 :18765，数据保存在 ./.local-data）
cd ../backend && go run .
```

打开浏览器访问 `http://localhost:18765`，首次进入设置访问密码即可体验。

### 2. 打包 fnOS 原生应用（`.fpk`）

```bash
# 仅构建 x86 (amd64)
bash scripts/build.sh amd64

# 同时构建 x86 (amd64) 与 arm (arm64)
bash scripts/build.sh all
```

如果环境中已安装飞牛官方 `fnpack` CLI，脚本会自动在 `dist/` 下产出 `antigravity-cli-x86.fpk` / `antigravity-cli-arm.fpk`；若未安装 `fnpack`，则会在 `dist/stage-x86`、`dist/stage-arm` 生成完整的待打包目录。

## 在飞牛 fnOS 上使用

1. 在飞牛「应用中心 -> 手动安装」上传生成的 `.fpk` 包。
2. 安装后可在「应用中心 -> Antigravity -> 应用设置」中，为专用用户 `antigravity-cli` 按需勾选需要读写的 NAS 共享文件夹。
3. 打开桌面图标（默认端口 `18765`），设置访问密码。
4. 前往「设置中心」配置网络代理（如需）并点击**一键安装 `agy`**。
5. 切换到「内置 Web 终端」完成首次 `agy` 交互式登录，随后即可在「Web Chat」与「Web 终端」之间无缝切换使用。

## 致谢与参考

- 本项目的远程消息通道（QQ 机器人、微信 iLink 扫码直连、Telegram 机器人）接入协议与交互设计参考了开源项目 [xmanrui/dsh-im](https://github.com/xmanrui/dsh-im)，特此致谢。