package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadYAMLAndJSON(t *testing.T) {
	tests := []struct {
		name     string
		contents string
	}{
		{
			name:     "yaml",
			contents: "port: 9090\nmusic_path: ./tunes\ndatabase_path: ./db/music.db\ntoken: secret\nscan_on_startup: false\n",
		},
		{
			name:     "json",
			contents: `{"port":9090,"music_path":"./tunes","database_path":"./db/music.db","token":"secret","scan_on_startup":false}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config."+test.name)
			if err := os.WriteFile(path, []byte(test.contents), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Port != 9090 || cfg.MusicPath != "./tunes" || cfg.Token != "secret" || cfg.ScanOnStartup {
				t.Fatalf("unexpected config: %+v", cfg)
			}
		})
	}
}

func TestLoadRequiresToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("music_path: ./music\ndatabase_path: ./music.db\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected missing token error")
	}
}
