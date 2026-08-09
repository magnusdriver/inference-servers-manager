package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

var serverURL string

// API types
type ModelsResponse struct {
	Models []string `json:"models"`
}

type StatusResponse struct {
	Running bool   `json:"running"`
	Model   string `json:"model,omitempty"`
}

// Tea messages
type statusMsg struct{ running bool }
type modelsFetched struct{ models []string }
type startDoneMsg struct{}
type errorMsg struct{ err error }

// Commands
func fetchStatusCmd() tea.Msg {
	resp, err := http.Get(serverURL + "/api/status")
	if err != nil {
		return errorMsg{err: err}
	}
	defer resp.Body.Close()
	var s StatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return errorMsg{err: err}
	}
	return statusMsg{running: s.Running}
}

func fetchModelsCmd() tea.Msg {
	resp, err := http.Get(serverURL + "/api/models")
	if err != nil {
		return errorMsg{err: err}
	}
	defer resp.Body.Close()
	var r ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return errorMsg{err: err}
	}
	return modelsFetched{models: r.Models}
}

func startServerCmd(modelName string) tea.Cmd {
	return func() tea.Msg {
		body := map[string]string{"model": modelName}
		data, _ := json.Marshal(body)
		resp, err := http.Post(serverURL+"/api/start", "application/json", bytes.NewReader(data))
		if err != nil {
			return errorMsg{err: err}
		}
		defer resp.Body.Close()
		if resp.StatusCode > 299 {
			b, _ := io.ReadAll(resp.Body)
			return errorMsg{err: fmt.Errorf("server error %d: %s", resp.StatusCode, b)}
		}
		return startDoneMsg{}
	}
}

func stopServerCmd() tea.Cmd {
	return func() tea.Msg {
		resp, err := http.Post(serverURL+"/api/stop", "application/json", nil)
		if err != nil {
			return errorMsg{err: err}
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		if resp.StatusCode > 299 {
			b, _ := io.ReadAll(resp.Body)
			return errorMsg{err: fmt.Errorf("server error %d: %s", resp.StatusCode, b)}
		}
		return statusMsg{running: false}
	}
}

func shutdownCmd() tea.Cmd {
	return func() tea.Msg {
		resp, err := http.Post(serverURL+"/api/shutdown", "application/json", nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		if resp.StatusCode > 299 {
			b, _ := io.ReadAll(resp.Body)
			fmt.Fprintf(os.Stderr, "Error %d: %s\n", resp.StatusCode, b)
			os.Exit(1)
		}
		fmt.Println("\nShutting down machine...")
		os.Exit(0)
		panic("unreachable")
	}
}

// Menu model
type menuModel struct {
	models    []string
	cursor    int
	status    string
	err       error
	fetching  bool
	shutdownQ bool
}

func (m menuModel) Init() tea.Cmd {
	return tea.Batch(fetchStatusCmd, fetchModelsCmd)
}

func (m *menuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.shutdownQ {
			if msg.String() == "y" {
				m.shutdownQ = false
				return m, shutdownCmd()
			}
			m.shutdownQ = false
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			if !m.fetching {
				return m, tea.Quit
			}
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.models)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.models) == 0 || m.fetching {
				return m, nil
			}
			name := m.models[m.cursor]
			m.status = fmt.Sprintf("Starting %s...", name)
			m.fetching = true
			return m, startServerCmd(name)
		case "s":
			if m.fetching {
				return m, nil
			}
			m.status = "Stopping server..."
			m.fetching = true
			return m, stopServerCmd()
		case "d":
			m.shutdownQ = true
		}

	case statusMsg:
		m.fetching = false
		if msg.running {
			m.status = "llama-server running"
		} else {
			m.status = "no llama-server running"
		}

	case modelsFetched:
		m.models = msg.models
		if !m.fetching && m.status == "" {
			m.status = "ready"
		}

	case startDoneMsg:
		m.fetching = false
		m.status = "llama-server started"
		return m, fetchStatusCmd

	case errorMsg:
		m.fetching = false
		m.err = msg.err

	default:
		return m, nil
	}
	return m, nil
}

func (m *menuModel) View() string {
	var b strings.Builder
	b.WriteString("\n  Inference Server Manager\n")
	b.WriteString(fmt.Sprintf("  Status: %s\n", m.status))

	if m.err != nil {
		b.WriteString(fmt.Sprintf("  Error: %v\n", m.err))
	} else if m.fetching {
		b.WriteString("  Working...\n")
	} else {
		if len(m.models) == 0 {
			b.WriteString("  No models found.\n")
		} else {
			b.WriteString("\n  Models:\n")
			for i, model := range m.models {
				cursor := " "
				if i == m.cursor {
					cursor = ">"
				}
				b.WriteString(fmt.Sprintf("    %s %s\n", cursor, model))
			}
		}

		b.WriteString("\n  [Enter] Start selected model")
		b.WriteString("\n  [S] Stop server")
		b.WriteString("\n  [D] Shutdown machine")
		b.WriteString("\n  [Q] Quit\n")
	}

	if m.shutdownQ {
		b.WriteString("\n  Are you sure? (y/n)\n")
	}

	return b.String()
}

func main() {
	flag.StringVar(&serverURL, "server", "http://localhost:8080", "Server URL")
	flag.Parse()

	p := tea.NewProgram(&menuModel{})
	if err := p.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
