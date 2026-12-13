// タグが指すコミットをチェックアウトした状態で、公開前にバージョンを照合する。
package main

import (
	"fmt"
	"os"
	"regexp"

	"github.com/pelletier/go-toml/v2"
)

const manifest = "herdr-plugin.toml"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "使い方: go run ./scripts/check-release vX.Y.Z")
		os.Exit(2)
	}
	tag := os.Args[1]
	if err := checkVersion(tag, manifest); err != nil {
		fmt.Fprintf(os.Stderr, "リリースを中止します（タグ %q、%s）: %v\n", tag, manifest, err)
		os.Exit(1)
	}
	fmt.Printf("タグ %s と %s の version が一致しました\n", tag, manifest)
}

func checkVersion(tag, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var plugin map[string]any
	if err := toml.Unmarshal(data, &plugin); err != nil {
		return fmt.Errorf("TOML を解析できません: %w", err)
	}
	version, ok := plugin["version"].(string)
	if !ok || version == "" {
		return fmt.Errorf("トップレベルの version に文字列を指定してください")
	}
	if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(tag) {
		return fmt.Errorf("タグは vX.Y.Z 形式で指定してください（version = %q）", version)
	}
	if tag != "v"+version {
		return fmt.Errorf("version = %q に対応するタグは %q です", version, "v"+version)
	}
	return nil
}
