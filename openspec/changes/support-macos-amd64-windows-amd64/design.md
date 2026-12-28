# Design

## Context

- 项目是纯 Go + MyGo Native UI（`github.com/egoist/mygo v1.0.0-beta.13`，`CGO_ENABLED=0`），`mygo.json` 定义 `name: mise GUI`、`slug: mise-gui`、`version: 1.1.0`、`out: build`。
- 当前没有 `.github/workflows/`，Release 靠手工上传，只有 `mise-gui-<version>-arm64.dmg`；`guaqun/homebrew-tap` 的 cask 依赖外部仓库且 `depends_on arch: :arm64`。
- MyGo `mygo build -platform ...` 原生支持 `darwin/arm64`、`darwin/amd64`、`windows/amd64`：macOS 产出 `<slug>-<version>-<arch>.dmg`；Windows 产出 `mise GUI.exe` 与 NSIS 安装包 `<slug>-setup-<version>-<arch>.exe`（Windows 上缺少 NSIS 会自动下载，其他系统需已安装 `makensis`，否则提示并跳过安装包，可用 `-skip-installer`）。`mygo.json` 未配置 `updates`，因此 `-upload` 不可用，也不会生成更新清单/`install.ps1`。
- 代理模块 `internal/proxy` 中 `ReadSystemProxy()` 仅在 darwin 调用 `scutil --proxy`，`resolveForOS(cfg, sys, inheritedEnv, goos)` 已按 goos 参数区分行为，便于表驱动测试；Windows 目前落入「继承环境变量」分支。
- UI 层存在硬编码 `⌘` 与 `Finder` 文案；MyGo 提供 `ui.ShortcutText(ui.Cmd, key)`（macOS 输出 `⌘S`/`⌘,` 等符号，Windows/Linux 输出 `Ctrl+S` 等），且 `ui.Cmd` 在 macOS 映射 Command、其他平台映射 Ctrl。

## Goals / Non-Goals

**Goals:**

- 用 MyGo 原生命令产出 `darwin/arm64`、`darwin/amd64`、`windows/amd64` 三个目标的可发布产物，并在 tag 推送时自动构建、测试、上传到草稿 Release。
- 在 Windows 上实现「跟随系统」代理读取（注册表），解析逻辑与平台 I/O 分离，可在任意平台单测。
- 让 Windows 下的界面文案与快捷键提示符合平台习惯，同时保持 macOS 现有文案与快捷键提示不变。

**Non-Goals:**

- 代码签名与公证（Apple Developer ID / Windows 代码签名证书）——产物仍为未签名。
- MyGo 自动更新清单、增量更新与 `-upload` 流程（需要 `updates` 配置与签名密钥）。
- Linux 预编译包。
- 修改外部仓库 `guaqun/homebrew-tap` 的 cask 架构限制（README 说明 Intel Mac 手动下载 dmg）。
- Windows arm64、macOS universal 构建。
- Windows 上 winget/scoop 安装的 mise 升级方式识别（保持现状，未知安装方式仍提示手动升级）。

## Decisions

### 1. 构建打包直接使用 `mygo build -platform`

- **选择**：发布命令为 `mygo build -platform darwin/arm64,darwin/amd64`（macOS runner）与 `mygo build -platform windows/amd64`（Windows runner），不加 `-upload`，由工作流用 `gh release upload --clobber` 上传产物。
- **理由**：`mygo build` 负责 app bundle、图标、`.dmg`、NSIS 安装包、资源复制与 Windows 资源嵌入；自己拼 `go build` 无法产出这些安装产物。
- **备选**：自写 `GOOS/GOARCH go build` + `hdiutil`/`makensis` 脚本——被否决，重复实现且易与 MyGo 配置漂移。

### 2. GitHub Actions 发布工作流

