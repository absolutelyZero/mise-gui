package proxy

import (
	"slices"
	"strings"
	"testing"
)

func TestParseScutilProxy(t *testing.T) {
	// 1. Separate HTTP + HTTPS + ExceptionsList
	scutilHTTP := `<dictionary> {
  ExceptionsList : <array> {
    0 : 127.0.0.1
    1 : localhost
    2 : *.local
  }
  HTTPEnable : 1
  HTTPPort : 7897
  HTTPProxy : 127.0.0.1
  HTTPSEnable : 1
  HTTPSPort : 7898
  HTTPSProxy : 127.0.0.1
  SOCKSEnable : 0
}`
	sp := ParseScutilProxy(scutilHTTP)
	if !sp.HTTPEnable || sp.HTTPProxy != "127.0.0.1" || sp.HTTPPort != 7897 {
		t.Errorf("HTTP = %+v", sp)
	}
	if !sp.HTTPSEnable || sp.HTTPSProxy != "127.0.0.1" || sp.HTTPSPort != 7898 {
		t.Errorf("HTTPS = %+v", sp)
	}
	if !slices.Equal(sp.Exceptions, []string{"127.0.0.1", "localhost", "*.local"}) {
		t.Errorf("Exceptions = %v", sp.Exceptions)
	}

	// 2. SOCKS only
	scutilSOCKS := `<dictionary> {
  HTTPEnable : 0
  HTTPSEnable : 0
  SOCKSEnable : 1
  SOCKSProxy : 127.0.0.1
  SOCKSPort : 7891
}`
	spSocks := ParseScutilProxy(scutilSOCKS)
	if !spSocks.SOCKSEnable || spSocks.SOCKSProxy != "127.0.0.1" || spSocks.SOCKSPort != 7891 {
		t.Errorf("SOCKS = %+v", spSocks)
	}

	// 3. PAC enabled
	scutilPAC := `<dictionary> {
  ProxyAutoConfigEnable : 1
  ProxyAutoConfigURLString : http://127.0.0.1:7890/pac
}`
	spPAC := ParseScutilProxy(scutilPAC)
	if !spPAC.PACEnable || spPAC.PACURL != "http://127.0.0.1:7890/pac" {
		t.Errorf("PAC = %+v", spPAC)
	}

	// 4. All disabled
	spNone := ParseScutilProxy("<dictionary> {\n  HTTPEnable : 0\n  HTTPSEnable : 0\n}\n")
	if spNone.HTTPEnable || spNone.HTTPSEnable || spNone.SOCKSEnable || spNone.PACEnable {
		t.Errorf("expected all disabled: %+v", spNone)
	}
}

