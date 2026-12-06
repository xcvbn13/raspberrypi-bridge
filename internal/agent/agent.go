// Package agent runs on the Raspberry Pi: enroll once, then keep one outbound
// connection to the server and serve stream requests (vnc/shell/files).
package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/creack/pty"
	"github.com/hashicorp/yamux"

	"github.com/xcvbn13/raspberrypi-bridge/internal/proto"
)

type config struct {
	Server   string `json:"server"`
	DeviceID string `json:"device_id"`
	Secret   string `json:"secret"`
	Name     string `json:"name"`
	VNCAddr  string `json:"vnc_addr,omitempty"`
	Shell    string `json:"shell,omitempty"`
	FileRoot string `json:"file_root,omitempty"`
}

type settings struct {
	VNC      string
	Shell    string
	FileRoot string
}

func Run(args []string) {
	configureResolver()
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	configPath := fs.String("config", "/etc/rpibridge/agent.json", "config file path")
	serverURL := fs.String("server", "", "server URL, e.g. https://bridge.example.com")
	token := fs.String("token", "", "join token from the web UI (enroll mode)")
	name := fs.String("name", "", "device name (enroll mode)")
	vnc := fs.String("vnc-addr", "", "local VNC address (default 127.0.0.1:5900)")
	shell := fs.String("shell", "", "login shell for the terminal (default /bin/bash)")
	fileRoot := fs.String("file-root", "", "jail for the file browser (default /)")
	_ = fs.Parse(args)

	if *token != "" {
		if *serverURL == "" {
			log.Fatal("--server is required for enrollment")
		}
		if err := enroll(*serverURL, *token, *name, *configPath); err != nil {
			log.Fatalf("enroll: %v", err)
		}
		return
	}

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	pick := func(flagVal, cfgVal, def string) string {
		if flagVal != "" {
			return flagVal
		}
		if cfgVal != "" {
			return cfgVal
		}
		return def
	}
	s := settings{
		VNC:      pick(*vnc, cfg.VNCAddr, "127.0.0.1:5900"),
		Shell:    pick(*shell, cfg.Shell, "/bin/bash"),
		FileRoot: pick(*fileRoot, cfg.FileRoot, "/"),
	}
	ctx := context.Background()
	for {
		if err := runOnce(ctx, cfg, s); err != nil {
			log.Printf("connection lost: %v", err)
		}
		time.Sleep(3 * time.Second)
	}
}

// configureResolver points the Go resolver at systemd-resolved's stub when it
// exists. Pure-Go DNS reads /etc/resolv.conf and can hit a nameserver blocked by
// the ISP (e.g. 8.8.8.8) even though curl works through systemd-resolved.
func configureResolver() {
	data, err := os.ReadFile("/run/systemd/resolve/stub-resolv.conf")
	if err != nil {
		return
	}
	server := ""
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "nameserver" {
			server = f[1]
			break
		}
	}
	if server == "" {
		return
	}
	addr := net.JoinHostPort(server, "53")
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, "udp", addr)
		},
	}
}

