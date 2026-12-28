# Tasks

## 1. Windows 系统代理读取

- [x] 1.1 在 `internal/proxy` 新增平台无关的 `parseWindowsProxy(proxyEnable bool, proxyServer, proxyOverride, autoConfigURL string) SystemProxy` 解析函数（支持单一 `host:port`、按协议 `http=;https=;socks=` 映射、`ProxyEnable=0` 忽略 `ProxyServer`、`ProxyOverride` 拆分并丢弃 `<local>`/归一化 `*.` 前缀、`AutoConfigURL` 置 PAC 标记），并扩展 `resolveForOS` 使 `windows` 与 `darwin` 一样使用系统代理解析、无代理时使用通用直连描述（仅 Linux 保留「当前平台暂不读取系统代理」）；在 `internal/proxy/proxy_test.go` 添加表驱动测试覆盖上述场景；验证：`go test ./internal/proxy` 全部通过。
- [x] 1.2 新增 `internal/proxy/system_windows.go`（`//go:build windows`），用 `golang.org/x/sys/windows/registry` 读取 `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings` 的 `ProxyEnable`、`ProxyServer`、`ProxyOverride`、`AutoConfigURL` 并接入 `ReadSystemProxy()`，运行 `go mod tidy` 将 `golang.org/x/sys` 提升为直接依赖；验证：`GOOS=windows GOARCH=amd64 go build ./...` 编译通过，且 `go test ./internal/proxy` 在非 Windows 平台继续通过。
- [x] 1.3 新增 `proxyPlatformHint(goos string) string` 辅助函数（darwin/windows 返回空，Linux 返回「Linux 暂不读取系统代理，「跟随系统」等价于继承环境变量。」）并在 `internal/app/settings_view.go` 使用它替换 `runtime.GOOS != "darwin"` 的硬编码提示；为 `proxyPlatformHint` 添加 darwin/windows/linux 单测；验证：`go test ./internal/app` 通过且 Windows 下不再渲染该提示。

## 2. 平台文案与快捷键适配

- [x] 2.1 在 `internal/app/platform_text.go` 增加文件管理器与启动提示文案 helper（darwin：Finder 文案；windows：资源管理器/桌面或开始菜单文案；其他：通用文件管理器文案），替换 `python_view.go` 的「在 Finder 打开」、`tools_view.go` 的「在 Finder 中显示」、`doctor_view.go` 的 Finder 启动提示，并添加 helper 单测（含 darwin 与 windows 用例）；验证：`go test ./internal/app` 通过，macOS 现有针对 Finder 文案的断言保持不变。
- [x] 2.2 将 `app.go`、`config_view.go`、`tools_view.go`、`python_view.go` 中硬编码 `⌘` 的快捷键提示（侧边栏图标与 tooltip、刷新 tooltip、保存按钮与提示、搜索占位符等）替换为 `ui.ShortcutText(ui.Cmd, key)` 拼接，并调整/新增 UI 测试以按当前平台计算期望快捷键文案；验证：`go test ./internal/app` 通过，macOS 上渲染结果与改动前一致（现有断言通过），Windows 上无 `⌘` 字样。

## 3. 自动发布工作流与多平台打包

- [x] 3.1 新增 `.github/workflows/release.yml`：`push.tags: ["v*"]` 触发、`permissions.contents: write`、`fail-fast: false`；`draft-release` 任务（ubuntu-latest）先校验 `test "$GITHUB_REF_NAME" = "v$(jq -r .version mygo.json)"` 再创建/复用草稿 Release；macOS 任务（macos-latest）与 Windows 任务（windows-latest）分别通过 `actions/setup-go`（`go-version-file: go.mod`）与按 `go list -m -f '{{.Version}}' github.com/egoist/mygo` 锁定版本安装 MyGo CLI，运行 `go test ./...` 后执行 `mygo build -platform darwin/arm64,darwin/amd64` / `mygo build -platform windows/amd64`，并用 `gh release upload --clobber` 上传 dmg 与安装包；验证：用 Python `yaml.safe_load` 解析工作流文件成功，且检查矩阵/步骤覆盖三个构建目标与版本校验、测试、上传顺序。
- [x] 3.2 在本机（macOS amd64）验证打包命令：安装/运行与 go.mod 一致的 MyGo CLI，执行 `mygo build -platform darwin/arm64,darwin/amd64`，确认生成 `build/darwin-arm64/mise-gui-<version>-arm64.dmg` 与 `build/darwin-amd64/mise-gui-<version>-amd64.dmg`，并尝试挂载/检查 dmg 与运行 `build/darwin-amd64/mise GUI.app` 冒烟；验证：两个 dmg 文件存在且 `hdiutil verify`/挂载检查通过（若本机缺少 Go 1.27.4 或网络受限，记录具体阻塞并改由 CI 验证）。

## 4. 文档更新

- [x] 4.1 更新 `README.md` 与 `README.en.md`：下载安装章节覆盖 macOS arm64/amd64（注明 Homebrew cask 当前仅 arm64）与 Windows amd64 安装包（未签名 SmartScreen 提示、需已安装 mise），平台支持表更新，运行与打包章节补充 `mygo build -platform darwin/arm64,darwin/amd64,windows/amd64` 示例、非 Windows 机器构建安装包需 NSIS 的说明、推送 `v*` tag 触发草稿 Release 的发布流程，代理章节说明 Windows 已读取系统代理（Linux 仍不读取），快捷键章节说明 Windows 显示 `Ctrl`；验证：两版 README 内容一致且 `grep -n "Windows" README.md README.en.md` 确认不存在「Windows 暂无预编译包」类表述。
- [x] 4.2 在 Windows 实机或虚拟机上按冒烟清单验证安装包与运行时行为（安装/卸载、启动、设置页代理预览读取系统代理、工具/配置/环境/健康检查/Python 页文案与 Ctrl 快捷键、通知与单实例），并在 PR 或文档中记录结果；验证：清单逐项记录通过/未通过，若当前无 Windows 环境则明确记录为待实机验证项。

## 5. 集成验证

- [x] 5.1 在 macOS 本机执行 `go test ./...`、`go vet ./...` 与 `GOOS=windows GOARCH=amd64 go build ./...`；验证：三条命令全部通过，无 Windows 目标编译错误。
- [x] 5.2 运行 `openspec validate support-macos-amd64-windows-amd64`（或 `openspec status --change support-macos-amd64-windows-amd64`）核对所有 spec 场景均已有实现与测试覆盖；验证：校验通过且逐条 spec 场景可对应到测试或冒烟记录。