func TestResolveThreeModes(t *testing.T) {
	inherited := []string{"HTTP_PROXY=http://env-proxy:8080", "HTTPS_PROXY=http://env-proxy:8080"}
	sys := SystemProxy{
		HTTPEnable:  true,
		HTTPProxy:   "127.0.0.1",
		HTTPPort:    7897,
		HTTPSEnable: true,
		HTTPSProxy:  "127.0.0.1",
		HTTPSPort:   7898,
		Exceptions:  []string{"localhost", "127.0.0.1"},
	}

	// Manual mode overrides both system and inherited
	rManual := resolveForOS(Config{Mode: ModeManual, ManualURL: "http://user:secret@127.0.0.1:9000", NoProxy: "localhost"}, sys, inherited, "darwin")
	if rManual.HTTPProxy != "http://user:secret@127.0.0.1:9000" || rManual.HTTPSProxy != "http://user:secret@127.0.0.1:9000" {
		t.Errorf("manual = %+v", rManual)
	}
	if strings.Contains(rManual.SourceDesc, "secret") || !strings.Contains(rManual.SourceDesc, "user:***@") {
		t.Errorf("manual SourceDesc leaked password: %q", rManual.SourceDesc)
	}
	if !slices.Contains(rManual.EnvPairs, "http_proxy=http://user:secret@127.0.0.1:9000") || !slices.Contains(rManual.EnvPairs, "HTTP_PROXY=http://user:secret@127.0.0.1:9000") {
		t.Errorf("expected both upper and lower case env pairs: %v", rManual.EnvPairs)
	}

	// System mode on darwin keeps HTTP and HTTPS separate and merges ExceptionsList with DefaultNoProxy
	rSys := resolveForOS(Config{Mode: ModeSystem}, sys, inherited, "darwin")
	if rSys.HTTPProxy != "http://127.0.0.1:7897" || rSys.HTTPSProxy != "http://127.0.0.1:7898" {
		t.Errorf("system separate HTTP/HTTPS = %+v", rSys)
	}
	if !strings.Contains(rSys.NoProxy, "127.0.0.1") || !strings.Contains(rSys.NoProxy, "::1") || !strings.Contains(rSys.NoProxy, ".local") {
		t.Errorf("expected ExceptionsList merged with defaults, got NoProxy=%q", rSys.NoProxy)
	}

	// System mode with HTTP only fills HTTPS too
	rHTTPOnly := resolveForOS(Config{Mode: ModeSystem}, SystemProxy{HTTPEnable: true, HTTPProxy: "127.0.0.1", HTTPPort: 7897}, nil, "darwin")
	if rHTTPOnly.HTTPProxy != "http://127.0.0.1:7897" || rHTTPOnly.HTTPSProxy != "http://127.0.0.1:7897" {
		t.Errorf("HTTP-only system proxy should mirror to HTTPS: %+v", rHTTPOnly)
	}

	// System mode with PAC warns and falls back to inherited env
	rPAC := resolveForOS(Config{Mode: ModeSystem}, SystemProxy{PACEnable: true}, inherited, "darwin")
	if rPAC.PACWarning == "" || rPAC.HTTPProxy != "http://env-proxy:8080" {
		t.Errorf("PAC fallback = %+v", rPAC)
	}

	// Direct mode strips all proxies
	rDirect := resolveForOS(Config{Mode: ModeDirect}, sys, inherited, "darwin")
	if len(rDirect.EnvPairs) != 0 || rDirect.HTTPProxy != "" {
		t.Errorf("direct should have no proxy pairs: %+v", rDirect)
	}
	applied := ApplyToEnv(append([]string{"HOME=/Users/demo"}, inherited...), Config{Mode: ModeDirect})
	for _, kv := range applied {
		if strings.Contains(strings.ToUpper(kv), "PROXY") {
			t.Errorf("direct ApplyToEnv did not strip proxy var: %q", kv)
		}
	}
}

