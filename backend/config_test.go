package backend

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func requireNoConfigTempFiles(t *testing.T, dir string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".*.tmp-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary config files were left behind: %v", matches)
	}
}

func TestWriteConfigFileAtomicRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("old contents"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig("test")
	server := &ServerConfig{
		ID:       uuid.New(),
		Nickname: "Before",
		Default:  true,
		ServerConnection: ServerConnection{
			Hostname: "https://music.example.com",
			Username: "test-user",
		},
	}
	cfg.Servers = []*ServerConfig{server}
	if err := cfg.WriteConfigFile(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("existing file mode changed to %#o", got)
	}
	loaded, err := ReadConfigFile(path, "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Servers) != 1 || loaded.Servers[0].ID != server.ID || loaded.Servers[0].Nickname != "Before" {
		t.Fatalf("server was not preserved by atomic write: %+v", loaded.Servers)
	}
	requireNoConfigTempFiles(t, dir)

	server.Nickname = "After"
	if err := cfg.WriteConfigFile(path); err != nil {
		t.Fatal(err)
	}
	loaded, err = ReadConfigFile(path, "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Servers) != 1 || loaded.Servers[0].Nickname != "After" {
		t.Fatalf("second atomic write did not preserve the server list: %+v", loaded.Servers)
	}
	requireNoConfigTempFiles(t, dir)

	newPath := filepath.Join(dir, "new.toml")
	if err := cfg.WriteConfigFile(newPath); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(newPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Fatalf("new file mode = %#o, want 0644", got)
	}
	requireNoConfigTempFiles(t, dir)
}

func TestWriteConfigFileErrorPreservesOriginal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	original := []byte("original contents\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)

	cfg := DefaultConfig("test")
	if err := cfg.WriteConfigFile(path); err == nil {
		t.Fatal("expected temporary-file creation to fail in a read-only directory")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("original file changed after failed write: %q", got)
	}
	requireNoConfigTempFiles(t, dir)
}

func TestWriteConfigFileReturnsRenameError(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig("test")
	if err := cfg.WriteConfigFile(target); err == nil {
		t.Fatal("expected renaming over a directory to fail")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("rename error replaced the original target")
	}
	requireNoConfigTempFiles(t, dir)
}

func TestWriteConfigFileReturnsLockError(t *testing.T) {
	writeLock.Lock()
	defer writeLock.Unlock()
	path := filepath.Join(t.TempDir(), "config.toml")
	cfg := DefaultConfig("test")
	if err := cfg.WriteConfigFile(path); !errors.Is(err, ErrConfigWriteInProgress) {
		t.Fatalf("error = %v, want ErrConfigWriteInProgress", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("locked write created a config file: %v", err)
	}
}

func TestSaveConfigFileUpdatesSnapshotOnlyAfterSuccess(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig("test")
	server := &ServerConfig{ID: uuid.New(), Nickname: "Before"}
	cfg.Servers = []*ServerConfig{server}
	app := &App{Config: cfg, configDir: dir}
	if err := app.SaveConfigFile(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&app.lastWrittenCfg, app.Config) {
		t.Fatal("successful save did not update lastWrittenCfg")
	}

	server.Nickname = "After"
	if got := app.lastWrittenCfg.Servers[0].Nickname; got != "Before" {
		t.Fatalf("snapshot shares server pointers with the live config: nickname = %q", got)
	}
	app.configDir = filepath.Join(dir, "missing", "nested")
	if err := app.SaveConfigFile(); err == nil {
		t.Fatal("expected save to return the write error")
	}
	if got := app.lastWrittenCfg.Servers[0].Nickname; got != "Before" {
		t.Fatalf("failed save changed lastWrittenCfg to %q", got)
	}
}
