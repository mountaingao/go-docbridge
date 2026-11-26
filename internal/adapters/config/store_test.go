package config

import (
	"os"
	"path/filepath"
	"testing"

	"docbridge/internal/ports"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	store := NewStoreAt(path)

	if got := store.Load(); got != (ports.Settings{}) {
		t.Fatalf("文件不存在时应返回零值，实际: %+v", got)
	}

	want := ports.Settings{LastOutputDir: `C:\docs`, LastAssetDir: `C:\img`, LastInputDir: `C:\in`}
	if err := store.Save(want); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	reloaded := NewStoreAt(path).Load()
	if reloaded != want {
		t.Fatalf("读取结果不一致: %+v", reloaded)
	}
}

func TestStoreIgnoresCorruptedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := NewStoreAt(path).Load(); got != (ports.Settings{}) {
		t.Fatalf("损坏的配置应回退为零值，实际: %+v", got)
	}
}

func TestStoreOverwritesAtomically(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := NewStoreAt(path)

	if err := store.Save(ports.Settings{LastOutputDir: "a"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(ports.Settings{LastOutputDir: "b"}); err != nil {
		t.Fatal(err)
	}

	if got := store.Load().LastOutputDir; got != "b" {
		t.Fatalf("应保留最后一次写入，实际: %q", got)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("临时文件应已被重命名清理")
	}
}
