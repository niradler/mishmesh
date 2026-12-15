package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateTunnelSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.yml")
	body := `token: ${MISHMESH_VALIDATE_TEST_TOKEN}
tunnels:
  web: {proto: http, addr: 3000}
  db: {proto: tcp, addr: 5432}
  api: {proto: http, addr: 8080}
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"all", []string{"--config", path}, "3 tunnels: [web db api]"},
		{"one", []string{"--config", path, "db"}, "1 tunnel: [db]"},
		{"ordered unique", []string{"api", "--config", path, "web", "api"}, "2 tunnels: [api web]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := validateCmd(tt.args, &out); err != nil {
				t.Fatal(err)
			}
			if got, want := out.String(), path+": ok, "+tt.want+"\n"; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
	t.Run("unknown", func(t *testing.T) {
		var out bytes.Buffer
		err := validateCmd([]string{"web", "missing", "--config", path}, &out)
		if err == nil || !strings.Contains(err.Error(), `unknown tunnel "missing" (configured: web, db, api)`) || out.Len() != 0 {
			t.Fatalf("error = %v, output = %q", err, out.String())
		}
	})
	t.Run("invalid unselected tunnel", func(t *testing.T) {
		bad := filepath.Join(t.TempDir(), "bad.yml")
		if err := os.WriteFile(bad, []byte(body+"  bad: {proto: ftp, addr: 21}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := validateCmd([]string{"web", "--config", bad}, &out)
		if err == nil || !strings.Contains(err.Error(), `tunnel "bad"`) || out.Len() != 0 {
			t.Fatalf("error = %v, output = %q", err, out.String())
		}
	})
}
