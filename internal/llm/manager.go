package llm

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

type Manager struct {
	modelDir string
	llamaBin string
	cmd      *exec.Cmd
	mu       sync.Mutex
}

func NewManager(modelDir, llamaBin string) *Manager {
	return &Manager{
		modelDir: modelDir,
		llamaBin: llamaBin,
	}
}

func (m *Manager) ListModels() ([]string, error) {
	var models []string
	err := filepath.WalkDir(m.modelDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(d.Name()) == ".gguf" {
			models = append(models, d.Name())
		}
		return nil
	})
	return models, err
}

func (m *Manager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cmd != nil && isProcessAlive(m.cmd.Process)
}

// Start launches llama-server for the given model. If already running, returns an error.
func (m *Manager) Start(modelName string, port int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cmd != nil && isProcessAlive(m.cmd.Process) {
		return fmt.Errorf("llama-server already running")
	}

	modelPath := filepath.Join(m.modelDir, modelName)
	if _, err := os.Stat(modelPath); os.IsNotExist(err) {
		return fmt.Errorf("model not found: %s", modelPath)
	}

	cmd := exec.Command(m.llamaBin, "--model", modelPath, "--port", fmt.Sprintf("%d", port))
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Start()
	go func() { cmd.Wait() }()
	m.cmd = cmd
	return nil
}

// Stop terminates the running llama-server process.
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cmd == nil || m.cmd.Process == nil {
		return fmt.Errorf("no llama-server running")
	}

	err := m.cmd.Process.Kill()
	m.cmd = nil
	return err
}

// ShutdownMachine calls systemctl poweroff to shut down the machine.
func ShutdownMachine() error {
	cmd := exec.Command("systemctl", "poweroff")
	return cmd.Run()
}

func isProcessAlive(p *os.Process) bool {
	return p.Signal(nil) == nil
}
