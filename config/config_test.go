package config

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults port to 8080",
			env:  map[string]string{"DATABASE_URL": "postgres://db"},
			want: Config{Port: "8080", DatabaseURL: "postgres://db", MaxBodyBytes: 64 << 10},
		},
		{
			name: "uses host and port from environment",
			env:  map[string]string{"RELAY_HOST": "0.0.0.0", "RELAY_PORT": "9000", "DATABASE_URL": "postgres://db"},
			want: Config{Host: "0.0.0.0", Port: "9000", DatabaseURL: "postgres://db", MaxBodyBytes: 64 << 10},
		},
		{
			name:    "requires DATABASE_URL",
			env:     map[string]string{"RELAY_PORT": "9000"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }
			got, err := LoadConfig(getenv)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
