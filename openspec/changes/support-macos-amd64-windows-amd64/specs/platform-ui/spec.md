# Spec Delta

## Purpose

定义 mise GUI 界面文案与快捷键提示在 macOS 与 Windows 上的平台适配规则，避免 Windows 用户看到仅适用于 macOS 的「Finder」「⌘」等表述，同时保持 macOS 现有文案与行为不变。

## ADDED Requirements

### Requirement: 文件管理器与系统入口文案按平台显示
界面中涉及 macOS 文件管理器与启动方式的文案 SHALL 按运行平台显示：macOS 使用「在 Finder 打开」「在 Finder 中显示」及 Finder 启动提示，Windows 使用「在资源管理器中打开」「在资源管理器中显示」及从桌面或开始菜单启动的等价提示。

#### Scenario: macOS 显示 Finder 文案
- **WHEN** 在 macOS 上打开 Python 环境页菜单、工具菜单或健康检查页
- **THEN** 菜单项显示「在 Finder 打开」「在 Finder 中显示」，健康检查页显示「Finder 启动属正常」提示

#### Scenario: Windows 显示资源管理器文案
- **WHEN** 在 Windows 上打开 Python 环境页菜单、工具菜单或健康检查页
- **THEN** 菜单项显示「在资源管理器中打开」「在资源管理器中显示」，健康检查页不出现「Finder」字样

### Requirement: 快捷键提示按平台渲染
侧边栏提示、按钮文字、搜索框占位符与工具提示中的快捷键 SHALL 通过 MyGo 的快捷键格式化能力（`ui.ShortcutText(ui.Cmd, ...)`）或等价平台判断渲染：macOS 显示 `⌘` 符号，Windows/Linux 显示 `Ctrl+` 形式，MUST NOT 在非 macOS 平台硬编码 `⌘`。

#### Scenario: macOS 快捷键提示
- **WHEN** 在 macOS 上查看侧边栏提示、配置页保存按钮与搜索框占位符
- **THEN** 显示 `⌘K`、`⌘S`、`⌘F` 等 macOS 符号形式

#### Scenario: Windows 快捷键提示
- **WHEN** 在 Windows 上查看侧边栏提示、配置页保存按钮与搜索框占位符
- **THEN** 显示 `Ctrl+K`、`Ctrl+S`、`Ctrl+F` 等 Windows 形式，界面不出现 `⌘` 字符

### Requirement: macOS 现有文案与快捷键保持不变
macOS 上现有可见文案与快捷键提示 SHALL 与本变更前保持一致，既有针对「Finder」「⌘」文案的 UI 测试 MUST 继续通过。

#### Scenario: macOS 回归校验
- **WHEN** 在 macOS 上运行现有 UI 测试
- **THEN** 所有针对「Finder」与「⌘」文案的断言保持通过