- **触发**：`on.push.tags: ["v*"]`，`permissions.contents: write`，`fail-fast: false`。
- **`draft-release` 任务（ubuntu-latest）**：checkout 后先校验 `test "$GITHUB_REF_NAME" = "v$(jq -r .version mygo.json)"`，再在 draft 不存在时用 `gh release create "$GITHUB_REF_NAME" --draft --verify-tag --title "$GITHUB_REF_NAME" --generate-notes` 创建。
- **构建矩阵**：
  - macOS（`macos-latest`）：checkout → `actions/setup-go`（`go-version-file: go.mod`）→ 按 go.mod 锁定版本安装 MyGo CLI（`MYGO_VERSION=$(go list -m -f '{{.Version}}' github.com/egoist/mygo)`，`go install github.com/egoist/mygo/cmd/mygo@$MYGO_VERSION`）→ `go test ./...` → `mygo build -platform darwin/arm64,darwin/amd64` → 上传 `build/darwin-arm64/mise-gui-*-arm64.dmg` 与 `build/darwin-amd64/mise-gui-*-amd64.dmg`。
  - Windows（`windows-latest`）：相同准备步骤 → `go test ./...` → `mygo build -platform windows/amd64`（缺少 NSIS 时由 MyGo 自动下载）→ 上传 `build/windows-amd64/mise-gui-setup-*-amd64.exe`。
- **理由**：在 Windows runner 上原生运行 `go test ./...`，才能覆盖 `windows` 构建标签与平台路径逻辑；同时避免 Ubuntu 上额外维护 `apt-get install nsis` 步骤。`--clobber` 让同一 tag 重跑幂等。版本校验放在创建 draft 之前，防止错误 tag 产出资产。
- **备选**：Ubuntu runner 安装 NSIS 交叉构建 Windows（更便宜）——被否决，无法在 Windows 上跑测试；使用 `mygo build -upload`——被否决，需要 `updates` 配置与签名密钥，超出本次范围。

### 3. Windows 系统代理读取

- **拆分**：新增仅 Windows 编译的 `internal/proxy/system_windows.go`（`//go:build windows`），用 `golang.org/x/sys/windows/registry` 读取 `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings` 的 `ProxyEnable`（DWORD）、`ProxyServer`、`ProxyOverride`、`AutoConfigURL`（SZ），调用平台无关的纯函数 `parseWindowsProxy(...)` 生成 `SystemProxy`。
- **解析规则**：
  - `AutoConfigURL` 非空即 `PACEnable=true`、`PACURL=值`，与 `ProxyEnable` 无关。
  - `ProxyEnable == 0` 时忽略 `ProxyServer`。
  - `ProxyServer` 含 `=` 时按 `;` 拆分 `scheme=host:port`，识别 `http`、`https`、`socks`/`socks5`（大小写不敏感），忽略未知或非法条目；不含 `=` 时视为 `host:port` 同时用于 HTTP 与 HTTPS。
  - `ProxyOverride` 按 `;` 拆分、去空白、丢弃 `<local>`（大小写不敏感）、`*.example.com` 归一化为 `.example.com` 放入 `Exceptions`；`resolveForOS` 已负责与 `DefaultNoProxy` 合并去重。
  - HTTP/HTTPS 镜像逻辑复用 `resolveForOS` 现有实现。
- **`resolveForOS` 调整**：把系统代理生效条件从 `goos == "darwin"` 扩展为 `darwin || windows`；Windows 无代理时的描述改为通用「直连（未检测到系统或环境变量代理）」，仅 Linux 保留「当前平台暂不读取系统代理」。
- **设置页**：提示条件从 `runtime.GOOS != "darwin"` 改为仅 Linux 显示，文案改为「Linux 暂不读取系统代理，「跟随系统」等价于继承环境变量。」。
- **依赖**：`golang.org/x/sys v0.50.0` 由 indirect 提升为直接依赖，仅 Windows 文件引用 `windows/registry`，不影响其他平台编译。
- **理由**：纯解析函数放平台无关文件，可在 macOS/Windows CI 上表驱动单测；注册表读取薄封装难以单测但不含业务规则。Windows 未启用系统代理时仍走既有环境变量回退，行为向后兼容。

### 4. 平台文案与快捷键提示

