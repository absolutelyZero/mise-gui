package app

import "runtime"

// proxyPlatformHint returns the settings hint about system proxy support for goos.
// macOS and Windows read the system proxy, so only other platforms (Linux) show a hint.
func proxyPlatformHint(goos string) string {
	switch goos {
	case "darwin", "windows":
		return ""
	default:
		return "Linux 暂不读取系统代理，「跟随系统」等价于继承环境变量。"
	}
}

// revealInFileManagerLabel is the menu label for opening a path in the platform's file manager.
func revealInFileManagerLabel(goos string) string {
	switch goos {
	case "darwin":
		return "在 Finder 打开"
	case "windows":
		return "在资源管理器中打开"
	default:
		return "在文件管理器中打开"
	}
}

// revealInFileManagerShowLabel is the menu label for revealing a path in the platform's file manager.
func revealInFileManagerShowLabel(goos string) string {
	switch goos {
	case "darwin":
		return "在 Finder 中显示"
	case "windows":
		return "在资源管理器中显示"
	default:
		return "在文件管理器中显示"
	}
}

// launchHint explains an inactive GUI process on the doctor page for goos.
func launchHint(goos string) string {
	switch goos {
	case "darwin":
		return "GUI 进程未激活（Finder 启动属正常，终端激活状态以终端为准）"
	case "windows":
		return "GUI 进程未激活（从桌面或开始菜单启动属正常，终端激活状态以终端为准）"
	default:
		return "GUI 进程未激活（从应用菜单启动属正常，终端激活状态以终端为准）"
	}
}

// commandModifierLabel returns the human-readable name of the platform's command modifier key.
func commandModifierLabel(goos string) string {
	if goos == "darwin" {
		return "Cmd"
	}
	return "Ctrl"
}

// modifierGlyph returns the short glyph or name used for the command modifier in the sidebar.
func modifierGlyph(goos string) string {
	if goos == "darwin" {
		return "⌘"
	}
	return "Ctrl"
}

// modifierGlyphWidth returns the sidebar width needed to fit the modifier glyph or name.
func modifierGlyphWidth(goos string) int {
	if goos == "darwin" {
		return 18
	}
	return 28
}

// commandPaletteShortcutLabel returns the shortcut label shown on the command palette button.
func commandPaletteShortcutLabel(goos string) string {
	if goos == "darwin" {
		return "⌘ K"
	}
	return "Ctrl+K"
}

func currentProxyPlatformHint() string      { return proxyPlatformHint(runtime.GOOS) }
func fileManagerOpenLabel() string          { return revealInFileManagerLabel(runtime.GOOS) }
func fileManagerShowLabel() string          { return revealInFileManagerShowLabel(runtime.GOOS) }
func currentLaunchHint() string             { return launchHint(runtime.GOOS) }
func currentCommandModifierLabel() string   { return commandModifierLabel(runtime.GOOS) }
func currentModifierGlyph() string          { return modifierGlyph(runtime.GOOS) }
func currentModifierGlyphWidth() int        { return modifierGlyphWidth(runtime.GOOS) }
func currentCommandPaletteShortcut() string { return commandPaletteShortcutLabel(runtime.GOOS) }
