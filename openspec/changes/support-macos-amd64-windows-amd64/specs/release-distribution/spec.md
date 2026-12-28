# Spec Delta

## Purpose

定义 mise GUI 的受支持构建目标、发布产物命名与内容、由版本 tag 触发的自动构建与草稿 Release 上传流程，以及 README 中面向用户的下载、构建与发布说明，使 macOS arm64、macOS amd64 与 Windows amd64 用户都能获得可安装的预编译包。

## ADDED Requirements

### Requirement: 受支持的构建目标与产物
构建系统 SHALL 通过 `mygo build -platform <targets>` 为 `darwin/arm64`、`darwin/amd64` 与 `windows/amd64` 生成可发布的原生安装产物，且构建使用 `CGO_ENABLED=0`。macOS 目标 SHALL 产出 `.dmg` 磁盘镜像，Windows 目标 SHALL 产出 NSIS 安装包 `mise-gui-setup-<version>-amd64.exe`。

#### Scenario: 构建 macOS 两种架构
- **WHEN** 在 macOS 上执行 `mygo build -platform darwin/arm64,darwin/amd64`
- **THEN** 生成 `build/darwin-arm64/mise-gui-<version>-arm64.dmg` 与 `build/darwin-amd64/mise-gui-<version>-amd64.dmg`

#### Scenario: 构建 Windows amd64 安装包
- **WHEN** 在已安装 NSIS（`makensis`）的 macOS/Linux 或 Windows 上执行 `mygo build -platform windows/amd64`
- **THEN** 生成 `build/windows-amd64/mise GUI.exe` 及安装包 `build/windows-amd64/mise-gui-setup-<version>-amd64.exe`

#### Scenario: 缺少 NSIS 时的提示
- **WHEN** 在非 Windows 机器上构建 `windows/amd64` 但未安装 NSIS
- **THEN** 构建输出明确提示安装 NSIS 或使用 `-skip-installer`，不生成安装包

### Requirement: 产物命名与版本一致
发布产物 SHALL 使用 `mygo.json` 中的 `slug`（`mise-gui`）、`version` 与目标架构后缀命名；macOS 磁盘镜像名 SHALL 为 `mise-gui-<version>-<arch>.dmg`，Windows 安装包名 SHALL 为 `mise-gui-setup-<version>-amd64.exe`。

#### Scenario: 产物名与 mygo.json 版本一致
- **WHEN** `mygo.json` 中 `version` 为 `1.2.0`
- **THEN** 产物名为 `mise-gui-1.2.0-arm64.dmg`、`mise-gui-1.2.0-amd64.dmg` 与 `mise-gui-setup-1.2.0-amd64.exe`

### Requirement: Tag 触发的自动发布工作流
仓库 SHALL 提供 `.github/workflows/release.yml`，在推送匹配 `v*` 的 tag 时触发，具备 `contents: write` 权限，先创建或复用该 tag 的草稿 Release，再由各平台任务构建并上传产物到同一草稿 Release。

#### Scenario: 推送版本 tag 触发草稿发布
- **WHEN** 推送匹配 `v*` 的 tag（例如 `v1.2.0`）
- **THEN** 工作流创建或复用 `v1.2.0` 的 draft Release，macOS 任务上传 `mise-gui-1.2.0-arm64.dmg` 与 `mise-gui-1.2.0-amd64.dmg`，Windows 任务上传 `mise-gui-setup-1.2.0-amd64.exe`

#### Scenario: 重跑工作流不产生重复 Release
- **WHEN** 同一 tag 的工作流被重新运行
- **THEN** 复用已有草稿 Release，并以覆盖方式替换同名资产

### Requirement: 发布前校验版本一致性
发布工作流 SHALL 在创建草稿 Release 与构建之前校验 tag 名等于 `v` 加上 `mygo.json` 中的 `version`；不一致时 MUST 失败退出，不创建 Release、不上传任何产物。

#### Scenario: tag 与配置版本不一致
- **WHEN** 推送 tag `v1.3.0` 而 `mygo.json` 中 `version` 为 `1.2.0`
- **THEN** 工作流在校验步骤失败，不创建草稿 Release，也不构建或上传产物

### Requirement: 发布前在目标平台运行测试
发布工作流 SHALL 在 macOS 与 Windows runner 上执行 `go test ./...`，并仅在所有测试通过后上传该平台产物；测试失败 MUST 使对应任务失败并阻止该平台产物上传。

#### Scenario: Windows 测试失败阻止上传
- **WHEN** Windows runner 上 `go test ./...` 失败
- **THEN** Windows 任务失败且不上传 `mise-gui-setup-<version>-amd64.exe`

#### Scenario: macOS 与 Windows 测试通过后上传
- **WHEN** macOS 与 Windows runner 上 `go test ./...` 均通过
- **THEN** 各任务继续构建并将对应产物上传到草稿 Release

### Requirement: 发布文档说明平台与安装方式
`README.md` 与 `README.en.md` SHALL 说明 macOS arm64、macOS amd64 与 Windows amd64 的下载安装方式、未签名相关的隔离/SmartScreen 提示、构建与发布命令（含 NSIS 依赖与 tag 触发发布流程）以及平台支持状态；文档 MUST NOT 再声称 Windows 没有预编译包。

#### Scenario: 用户查看下载说明
- **WHEN** 用户阅读 README 的下载安装章节
- **THEN** 可找到 `mise-gui-<version>-arm64.dmg`、`mise-gui-<version>-amd64.dmg`、`mise-gui-setup-<version>-amd64.exe` 的下载与安装说明，以及 Homebrew cask 当前仅提供 arm64 的提示

#### Scenario: 用户查看构建与发布说明
- **WHEN** 用户阅读 README 的运行与打包章节
- **THEN** 可找到 `mygo build -platform darwin/arm64,darwin/amd64,windows/amd64` 示例、非 Windows 机器构建 Windows 安装包需安装 NSIS 的说明，以及推送 `v*` tag 触发自动发布工作流的说明