- 新增 `internal/app/platform_text.go`：提供接收 `goos string` 的纯函数（`revealInFileManagerLabel(goos)`、`revealInFileManagerShowLabel(goos)`、`launchHint(goos)`），以及基于 `runtime.GOOS` 的便捷包装；darwin 保持现有 Finder 文案，windows 使用资源管理器/桌面或开始菜单文案，其他平台使用通用「文件管理器」文案。
- 快捷键提示统一改为 `ui.ShortcutText(ui.Cmd, key)` 拼接（如 `"保存 (" + ui.ShortcutText(ui.Cmd, ui.KeyS) + ")"`），macOS 输出与现状一致的 `⌘S`/`⌘,`，Windows 输出 `Ctrl+S`/`Ctrl+,`；侧边栏提示、搜索占位符、刷新/保存按钮、健康检查页与 Python 页菜单同步替换。
- 替换范围：`app.go`（侧边栏图标与 tooltip、刷新 tooltip、命令面板标题中的快捷键若为硬编码）、`config_view.go`、`tools_view.go`、`python_view.go`、`doctor_view.go`。
- **理由**：不引入新的 i18n 体系，用最小 helper + MyGo 自带格式化实现平台差异，macOS 输出不变由现有测试保护。

### 5. 文档更新

- `README.md` 与 `README.en.md` 同步更新：下载安装分为 macOS（arm64/amd64，注明 Homebrew cask 当前仅 arm64）、Windows amd64（安装包名、未签名 SmartScreen 提示、需本机已安装 mise）；平台支持表更新；运行与打包章节加入多平台命令、NSIS 说明与 tag 触发发布说明；代理说明改为 Windows 已读取系统代理（Linux 仍不读取）；快捷键说明保留 Windows 下 `Cmd` 对应 `Ctrl`。

### 6. 测试策略

- 单元测试：`internal/proxy` 新增 `parseWindowsProxy` 表驱动测试（单一地址、按协议映射、`ProxyEnable=0`、例外列表含 `<local>` 与通配符、PAC URL）与 `resolveForOS(..., "windows")` 场景；`internal/app` 新增平台文案 helper 测试（darwin/windows 输出）。
- 既有测试：macOS 上现有断言（含 `Finder` 文案）保持不变；涉及快捷键文案的 UI 测试按 `ui.ShortcutText(ui.Cmd, ...)` 计算期望值，在 macOS 与 Windows CI 上都能通过。
- 构建验证：本机（macOS amd64）执行 `go test ./...`、`GOOS=windows GOARCH=amd64 go build ./...`（或 `go vet`）与 `mygo build -platform darwin/amd64` 验证 dmg 产出；Windows 产物由 CI windows-latest 构建并运行测试。

## Risks / Trade-offs

- [Windows 代理软件写注册表的格式不统一（单一 `host:port`、按协议 `http=...;https=...;socks=...`、无 scheme 的 SOCKS）] → 解析器分别覆盖单一地址与按协议映射，未知/非法条目忽略并回退；表驱动测试固化常见格式。
- [本机为 macOS，Windows 运行时未实机验证] → CI 在 windows-latest 运行 `go test ./...` 并构建安装包；发布前按任务清单在 Windows 实机/虚拟机冒烟（启动、系统代理读取、菜单文案、快捷键）。
- [产物未签名，Windows SmartScreen / macOS Gatekeeper 拦截] → README 保留 macOS 去隔离属性命令，新增 Windows SmartScreen「更多信息 → 仍要运行」说明；签名/公证列为非目标。
- [CI 中 MyGo 自动下载 NSIS 依赖网络] → 失败时在 Windows 任务中改用 `choco install nsis` 显式安装，或临时 `-skip-installer` 仅验证构建（但发布仍需安装包）。
- [tag 与 `mygo.json` 版本不一致导致错版发布] → `draft-release` 任务在创建 draft 前强制校验，不一致直接失败。
- [替换硬编码 `⌘` 后 macOS 文案回归] → `ui.ShortcutText(ui.Cmd, key)` 在 macOS 输出与现状一致，现有 UI 测试断言保护；新增 helper 测试覆盖 Windows 文案。
- [Homebrew cask 仍限制 arm64，Intel Mac 用户 `brew install` 失败] → README 明确 Intel Mac 下载 `mise-gui-*-amd64.dmg`；cask 更新留待外部 tap 仓库单独处理。

## Migration Plan

- 无数据迁移：不改动 `state.json`、`mise.toml` 等持久化格式。
- 上线步骤：合并改动 → 更新 `mygo.json` 版本并提交 → 推送 `v*` tag → 等待工作流生成草稿 Release 并检查 3 个产物（macOS arm64/amd64 dmg、Windows amd64 安装包）→ 人工发布。
- 回滚：移除 `.github/workflows/release.yml` 即停用自动发布；代码改动可通过回退提交恢复，不影响已有发布产物与用户数据。