func TestParseWindowsProxy(t *testing.T) {
	tests := []struct {
		name         string
		proxyEnable  bool
		proxyServer  string
		override     string
		autoConfig   string
		wantHTTP     string
		wantHTTPPort int
		wantHTTPS    string
		wantHTTPSPrt int
		wantSOCKS    string
		wantSOCKSPrt int
		wantPAC      bool
		wantPACURL   string
		wantExcept   []string
	}{
		{
			name:         "single host:port applies to HTTP and HTTPS",
			proxyEnable:  true,
			proxyServer:  "127.0.0.1:7897",
			wantHTTP:     "127.0.0.1",
			wantHTTPPort: 7897,
			wantHTTPS:    "127.0.0.1",
			wantHTTPSPrt: 7897,
		},
		{
			name:         "per-scheme mapping",
			proxyEnable:  true,
			proxyServer:  "http=127.0.0.1:8080;https=127.0.0.1:8443;socks=127.0.0.1:1080",
			wantHTTP:     "127.0.0.1",
			wantHTTPPort: 8080,
			wantHTTPS:    "127.0.0.1",
			wantHTTPSPrt: 8443,
			wantSOCKS:    "127.0.0.1",
			wantSOCKSPrt: 1080,
		},
		{
			name:         "case-insensitive schemes and unknown schemes ignored",
			proxyEnable:  true,
			proxyServer:  " HTTP = 127.0.0.1:8080 ; SOCKS5 = 127.0.0.1:1080 ; ftp=127.0.0.1:21 ; https=bad ",
			wantHTTP:     "127.0.0.1",
			wantHTTPPort: 8080,
			wantSOCKS:    "127.0.0.1",
			wantSOCKSPrt: 1080,
		},
		{
			name:        "disabled ignores proxy server",
			proxyEnable: false,
			proxyServer: "127.0.0.1:7897",
		},
		{
			name:         "override drops local and normalizes wildcard",
			proxyEnable:  true,
			proxyServer:  "127.0.0.1:7897",
			override:     "localhost;127.0.0.1;*.example.com;<local>; ;*.LOCAL",
			wantHTTP:     "127.0.0.1",
			wantHTTPPort: 7897,
			wantHTTPS:    "127.0.0.1",
			wantHTTPSPrt: 7897,
			wantExcept:   []string{"localhost", "127.0.0.1", ".example.com", ".LOCAL"},
		},
		{
			name:        "PAC URL detected even when proxy disabled",
			proxyEnable: false,
			autoConfig:  "http://127.0.0.1:7890/pac",
			wantPAC:     true,
			wantPACURL:  "http://127.0.0.1:7890/pac",
		},
		{
			name:        "malformed proxy server ignored",
			proxyEnable: true,
			proxyServer: "127.0.0.1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sp := parseWindowsProxy(tc.proxyEnable, tc.proxyServer, tc.override, tc.autoConfig)
			if sp.HTTPProxy != tc.wantHTTP || sp.HTTPPort != tc.wantHTTPPort || sp.HTTPEnable != (tc.wantHTTP != "") {
				t.Errorf("HTTP = (%v, %q, %d), want (%v, %q, %d)", sp.HTTPEnable, sp.HTTPProxy, sp.HTTPPort, tc.wantHTTP != "", tc.wantHTTP, tc.wantHTTPPort)
			}
			if sp.HTTPSProxy != tc.wantHTTPS || sp.HTTPSPort != tc.wantHTTPSPrt || sp.HTTPSEnable != (tc.wantHTTPS != "") {
				t.Errorf("HTTPS = (%v, %q, %d), want (%v, %q, %d)", sp.HTTPSEnable, sp.HTTPSProxy, sp.HTTPSPort, tc.wantHTTPS != "", tc.wantHTTPS, tc.wantHTTPSPrt)
			}
			if sp.SOCKSProxy != tc.wantSOCKS || sp.SOCKSPort != tc.wantSOCKSPrt || sp.SOCKSEnable != (tc.wantSOCKS != "") {
				t.Errorf("SOCKS = (%v, %q, %d), want (%v, %q, %d)", sp.SOCKSEnable, sp.SOCKSProxy, sp.SOCKSPort, tc.wantSOCKS != "", tc.wantSOCKS, tc.wantSOCKSPrt)
			}
			if sp.PACEnable != tc.wantPAC || sp.PACURL != tc.wantPACURL {
				t.Errorf("PAC = (%v, %q), want (%v, %q)", sp.PACEnable, sp.PACURL, tc.wantPAC, tc.wantPACURL)
			}
			if !slices.Equal(sp.Exceptions, tc.wantExcept) {
				t.Errorf("Exceptions = %v, want %v", sp.Exceptions, tc.wantExcept)
			}
		})
	}
}

