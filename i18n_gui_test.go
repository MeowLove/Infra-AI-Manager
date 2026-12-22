//go:build gui

package main

import (
	"strings"
	"testing"
)

func TestNativeGUIMessagesUseSharedCatalog(t *testing.T) {
	for _, test := range []struct{ locale, source, expected string }{
		{"en", "-data-dir 需要目录", "-data-dir requires a directory"},
		{"zh-Hans", "Default workspace", "默认工作区"},
		{"ru", "Default workspace", "Рабочее пространство по умолчанию"},
		{"en", `未知参数 "-unknown"`, `Unknown argument "-unknown"`},
		{"zh-Hans", `open read-only SQLite database: C:\demo\servers.sqlite`, `以只读方式打开 SQLite 数据库: C:\demo\servers.sqlite`},
		{"ru", "invalid config.json: unexpected EOF", "Недопустимый config.json: unexpected EOF"},
		{"unsupported", "-data-dir 需要目录", "-data-dir requires a directory"},
	} {
		if actual := translateGUIMessage(test.locale, test.source); actual != test.expected {
			t.Errorf("%s: got %q, want %q", test.locale, actual, test.expected)
		}
	}
	_, javascript, _, err := loadWebAssets()
	if err != nil || !strings.HasPrefix(javascript, "\"use strict\";\nconst localeCatalog = ") || !strings.Contains(javascript, `"invalid config.json: {0}"`) {
		t.Fatal("shared catalog is missing from embedded browser assets", err)
	}
}
