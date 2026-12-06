package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	tabCahier = 0
	tabDevoir = 1
	tabCSV    = 2
)

type loadedDataMsg struct {
	teacherID int
	sessions  []domain.Session
	groups    []domain.Group
	devoirs   []domain.Devoir
	err       error
}

type actionDoneMsg struct {
	status string
	err    error
}

// Model is the root Charm Bubble Tea application state.
type Model struct {
	client     *netypareo.Client
	palette    Palette
	activeTab  int
	focusIdx   int
	statusText string
	errText    string

	teacherID  int
	sessions   []domain.Session
	sessionIdx int
	groups     []domain.Group
	groupIdx   int
	devoirs    []domain.Devoir

	cdtTitle    textinput.Model
	cdtContent  textarea.Model
	devoirTheme textinput.Model
	devoirDate  textinput.Model
	csvPath     textinput.Model
	csvReport   []string
}

// NewModel creates a ready-to-run Bubble Tea model backed by a NetYParéo client.
func NewModel(client *netypareo.Client) Model {
	cdtTitle := newInput("Titre du cahier de textes", 60)
	cdtContent := textarea.New()
	cdtContent.Placeholder = "Contenu pedagogique de la seance..."
	cdtContent.SetWidth(64)
	cdtContent.SetHeight(5)

	devoirTheme := newInput("Theme du devoir (ex: TP Docker)", 50)
	devoirDate := newInput("Date JJ/MM/AAAA", 16)
	devoirDate.SetValue(time.Now().Format("02/01/2006"))

	csvPath := newInput("Chemin du fichier CSV (ex: notes.csv)", 60)
	cdtTitle.Focus()

	return Model{
		client:      client,
		palette:     DefaultPalette(),
		statusText:  "Pret - appuyez sur [Ctrl+R] pour charger les donnees NetYPareo",
		cdtTitle:    cdtTitle,
		cdtContent:  cdtContent,
		devoirTheme: devoirTheme,
		devoirDate:  devoirDate,
		csvPath:     csvPath,
	}
}

// Init triggers initial live data loading when a NetYParéo client is attached.
func (m Model) Init() tea.Cmd {
	if m.client == nil {
		return nil
	}
	return loadInitialDataCmd(m.client)
}

// Update handles keyboard navigation, form input, and async NetYParéo results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case loadedDataMsg:
		return m.applyLoadedData(msg), nil
	case actionDoneMsg:
		return m.applyActionDone(msg), nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return updateActiveInput(m, msg)
}

// View renders the complete Bubble Tea interface.
func (m Model) View() string {
	return renderView(m)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if handled, next, cmd := m.handleNavigationKey(key); handled {
		return next, cmd
	}
	if handled, next, cmd := m.handleActionKey(key); handled {
		return next, cmd
	}
	return updateActiveInput(m, msg)
}

func (m Model) handleNavigationKey(key string) (bool, tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		return true, m, tea.Quit
	case "tab":
		m.activeTab = (m.activeTab + 1) % 3
		syncInputFocus(&m)
		return true, m, nil
	case "shift+tab":
		m.activeTab = (m.activeTab + 2) % 3
		syncInputFocus(&m)
		return true, m, nil
	case "up":
		m.moveSelection(-1)
		return true, m, nil
	case "down":
		m.moveSelection(1)
		return true, m, nil
	case "ctrl+n":
		m.focusIdx = (m.focusIdx + 1) % 2
		syncInputFocus(&m)
		return true, m, nil
	}
	return false, m, nil
}

func (m Model) handleActionKey(key string) (bool, tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+r":
		if m.client != nil {
			m.statusText = "Rechargement depuis Chrome CDP..."
			return true, m, loadInitialDataCmd(m.client)
		}
		return true, m, nil
	case "ctrl+s":
		next, cmd := triggerPrimaryAction(m, false)
		return true, next, cmd
	case "ctrl+d":
		if m.activeTab == tabCSV {
			next, cmd := triggerPrimaryAction(m, true)
			return true, next, cmd
		}
	}
	return false, m, nil
}

func (m *Model) moveSelection(delta int) {
	if m.activeTab == tabCahier && len(m.sessions) > 0 {
		m.sessionIdx = clampIndex(m.sessionIdx+delta, len(m.sessions))
	}
	if m.activeTab == tabDevoir && len(m.groups) > 0 {
		m.groupIdx = clampIndex(m.groupIdx+delta, len(m.groups))
	}
}

func (m Model) applyLoadedData(msg loadedDataMsg) Model {
	if msg.err != nil {
		m.errText = msg.err.Error()
		return m
	}
	m.errText = ""
	m.teacherID = msg.teacherID
	m.sessions = msg.sessions
	m.groups = msg.groups
	m.devoirs = msg.devoirs
	m.statusText = fmt.Sprintf("Connecte (formateur #%d) : %d seances, %d groupes, %d devoirs",
		msg.teacherID, len(msg.sessions), len(msg.groups), len(msg.devoirs))
	return m
}

func (m Model) applyActionDone(msg actionDoneMsg) Model {
	if msg.err != nil {
		m.errText = msg.err.Error()
		return m
	}
	m.errText = ""
	m.statusText = msg.status
	if m.activeTab == tabCSV {
		m.csvReport = strings.Split(msg.status, "\n")
	}
	return m
}

func newInput(placeholder string, width int) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Width = width
	return ti
}

func clampIndex(idx, length int) int {
	if idx < 0 {
		return 0
	}
	if idx >= length {
		return length - 1
	}
	return idx
}
