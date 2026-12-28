package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"misegui/internal/mise"
)

func TestProxyPlatformHint(t *testing.T) {
	if got := proxyPlatformHint("darwin"); got != "" {
		t.Errorf("darwin hint = %q, want empty", got)
	}
	if got := proxyPlatformHint("windows"); got != "" {
		t.Errorf("windows hint = %q, want empty", got)
	}
	wantLinux := "Linux 暂不读取系统代理，「跟随系统」等价于继承环境变量。"
	if got := proxyPlatformHint("linux"); got != wantLinux {
		t.Errorf("linux hint = %q, want %q", got, wantLinux)
	}
}

func TestFileManagerLabels(t *testing.T) {
	if got := revealInFileManagerLabel("darwin"); got != "在 Finder 打开" {
		t.Errorf("darwin open label = %q", got)
	}
	if got := revealInFileManagerLabel("windows"); got != "在资源管理器中打开" {
		t.Errorf("windows open label = %q", got)
	}
	if got := revealInFileManagerLabel("linux"); got != "在文件管理器中打开" {
		t.Errorf("linux open label = %q", got)
	}

	if got := revealInFileManagerShowLabel("darwin"); got != "在 Finder 中显示" {
		t.Errorf("darwin show label = %q", got)
	}
	if got := revealInFileManagerShowLabel("windows"); got != "在资源管理器中显示" {
		t.Errorf("windows show label = %q", got)
	}
	if got := revealInFileManagerShowLabel("linux"); got != "在文件管理器中显示" {
		t.Errorf("linux show label = %q", got)
	}
}

func TestLaunchHint(t *testing.T) {
	if got := launchHint("darwin"); got != "GUI 进程未激活（Finder 启动属正常，终端激活状态以终端为准）" {
		t.Errorf("darwin launch hint = %q", got)
	}
	win := launchHint("windows")
	if win != "GUI 进程未激活（从桌面或开始菜单启动属正常，终端激活状态以终端为准）" {
		t.Errorf("windows launch hint = %q", win)
	}
	if got := launchHint("linux"); got == "" || got == win {
		t.Errorf("linux launch hint = %q", got)
	}
}

func TestShortcutPlatformLabels(t *testing.T) {
	if got := commandModifierLabel("darwin"); got != "Cmd" {
		t.Errorf("darwin modifier label = %q", got)
	}
	if got := commandModifierLabel("windows"); got != "Ctrl" {
		t.Errorf("windows modifier label = %q", got)
	}
	if got := modifierGlyph("darwin"); got != "⌘" {
		t.Errorf("darwin modifier glyph = %q", got)
	}
	if got := modifierGlyph("windows"); got != "Ctrl" {
		t.Errorf("windows modifier glyph = %q", got)
	}
	if got := modifierGlyphWidth("darwin"); got != 18 {
		t.Errorf("darwin glyph width = %d", got)
	}
	if got := modifierGlyphWidth("windows"); got <= 18 {
		t.Errorf("windows glyph width = %d, want wider than darwin", got)
	}
	if got := commandPaletteShortcutLabel("darwin"); got != "⌘ K" {
		t.Errorf("darwin palette shortcut = %q", got)
	}
	if got := commandPaletteShortcutLabel("windows"); got != "Ctrl+K" {
		t.Errorf("windows palette shortcut = %q", got)
	}
}

func TestConfigShortcutHintFollowsPlatform(t *testing.T) {
	st := NewState()
	st.Page.Set(PageConfig)
	st.Configs.Set([]mise.ConfigFile{{Path: filepath.Join(t.TempDir(), "mise.toml")}})
	tt := ui.NewTester(func() { workspaceView(st) }, 860, 528)
	defer tt.Close()
	want := "支持 TOML 语法高亮、多光标编辑与 " + currentCommandModifierLabel() + "+S 快捷保存。"
	if !tt.HasText(want) {
		t.Fatalf("config shortcut hint %q missing, texts: %q", want, tt.Texts())
	}
}
