package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/yourname/blockchain-monitor/internal/chain"
)

const maxDisplayTx = 50

// Model is the Bubbletea application state.
type Model struct {
	transactions []chain.Transaction
	addresses    []string
	network      string
	width        int
	height       int
	txCount      int
	connected    bool
}

// NewModel creates the initial UI model.
func NewModel(addresses []string, network string) Model {
	return Model{
		addresses: addresses,
		network:   network,
		connected: false,
	}
}

// Msg types
type TxMsg chain.Transaction
type ConnectedMsg struct{}
type ErrorMsg struct{ Err error }

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case ConnectedMsg:
		m.connected = true

	case TxMsg:
		tx := chain.Transaction(msg)
		m.transactions = append([]chain.Transaction{tx}, m.transactions...)
		if len(m.transactions) > maxDisplayTx {
			m.transactions = m.transactions[:maxDisplayTx]
		}
		m.txCount++

	case ErrorMsg:
		_ = msg.Err

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}
