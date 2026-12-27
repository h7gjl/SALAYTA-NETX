package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const listenAddr = "127.0.0.1:8765"

type Config struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type rpcResponse struct {
	Result []json.RawMessage `json:"result"`
	Error  json.RawMessage   `json:"error"`
}

type agent struct {
	token  string
	client *http.Client
}

func main() {
	var tokenBytes [32]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		log.Fatal("cannot create local session token: ", err)
	}
	a := &agent{
		token: hex.EncodeToString(tokenBytes[:]),
		client: &http.Client{
			Timeout: 8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.health)
	mux.HandleFunc("/api/openwrt/inspect", a.inspect)
	mux.Handle("/", http.FileServer(http.Dir(filepath.Clean(".."))))
	server := &http.Server{Addr: listenAddr, Handler: a.securityHeaders(mux), ReadHeaderTimeout: 4 * time.Second}
	fmt.Println("SALAYTA NETX Local Agent")
	fmt.Println("Dashboard: http://" + listenAddr)
	fmt.Println("Local API token (keep private): " + a.token)
	fmt.Println("Read-only OpenWrt inspection is enabled; no router settings are changed.")
	log.Fatal(server.ListenAndServe())
}

func (a *agent) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:8765" && r.Host != "localhost:8765" {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" && origin != "http://127.0.0.1:8765" && origin != "http://localhost:8765" {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *agent) authorized(r *http.Request) bool {
	return r.Header.Get("X-NetX-Token") == a.token
}

func (a *agent) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "mode": "read-only"})
}

func (a *agent) inspect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.authorized(r) {
		http.Error(w, "local agent token required", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer r.Body.Close()
	var cfg Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	ip := net.ParseIP(strings.TrimSpace(cfg.Host))
	if !isPrivateIPv4(ip) {
		http.Error(w, "router host must be a private IPv4 address", http.StatusBadRequest)
		return
	}
	if cfg.Username == "" || cfg.Password == "" || len(cfg.Username) > 128 || len(cfg.Password) > 256 {
		http.Error(w, "username and password are required", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	result, err := a.inspectOpenWrt(ctx, ip.String(), cfg.Username, cfg.Password)
	if err != nil {
		http.Error(w, "router inspection failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func isPrivateIPv4(ip net.IP) bool {
	if ip == nil || ip.To4() == nil {
		return false
	}
	v4 := ip.To4()
	return v4[0] == 10 ||
		(v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31) ||
		(v4[0] == 192 && v4[1] == 168)
}

func (a *agent) call(ctx context.Context, endpoint, session, object, method string, args map[string]interface{}) (json.RawMessage, error) {
	payload, _ := json.Marshal(rpcRequest{
		JSONRPC: "2.0", ID: 1, Method: "call",
		Params: []interface{}{session, object, method, args},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("router returned HTTP %d", resp.StatusCode)
	}
	var parsed rpcResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, errors.New("invalid JSON-RPC response")
	}
	if len(parsed.Result) == 0 {
		return nil, errors.New("missing JSON-RPC result")
	}
	var status int
	if err := json.Unmarshal(parsed.Result[0], &status); err != nil || status != 0 {
		return nil, errors.New("router denied the requested read operation")
	}
	if len(parsed.Result) < 2 {
		return json.RawMessage("{}"), nil
	}
	return parsed.Result[1], nil
}

func (a *agent) inspectOpenWrt(ctx context.Context, host, username, password string) (map[string]interface{}, error) {
	endpoint := "http://" + net.JoinHostPort(host, "80") + "/ubus"
	loginPayload, _ := json.Marshal(rpcRequest{
		JSONRPC: "2.0", ID: 1, Method: "call",
		Params: []interface{}{"00000000000000000000000000000000", "session", "login", map[string]interface{}{
			"username": username, "password": password, "timeout": 60,
		}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(loginPayload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("router returned HTTP %d; verify that ubus HTTP is enabled", resp.StatusCode)
	}
	var login rpcResponse
	if err := json.Unmarshal(body, &login); err != nil || len(login.Result) < 2 {
		return nil, errors.New("router did not return a valid login response")
	}
	var code int
	_ = json.Unmarshal(login.Result[0], &code)
	if code != 0 {
		return nil, errors.New("authentication failed or login permission denied")
	}
	var sessionData struct {
		Session string `json:"ubus_rpc_session"`
	}
	if err := json.Unmarshal(login.Result[1], &sessionData); err != nil || sessionData.Session == "" {
		return nil, errors.New("router session was not provided")
	}
	board, err := a.call(ctx, endpoint, sessionData.Session, "system", "board", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("could not read system board: %w", err)
	}
	wireless, wirelessErr := a.call(ctx, endpoint, sessionData.Session, "network.wireless", "status", map[string]interface{}{})
	interfaces, interfacesErr := a.call(ctx, endpoint, sessionData.Session, "network.interface", "dump", map[string]interface{}{})
	// Never return the session ID, credentials, client MAC addresses, or assigned IP addresses.
	return map[string]interface{}{
		"router": sanitizeBoard(board),
		"wireless_status_available": wirelessErr == nil,
		"wireless": summarizeJSON(wireless, wirelessErr),
		"interfaces_available": interfacesErr == nil,
		"interfaces": summarizeJSON(interfaces, interfacesErr),
		"mode": "read-only",
		"note": "Inspection only. No router configuration was modified.",
	}, nil
}

func sanitizeBoard(raw json.RawMessage) map[string]interface{} {
	var board map[string]interface{}
	_ = json.Unmarshal(raw, &board)
	keep := map[string]interface{}{}
	for _, key := range []string{"hostname", "model", "board_name", "kernel", "release"} {
		if value, ok := board[key]; ok {
			keep[key] = value
		}
	}
	return keep
}

func summarizeJSON(raw json.RawMessage, err error) interface{} {
	if err != nil {
		return map[string]string{"status": "unavailable"}
	}
	var value interface{}
	if json.Unmarshal(raw, &value) != nil {
		return map[string]string{"status": "unavailable"}
	}
	return value
}

func init() {
	_ = os.Setenv("GODEBUG", "httpmuxgo121=1")
}
