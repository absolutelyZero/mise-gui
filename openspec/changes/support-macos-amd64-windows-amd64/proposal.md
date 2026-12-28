# Proposal

## Why

mise GUI 目前只在 Releases 提供 macOS arm64 的 `.dmg`，Intel Mac（macOS amd64）用户与 Windows amd64 用户没有可直接安装的预编译包；README 也写明 Windows 未提供预编译包且未实机测试。项目是零 cgo 的纯 Go + MyGo Native UI 应用，MyGo 已支持 `mygo build -platform darwin/amd64,windows/amd64` 交叉编译与打包，补齐这两个目标的构建发布产物与 Windows 运行时体验的成本低、收益明确。

## What Changes

- **多平台构建与发布产物**：正式支持 `darwin/arm64`、`darwin/amd64`、`windows/amd64` 三个构建目标；新增 `.github/workflows/release.yml`，推送 `v*` tag 时校验 `mygo.json` 版本与 tag 一致，创建 draft GitHub Release，并分别构建上传：
  - macOS：`mise-gui-<version>-arm64.dmg`、`mise-gui-<version>-amd64.dmg`
  - Windows：`mise-gui-setup-<version>-amd64.exe` 安装包
- **Windows 系统代理**：「跟随系统」代理模式在 Windows 上从注册表（`HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`）读取 `ProxyEnable`、`ProxyServer`、`ProxyOverride`、`AutoConfigURL`，解析为现有 `SystemProxy` 并生成 HTTP/HTTPS/SOCKS 与 `NO_PROXY` 环境变量；PAC 配置给出与 macOS 一致的提示；无系统代理时继续回退到继承的环境变量。设置页不再显示「Windows 暂不读取系统代理」。
- **平台文案与快捷键适配**：Windows 下将「在 Finder 打开 / 在 Finder 中显示」等文案改为资源管理器表述；快捷键提示改用 MyGo 的 `ui.ShortcutText(ui.Cmd, ...)` 或平台判断，Windows 显示 `Ctrl+…`，不再硬编码 `⌘`；macOS 文案保持不变。
- **文档更新**：`README.md` 与 `README.en.md` 更新下载安装（macOS arm64/amd64、Windows amd64 安装包与未签名 SmartScreen 说明、Homebrew cask 当前仅 arm64 的说明）、平台支持状态表、构建与发布命令（含非 Windows 机器构建安装包需安装 NSIS）、Windows 系统代理与快捷键说明。
- **测试覆盖**：新增 Windows 代理字符串解析与 `resolveForOS` 的 `windows` 用例、平台文案/快捷键辅助函数单测；CI 在 macOS 与 Windows runner 上运行 `go test ./...` 并交叉编译校验 `darwin/amd64`、`windows/amd64`。

## Capabilities

### New Capabilities

- `release-distribution`: 多平台构建目标、产物命名与内容、tag 触发的 GitHub Actions 发布流程与文档要求。
- `system-proxy`: 「跟随系统」代理解析（macOS `scutil` 与 Windows 注册表）、PAC 提示、环境变量回退与跨平台生效行为。
- `platform-ui`: 平台适配的界面文案与快捷键显示（macOS 与 Windows）。

### Modified Capabilities

（无，项目此前没有已归档的 spec）

## Impact

- **代码**：`internal/proxy`（新增 Windows 注册表读取与解析函数、`resolveForOS` 支持 `windows`）、`internal/app`（`settings_view.go`、`tools_view.go`、`python_view.go`、`config_view.go`、`doctor_view.go`、`app.go` 等文案与快捷键提示）、新增平台文案辅助文件；`main.go` 无需修改。
- **依赖**：`golang.org/x/sys` 从 indirect 变为直接依赖（使用 `windows/registry`），仅在 Windows 构建标签文件中引用。
- **新增文件**：`.github/workflows/release.yml`、Windows 平台代理实现文件、平台文案辅助文件及对应测试。
- **文档**：`README.md`、`README.en.md`。
- **发布产物**：GitHub Release 将新增 `mise-gui-<version>-amd64.dmg` 与 `mise-gui-setup-<version>-amd64.exe`；`guaqun/homebrew-tap` cask 的 arm64 限制属于外部仓库，不在本次改动范围（README 中说明）。
- **不影响**：Linux 仍不提供预编译包；macOS arm64 现有行为与产物命名不变。
