# Spec Delta

## Purpose

定义 mise GUI「跟随系统」代理模式在 macOS 与 Windows 上的系统代理读取与解析规则、PAC 自动代理提示、无系统代理时的环境变量回退，以及设置页提示文案在不同平台上的呈现，使 macOS 与 Windows 用户获得一致的系统代理生效体验。

## ADDED Requirements

### Requirement: macOS 系统代理解析
系统 SHALL 在 macOS 上实时读取 `scutil --proxy` 输出，将启用的 HTTP、HTTPS、SOCKS 代理与例外列表转换为 `HTTP_PROXY`、`HTTPS_PROXY`、`ALL_PROXY`、`NO_PROXY` 环境变量，并在仅启用其中一项时镜像到 HTTP/HTTPS 两项。

#### Scenario: macOS 读取系统 HTTP 代理
- **WHEN** 在 macOS 上「跟随系统」模式读取到 `HTTPEnable=1`、`HTTPProxy=127.0.0.1`、`HTTPPort=7897`
- **THEN** 生效代理为 `http://127.0.0.1:7897`，HTTP 与 HTTPS 均使用该代理，并应用于 `mise` 与 `uv` 子进程

### Requirement: Windows 系统代理解析
系统 SHALL 在 Windows 上读取当前用户注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings` 下的 `ProxyEnable`、`ProxyServer`、`ProxyOverride`、`AutoConfigURL`，并在「跟随系统」模式下把启用的代理转换为 `HTTP_PROXY`、`HTTPS_PROXY`、`ALL_PROXY`、`NO_PROXY` 环境变量。

#### Scenario: 单一代理地址
- **WHEN** `ProxyEnable` 为 `1` 且 `ProxyServer` 为 `127.0.0.1:7897`
- **THEN** 生效代理为 `http://127.0.0.1:7897`，HTTP 与 HTTPS 均使用该代理

#### Scenario: 按协议分别配置
- **WHEN** `ProxyEnable` 为 `1` 且 `ProxyServer` 为 `http=127.0.0.1:8080;https=127.0.0.1:8443;socks=127.0.0.1:1080`
- **THEN** `HTTP_PROXY` 为 `http://127.0.0.1:8080`，`HTTPS_PROXY` 为 `http://127.0.0.1:8443`，`ALL_PROXY` 为 `socks5h://127.0.0.1:1080`

#### Scenario: 未启用系统代理
- **WHEN** `ProxyEnable` 为 `0` 或缺失
- **THEN** 不采用 `ProxyServer`，回退到继承的环境变量代理；若环境变量也未设置则为直连

### Requirement: Windows 代理例外列表转换
Windows `ProxyOverride` SHALL 按 `;` 拆分为 `NO_PROXY` 条目，丢弃 `<local>`，把 `*.` 通配前缀规范化为 `.` 前缀，并与默认 `NO_PROXY` 条目合并去重。

#### Scenario: 例外列表含本地与通配符
- **WHEN** `ProxyOverride` 为 `localhost;127.0.0.1;*.example.com;<local>`
- **THEN** `NO_PROXY` 包含 `localhost`、`127.0.0.1`、`.example.com` 与默认条目，且不包含 `<local>`

### Requirement: PAC 自动代理提示
当系统配置了 PAC 自动代理（macOS `ProxyAutoConfigEnable=1`，或 Windows `AutoConfigURL` 非空）时，系统 SHALL 在代理预览中显示 PAC 无法自动转换、建议改用手动模式的警告，且 MUST NOT 阻断其他模式的使用。

#### Scenario: Windows 配置了 PAC URL
- **WHEN** Windows 注册表 `AutoConfigURL` 非空且当前为「跟随系统」模式
- **THEN** 设置页显示 PAC 警告文案，用户仍可切换手动或直连模式

### Requirement: 无系统代理时的回退
当系统代理未启用、不可读或读取失败时，系统 SHALL 回退到继承的 `HTTP_PROXY`、`HTTPS_PROXY`、`ALL_PROXY`、`NO_PROXY` 环境变量；若这些变量也未设置，则解析为直连，并给出与平台一致的说明文本。

#### Scenario: Windows 未检测到任何代理
- **WHEN** Windows 上 `ProxyEnable` 为 `0` 且进程环境中没有代理变量
- **THEN** 解析结果为直连，说明文本不再出现「当前平台暂不读取系统代理」

### Requirement: 设置页代理说明与平台一致
设置页网络代理区域 SHALL NOT 在 Windows 上显示「Windows/Linux 暂不读取系统代理」提示；在 Linux 上 SHALL 继续显示暂不读取系统代理、跟随系统等价于继承环境变量的提示。

#### Scenario: Windows 打开设置页网络代理区域
- **WHEN** 在 Windows 上打开设置页网络代理区域
- **THEN** 不显示「Windows/Linux 暂不读取系统代理」提示

#### Scenario: Linux 打开设置页网络代理区域
- **WHEN** 在 Linux 上打开设置页网络代理区域
- **THEN** 仍显示「暂不读取系统代理，「跟随系统」等价于继承环境变量」的提示
