package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.Equal(t, 9000, cfg.Port)
	assert.Equal(t, "pretty", cfg.Output)
	assert.Equal(t, int64(2048), cfg.MaxBody)
	assert.Equal(t, 200, cfg.ResponseCode)
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		want    *Config
		wantErr bool
	}{
		{
			name: "full config",
			yaml: `
host: 0.0.0.0
port: 8080
output: json
no_color: true
max_body: 4096
response_code: 201
response_body: '{"ok":true}'
cors: true
ignore_paths:
  - /health
  - /ping
`,
			want: &Config{
				Host:         "0.0.0.0",
				Port:         8080,
				Output:       "json",
				NoColor:      true,
				MaxBody:      4096,
				ResponseCode: 201,
				ResponseBody: `{"ok":true}`,
				CORS:         true,
				IgnorePaths:  []string{"/health", "/ping"},
			},
		},
		{
			name: "partial config uses defaults",
			yaml: `port: 8888`,
			want: &Config{
				Host:         "127.0.0.1",
				Port:         8888,
				Output:       "pretty",
				MaxBody:      2048,
				ResponseCode: 200,
			},
		},
		{
			name:    "invalid yaml",
			yaml:    `port: [not an int`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.CreateTemp(t.TempDir(), "snoop-*.yaml")
			require.NoError(t, err)
			_, err = f.WriteString(tt.yaml)
			require.NoError(t, err)
			require.NoError(t, f.Close())

			cfg, err := Load(f.Name())
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, cfg)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "nonexistent.yaml"))
	assert.Error(t, err)
}
