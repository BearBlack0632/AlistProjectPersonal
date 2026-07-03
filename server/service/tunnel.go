package service

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
)

// TunnelManager manages the cloudflared tunnel process lifecycle.
type TunnelManager struct {
	mu        sync.Mutex
	cmd       *exec.Cmd
	running   bool
	tunnelURL string
	stopCh    chan struct{}
}

// NewTunnelManager creates a new TunnelManager.
func NewTunnelManager() *TunnelManager {
	return &TunnelManager{}
}

// cloudflaredPath resolves the path to cloudflared.exe relative to the executable.
func cloudflaredPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}
	// cloudflared.exe is in the project root (parent of server/)
	dir := filepath.Dir(exe)
	p := filepath.Join(dir, "..", "cloudflared.exe")
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil {
		// Fallback: same directory as executable
		p2 := filepath.Join(dir, "cloudflared.exe")
		if _, err := os.Stat(p2); err != nil {
			return "", fmt.Errorf("cloudflared.exe not found")
		}
		return p2, nil
	}
	return abs, nil
}

var urlRegex = regexp.MustCompile(`https://[a-zA-Z0-9\-]+\.trycloudflare\.com`)

// Start launches the cloudflared tunnel targeting the given local port.
func (tm *TunnelManager) Start(port string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.running {
		return fmt.Errorf("tunnel is already running")
	}

	cfPath, err := cloudflaredPath()
	if err != nil {
		return err
	}

	tm.cmd = exec.Command(cfPath, "tunnel", "--url", fmt.Sprintf("http://localhost:%s", port))
	stdout, err := tm.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to pipe stdout: %w", err)
	}
	tm.cmd.Stderr = tm.cmd.Stdout

	if err := tm.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start cloudflared: %w", err)
	}

	tm.running = true
	tm.stopCh = make(chan struct{})
	tm.tunnelURL = ""

	// Goroutine to scan stdout for the tunnel URL
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			log.Printf("[cloudflared] %s", line)
			if matches := urlRegex.FindString(line); matches != "" {
				tm.mu.Lock()
				tm.tunnelURL = matches
				tm.mu.Unlock()
				log.Printf("[cloudflared] Tunnel URL detected: %s", matches)
			}
		}
		tm.mu.Lock()
		tm.running = false
		tm.tunnelURL = ""
		tm.mu.Unlock()
	}()

	// Goroutine to wait for process exit
	go func() {
		if tm.cmd != nil {
			_ = tm.cmd.Wait()
		}
		tm.mu.Lock()
		tm.running = false
		tm.mu.Unlock()
	}()

	return nil
}

// Stop terminates the cloudflared process.
func (tm *TunnelManager) Stop() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if !tm.running || tm.cmd == nil || tm.cmd.Process == nil {
		return fmt.Errorf("tunnel is not running")
	}

	if err := tm.cmd.Process.Kill(); err != nil {
		return fmt.Errorf("failed to kill cloudflared: %w", err)
	}

	tm.running = false
	tm.tunnelURL = ""
	return nil
}

// Status returns the current tunnel state.
func (tm *TunnelManager) Status() (running bool, url string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.running, tm.tunnelURL
}
