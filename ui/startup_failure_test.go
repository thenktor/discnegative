package ui

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/thenktor/discnegative/backend"
)

func TestRateLimitOpensExistingServerWithoutWritingConfig(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusServiceUnavailable} {
		t.Run(fmt.Sprintf("HTTP %d", status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				fmt.Fprint(w, `{"subsonic-response":{"status":"failed","version":"1.15.0","error":{"code":0,"message":"rate limited"}}}`)
			}))
			t.Cleanup(server.Close)

			conf := &backend.ServerConfig{
				ID:       uuid.New(),
				Nickname: "Test server",
				Default:  true,
				ServerConnection: backend.ServerConnection{
					Hostname: server.URL,
					Username: "test-user",
				},
			}
			config := backend.DefaultConfig("test")
			config.Servers = []*backend.ServerConfig{conf}
			manager := backend.NewServerManager("discnegative", "test", config, false)
			app := &backend.App{Config: config, ServerManager: manager}
			m := &Model{
				App:           app,
				tr:            newTranslator("en"),
				connecting:    mygoUI.NewSignal(false),
				errorText:     mygoUI.NewSignal(""),
				status:        mygoUI.NewSignal(""),
				loginOpen:     mygoUI.NewSignal(false),
				loginServerID: mygoUI.NewSignal(""),
				loginNickname: mygoUI.NewSignal(""),
				loginURL:      mygoUI.NewSignal(""),
				loginAltURL:   mygoUI.NewSignal(""),
				loginUsername: mygoUI.NewSignal(""),
				loginPassword: mygoUI.NewSignal(""),
				loginLegacy:   mygoUI.NewSignal(false),
				loginInsecure: mygoUI.NewSignal(false),
				servers:       mygoUI.NewSignalFunc(config.Servers, nil),
			}
			configPath := filepath.Join(t.TempDir(), "config.toml")
			if err := config.WriteConfigFile(configPath); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}

			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.connect(conf, "test-password")
			}, 400, 300)
			deadline := time.Now().Add(5 * time.Second)
			for m.connecting.Peek() || !m.loginOpen.Peek() {
				if time.Now().After(deadline) {
					t.Fatal("timed out waiting for connection failure")
				}
				time.Sleep(10 * time.Millisecond)
				tt.Frame()
			}

			if !m.loginOpen.Peek() {
				t.Fatal("server dialog did not open after connection failure")
			}
			if m.errorText.Peek() == "" {
				t.Fatal("connection error was not displayed")
			}
			if m.loginServerID.Peek() != conf.ID.String() {
				t.Fatalf("dialog server ID = %q, want existing server %q", m.loginServerID.Peek(), conf.ID)
			}
			if m.loginNickname.Peek() != conf.Nickname || m.loginURL.Peek() != conf.Hostname || m.loginUsername.Peek() != conf.Username {
				t.Fatal("connection failure did not populate the existing server fields")
			}
			if m.loginPassword.Peek() != "test-password" {
				t.Fatal("connection failure discarded the attempted password")
			}
			after, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("config changed after connection failure")
			}

			// Clearing the required fields must be rejected by validation and
			// must not append an empty server or overwrite the config.
			m.loginURL.Set("")
			m.loginUsername.Set("")
			m.submitLogin()
			if len(config.Servers) != 1 {
				t.Fatalf("empty submit changed server count to %d", len(config.Servers))
			}
			final, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, final) {
				t.Fatal("empty submit changed the config file")
			}
		})
	}
}