func loadConfig(path string) (config, error) {
	var c config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

func enroll(serverURL, token, name, path string) error {
	host, _ := os.Hostname()
	if name == "" {
		name = host
	}
	body, _ := json.Marshal(map[string]string{
		"token": token, "name": name, "hostname": host, "os": runtime.GOOS + "/" + runtime.GOARCH,
	})
	resp, err := http.Post(strings.TrimRight(serverURL, "/")+"/api/enroll", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		var e struct{ Error string }
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return fmt.Errorf("%s: %s", resp.Status, e.Error)
	}
	var out struct {
		DeviceID string `json:"device_id"`
		Secret   string `json:"secret"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}
	cfg := config{Server: serverURL, DeviceID: out.DeviceID, Secret: out.Secret, Name: name}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return err
	}
	log.Printf("enrolled as %q (device %s); config saved to %s", name, out.DeviceID, path)
	return nil
}

func runOnce(ctx context.Context, cfg config, s settings) error {
	h := http.Header{}
	h.Set("X-Device-Id", cfg.DeviceID)
	h.Set("X-Device-Secret", cfg.Secret)

	c, _, err := websocket.Dial(ctx, strings.TrimRight(cfg.Server, "/")+"/agent", &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		return err
	}
	c.SetReadLimit(-1)
	conn := websocket.NetConn(ctx, c, websocket.MessageBinary)

	sess, err := yamux.Client(conn, nil)
	if err != nil {
		c.Close(websocket.StatusInternalError, "mux")
		return err
	}
	defer sess.Close()
	log.Printf("connected to %s as %s", cfg.Server, cfg.Name)

	for {
		stream, err := sess.Accept()
		if err != nil {
			return err
		}
		go handleStream(stream, s)
	}
}

func handleStream(stream net.Conn, s settings) {
	defer stream.Close()
	br := bufio.NewReader(stream)
	line, err := br.ReadBytes('\n')
	if err != nil {
		return
	}
	var h proto.Header
	if err := json.Unmarshal(line, &h); err != nil {
		return
	}
	rest := io.MultiReader(br, stream)
	switch h.Kind {
	case "vnc":
		pipeTCP(stream, rest, s.VNC)
	case "ssh":
		runShell(stream, rest, s.Shell)
	case "files":
		serveFiles(stream, br, s.FileRoot)
	}
}

func pipeTCP(stream net.Conn, in io.Reader, target string) {
	conn, err := net.DialTimeout("tcp", target, 5*time.Second)
	if err != nil {
		log.Printf("dial %s: %v", target, err)
		return
	}
	defer conn.Close()
	go func() { _, _ = io.Copy(conn, in) }()
	_, _ = io.Copy(stream, conn)
}

// runShell gives the browser a real PTY login shell. The agent already runs as
// the device user; access is gated by the server's RBAC + audit.
func runShell(stream net.Conn, in io.Reader, shell string) {
	cmd := exec.Command(shell, "-l")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 120, Rows: 40})
	if err != nil {
		log.Printf("shell %s: %v", shell, err)
		return
	}
	defer ptmx.Close()
	go func() { _, _ = io.Copy(ptmx, in) }()
	_, _ = io.Copy(stream, ptmx)
	_ = cmd.Wait()
}

func serveFiles(stream net.Conn, br *bufio.Reader, root string) {
	line, err := br.ReadBytes('\n')
	if err != nil {
		return
	}
	var req proto.FSRequest
	if err := json.Unmarshal(line, &req); err != nil {
		return
	}
	path, err := safePath(root, req.Path)
	if err != nil {
		writeJSONLine(stream, proto.FSResult{Error: err.Error()})
		return
	}

	switch req.Op {
	case "list":
		entries, err := os.ReadDir(path)
		if err != nil {
			writeJSONLine(stream, proto.FSList{Error: err.Error()})
			return
		}
		out := proto.FSList{Entries: make([]proto.FSEntry, 0, len(entries))}
		for _, e := range entries {
			info, err := e.Info()
			if err != nil {
				continue
			}
			out.Entries = append(out.Entries, proto.FSEntry{
				Name: e.Name(), Dir: e.IsDir(), Size: info.Size(), MTime: info.ModTime().Unix(),
			})
		}
		writeJSONLine(stream, out)

	case "download":
		f, err := os.Open(path)
		if err != nil {
			writeJSONLine(stream, proto.FSFile{Error: err.Error()})
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			writeJSONLine(stream, proto.FSFile{Error: "not a file"})
			return
		}
		writeJSONLine(stream, proto.FSFile{Name: info.Name(), Size: info.Size()})
		_, _ = io.CopyN(stream, f, info.Size())

	case "upload":
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			writeJSONLine(stream, proto.FSResult{Error: err.Error()})
			return
		}
		f, err := os.Create(path)
		if err != nil {
			writeJSONLine(stream, proto.FSResult{Error: err.Error()})
			return
		}
		_, copyErr := io.CopyN(f, br, req.Size)
		f.Close()
		if copyErr != nil {
			writeJSONLine(stream, proto.FSResult{Error: copyErr.Error()})
			return
		}
		writeJSONLine(stream, proto.FSResult{OK: true})

	case "mkdir":
		if err := os.MkdirAll(path, 0o755); err != nil {
			writeJSONLine(stream, proto.FSResult{Error: err.Error()})
			return
		}
		writeJSONLine(stream, proto.FSResult{OK: true})

	case "delete":
		if path == filepath.Clean(root) {
			writeJSONLine(stream, proto.FSResult{Error: "refusing to delete the root"})
			return
		}
		if err := os.RemoveAll(path); err != nil {
			writeJSONLine(stream, proto.FSResult{Error: err.Error()})
			return
		}
		writeJSONLine(stream, proto.FSResult{OK: true})

	default:
		writeJSONLine(stream, proto.FSResult{Error: "unknown op"})
	}
}

func writeJSONLine(w io.Writer, v any) {
	b, _ := json.Marshal(v)
	_, _ = w.Write(append(b, '\n'))
}

// safePath maps a browser path (relative to root, e.g. "/sub/file") to a real
// filesystem path inside root. Root defaults to "/" (whole filesystem).
func safePath(root, p string) (string, error) {
	root = filepath.Clean(root)
	full := filepath.Join(root, strings.TrimPrefix(p, "/"))
	rel, err := filepath.Rel(root, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path outside root")
	}
	return full, nil
}
