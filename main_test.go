package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSyncPort(t *testing.T) {
	tests := []struct {
		name       string
		getStatus  int
		setStatus  int
		expireGet  bool
		expireSet  bool
		drift      bool
		wantPorts  []int
		wantGets   int
		wantSets   int
		wantLogins int
	}{
		{
			name:      "repairs drift with unchanged forwarded port",
			drift:     true,
			wantPorts: []int{50000, 50000},
			wantGets:  2,
			wantSets:  2,
		},
		{
			name:      "does not write when port already matches",
			wantPorts: []int{50000, 50000},
			wantGets:  2,
			wantSets:  1,
		},
		{
			name:       "retries expired read session without port change",
			expireGet:  true,
			wantPorts:  []int{50000, 50000},
			wantGets:   3,
			wantSets:   1,
			wantLogins: 1,
		},
		{
			name:       "retries expired write session when repairing drift",
			expireSet:  true,
			drift:      true,
			wantPorts:  []int{50000, 50000},
			wantGets:   2,
			wantSets:   3,
			wantLogins: 1,
		},
		{
			name:      "does not mutate after failed read and retries next cycle",
			getStatus: http.StatusServiceUnavailable,
			drift:     true,
			wantPorts: []int{50000, 40000, 50000},
			wantGets:  3,
			wantSets:  2,
		},
		{
			name:      "retries failed drift repair next cycle",
			setStatus: http.StatusServiceUnavailable,
			drift:     true,
			wantPorts: []int{50000, 40000, 50000},
			wantGets:  3,
			wantSets:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			portFile := filepath.Join(t.TempDir(), "forwarded_port")
			if err := os.WriteFile(portFile, []byte("50000\n"), 0600); err != nil {
				t.Fatal(err)
			}

			currentPort := 40000
			var gets, sets, logins int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/api/v2/app/preferences":
					gets++
					if gets == 2 && tt.expireGet {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					if gets == 2 && tt.getStatus != 0 {
						w.WriteHeader(tt.getStatus)
						return
					}
					fmt.Fprintf(w, `{"listen_port":%d}`, currentPort)
				case r.Method == http.MethodPost && r.URL.Path == "/api/v2/app/setPreferences":
					sets++
					if sets == 2 && tt.expireSet {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					if sets == 2 && tt.setStatus != 0 {
						w.WriteHeader(tt.setStatus)
						return
					}
					if err := r.ParseForm(); err != nil {
						t.Error(err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					var prefs struct {
						ListenPort int `json:"listen_port"`
					}
					if err := json.Unmarshal([]byte(r.Form.Get("json")), &prefs); err != nil {
						t.Error(err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					currentPort = prefs.ListenPort
				case r.Method == http.MethodPost && r.URL.Path == "/api/v2/auth/login":
					logins++
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()

			client, err := NewQBittorrentClient(server.URL, "test", "test")
			if err != nil {
				t.Fatal(err)
			}
			for cycle, wantPort := range tt.wantPorts {
				if cycle == 1 && tt.drift {
					currentPort = 40000
				}
				syncPort(client, portFile)
				if currentPort != wantPort {
					t.Fatalf("cycle %d: port = %d, want %d", cycle, currentPort, wantPort)
				}
			}
			if gets != tt.wantGets || sets != tt.wantSets || logins != tt.wantLogins {
				t.Errorf("requests: get=%d set=%d login=%d; want get=%d set=%d login=%d",
					gets, sets, logins, tt.wantGets, tt.wantSets, tt.wantLogins)
			}
		})
	}
}
