package tui

import (
	"fmt"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	tea "github.com/charmbracelet/bubbletea"
)

func triggerPrimaryAction(m Model, dryRun bool) (tea.Model, tea.Cmd) {
	if m.client == nil {
		m.errText = "Client NetYPareo non connecte"
		return m, nil
	}
	m.errText = ""
	switch m.activeTab {
	case tabCahier:
		return submitCahier(m)
	case tabDevoir:
		return submitDevoir(m)
	case tabCSV:
		return submitCSV(m, dryRun)
	}
	return m, nil
}

func submitCahier(m Model) (tea.Model, tea.Cmd) {
	if len(m.sessions) == 0 {
		m.errText = "Aucune seance chargee"
		return m, nil
	}
	seance := m.sessions[m.sessionIdx]
	input := domain.CahierTexteInput{
		SessionID: seance.Code,
		Title:     strings.TrimSpace(m.cdtTitle.Value()),
		Content:   strings.TrimSpace(m.cdtContent.Value()),
	}
	m.statusText = fmt.Sprintf("Enregistrement cahier pour seance #%d...", seance.Code)
	return m, saveCahierCmd(m.client, input)
}

func submitDevoir(m Model) (tea.Model, tea.Cmd) {
	if len(m.groups) == 0 {
		m.errText = "Aucun groupe charge"
		return m, nil
	}
	grp := m.groups[m.groupIdx]
	theme := strings.TrimSpace(m.devoirTheme.Value())
	dateFR := strings.TrimSpace(m.devoirDate.Value())
	m.statusText = fmt.Sprintf("Creation devoir %q pour %s...", theme, grp.Name)
	return m, createDevoirCmd(m.client, grp.Code, theme, dateFR)
}

func submitCSV(m Model, dryRun bool) (tea.Model, tea.Cmd) {
	path := strings.TrimSpace(m.csvPath.Value())
	if path == "" {
		m.errText = "Veuillez saisir le chemin du fichier CSV"
		return m, nil
	}
	m.statusText = fmt.Sprintf("Import CSV %s (dryRun=%v)...", path, dryRun)
	return m, importCSVCmd(m.client, path, dryRun)
}

func updateActiveInput(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.activeTab {
	case tabCahier:
		if m.focusIdx == 0 {
			m.cdtTitle, cmd = m.cdtTitle.Update(msg)
		} else {
			m.cdtContent, cmd = m.cdtContent.Update(msg)
		}
	case tabDevoir:
		if m.focusIdx == 0 {
			m.devoirTheme, cmd = m.devoirTheme.Update(msg)
		} else {
			m.devoirDate, cmd = m.devoirDate.Update(msg)
		}
	case tabCSV:
		m.csvPath, cmd = m.csvPath.Update(msg)
	}
	return m, cmd
}

func syncInputFocus(m *Model) {
	m.cdtTitle.Blur()
	m.cdtContent.Blur()
	m.devoirTheme.Blur()
	m.devoirDate.Blur()
	m.csvPath.Blur()

	switch m.activeTab {
	case tabCahier:
		if m.focusIdx == 0 {
			m.cdtTitle.Focus()
		} else {
			m.cdtContent.Focus()
		}
	case tabDevoir:
		if m.focusIdx == 0 {
			m.devoirTheme.Focus()
		} else {
			m.devoirDate.Focus()
		}
	case tabCSV:
		m.csvPath.Focus()
	}
}
