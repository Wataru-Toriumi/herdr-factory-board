package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckVersion(t *testing.T) {
	for _, tc := range []struct{ name, tag, content, want string }{
		{"一致", "v12.3.45", `version = '12.3.45' # プラグイン
min_herdr_version = "0.7.0"
[[actions]]
version = "別の設定"`, ""},
		{"不一致", "v1.2.3", `version = "1.2.4"`, "v1.2.4"},
		{"欠落", "v1.2.3", `min_herdr_version = "1.2.3"
[build]
version = "1.2.3"`, "トップレベル"},
		{"値が空", "v1.2.3", `version = ""`, "トップレベル"},
		{"不正な型", "v1.2.3", `version = 123`, "文字列"},
		{"構文エラー", "v1.2.3", `version = "`, "TOML"},
		{"タグの形式", "v1.2", `version = "1.2"`, "vX.Y.Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), manifest)
			if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			err := checkVersion(tc.tag, path)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期待する診断 %q、実際の結果 %v", tc.want, err)
			}
		})
	}
}

func TestMissingManifest(t *testing.T) {
	if err := checkVersion("v1.0.0", filepath.Join(t.TempDir(), manifest)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