func TestResolveWindowsSystemProxy(t *testing.T) {
	inherited := []string{"HTTP_PROXY=http://env-proxy:8080", "HTTPS_PROXY=http://env-proxy:8080"}

	// Single proxy plus bypass list on Windows.
	sys := parseWindowsProxy(true, "127.0.0.1:7897", "localhost;127.0.0.1;*.example.com;<local>", "")
	r := resolveForOS(Config{Mode: ModeSystem}, sys, nil, "windows")
	if r.HTTPProxy != "http://127.0.0.1:7897" || r.HTTPSProxy != "http://127.0.0.1:7897" {
		t.Errorf("windows single proxy = %+v", r)
	}
	for _, want := range []string{"localhost", "127.0.0.1", ".example.com", "::1", ".local"} {
		if !slices.Contains(strings.Split(r.NoProxy, ","), want) {
			t.Errorf("NoProxy %q missing %q", r.NoProxy, want)
		}
	}
	if strings.Contains(r.NoProxy, "<local>") {
		t.Errorf("NoProxy should not contain <local>: %q", r.NoProxy)
	}
	if !slices.Contains(r.EnvPairs, "HTTP_PROXY=http://127.0.0.1:7897") || !slices.Contains(r.EnvPairs, "HTTPS_PROXY=http://127.0.0.1:7897") {
		t.Errorf("EnvPairs = %v", r.EnvPairs)
	}

	// Per-scheme mapping on Windows.
	sysPerScheme := parseWindowsProxy(true, "http=127.0.0.1:8080;https=127.0.0.1:8443;socks=127.0.0.1:1080", "", "")
	rPerScheme := resolveForOS(Config{Mode: ModeSystem}, sysPerScheme, nil, "windows")
	if rPerScheme.HTTPProxy != "http://127.0.0.1:8080" || rPerScheme.HTTPSProxy != "http://127.0.0.1:8443" || rPerScheme.AllProxy != "socks5h://127.0.0.1:1080" {
		t.Errorf("windows per-scheme = %+v", rPerScheme)
	}
	if !slices.Contains(rPerScheme.EnvPairs, "ALL_PROXY=socks5h://127.0.0.1:1080") {
		t.Errorf("EnvPairs missing ALL_PROXY: %v", rPerScheme.EnvPairs)
	}

	// Disabled system proxy falls back to inherited env.
	sysDisabled := parseWindowsProxy(false, "127.0.0.1:7897", "", "")
	rEnv := resolveForOS(Config{Mode: ModeSystem}, sysDisabled, inherited, "windows")
	if rEnv.HTTPProxy != "http://env-proxy:8080" || rEnv.HTTPSProxy != "http://env-proxy:8080" {
		t.Errorf("windows disabled should fall back to env: %+v", rEnv)
	}

	// Disabled with no env is direct with the generic description.
	rDirect := resolveForOS(Config{Mode: ModeSystem}, sysDisabled, nil, "windows")
	if rDirect.SourceDesc != "直连（未检测到系统或环境变量代理）" || strings.Contains(rDirect.SourceDesc, "暂不读取系统代理") {
		t.Errorf("windows direct desc = %q", rDirect.SourceDesc)
	}

	// PAC URL warns and falls back to env.
	sysPAC := parseWindowsProxy(false, "", "", "http://127.0.0.1:7890/pac")
	rPAC := resolveForOS(Config{Mode: ModeSystem}, sysPAC, inherited, "windows")
	if rPAC.PACWarning == "" || rPAC.HTTPProxy != "http://env-proxy:8080" {
		t.Errorf("windows PAC fallback = %+v", rPAC)
	}

	// Linux keeps the platform-specific direct description.
	rLinux := resolveForOS(Config{Mode: ModeSystem}, SystemProxy{}, nil, "linux")
	if !strings.Contains(rLinux.SourceDesc, "当前平台暂不读取系统代理") {
		t.Errorf("linux direct desc = %q", rLinux.SourceDesc)
	}
}

func TestRedactAndValidateManualURL(t *testing.T) {
	if got := Redact("http://alice:s3cr3t@127.0.0.1:7897"); got != "http://alice:***@127.0.0.1:7897" {
		t.Errorf("Redact = %q", got)
	}
	if got := Redact("http://127.0.0.1:7897"); got != "http://127.0.0.1:7897" {
		t.Errorf("Redact(no auth) = %q", got)
	}

	for _, ok := range []string{"http://127.0.0.1:7897", "https://proxy.example.com:8443", "socks5://127.0.0.1:1080", "socks5h://u:p@127.0.0.1:1080"} {
		if err := ValidateManualURL(ok); err != nil {
			t.Errorf("ValidateManualURL(%q) unexpected err: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "127.0.0.1:7897", "ftp://127.0.0.1:21", "http://127.0.0.1:99999", "http://:7897"} {
		if err := ValidateManualURL(bad); err == nil {
			t.Errorf("ValidateManualURL(%q) expected error, got nil", bad)
		}
	}
}
