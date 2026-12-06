package tui

import (
	"fmt"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/charmbracelet/lipgloss"
)

func renderView(m Model) string {
	var parts []string
	parts = append(parts, m.palette.Header.Render("NetYapi — Assistant Formateur NetYPareo"))
	parts = append(parts, renderTabs(m))

	switch m.activeTab {
	case tabCahier:
		parts = append(parts, m.palette.Card.Render(renderCahierTab(m)))
	case tabDevoir:
		parts = append(parts, m.palette.Card.Render(renderDevoirTab(m)))
	case tabCSV:
		parts = append(parts, m.palette.Card.Render(renderCSVTab(m)))
	}

	if m.errText != "" {
		parts = append(parts, m.palette.Danger.Render("Erreur : "+m.errText))
	} else if m.statusText != "" {
		parts = append(parts, m.palette.Success.Render(m.statusText))
	}

	parts = append(parts, m.palette.Footer.Render(
		"[Tab] Onglet  [Up/Down] Choisir  [Ctrl+N] Champ  [Ctrl+S] Enregistrer  [Ctrl+D] Simulation CSV  [Ctrl+R] Recharger  [Ctrl+C] Quitter",
	))
	return strings.Join(parts, "\n")
}

func renderTabs(m Model) string {
	titles := []string{"1. Cahier de textes", "2. Devoirs & Notes", "3. Import CSV"}
	rendered := make([]string, 0, len(titles))
	for i, title := range titles {
		if i == m.activeTab {
			rendered = append(rendered, m.palette.TabActive.Render(title))
		} else {
			rendered = append(rendered, m.palette.TabIdle.Render(title))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
}

func renderCahierTab(m Model) string {
	var b strings.Builder
	b.WriteString(m.palette.Label.Render("Seances du planning") + "\n")
	if len(m.sessions) == 0 {
		b.WriteString(m.palette.Muted.Render("  Aucune seance chargee (Ctrl+R pour actualiser)") + "\n")
	}
	for i, s := range m.sessions {
		prefix := "  "
		if i == m.sessionIdx {
			prefix = "> "
		}
		line := fmt.Sprintf("%s%s %s — %s (#%d)",
			prefix, s.DateFR, domain.FormatTimeRange(s.StartMinute, s.DurationMin), s.Title, s.Code)
		if i == m.sessionIdx {
			b.WriteString(m.palette.Selected.Render(line) + "\n")
		} else {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("\n" + m.palette.Label.Render("Titre :") + "\n" + m.cdtTitle.View() + "\n")
	b.WriteString("\n" + m.palette.Label.Render("Contenu :") + "\n" + m.cdtContent.View())
	return b.String()
}

func renderDevoirTab(m Model) string {
	var b strings.Builder
	b.WriteString(m.palette.Label.Render("Classes / Groupes") + "\n")
	if len(m.groups) == 0 {
		b.WriteString(m.palette.Muted.Render("  Aucun groupe charge") + "\n")
	}
	limit := len(m.groups)
	if limit > 8 {
		limit = 8
	}
	for i := 0; i < limit; i++ {
		g := m.groups[i]
		prefix := "  "
		if i == m.groupIdx {
			prefix = "> "
		}
		line := fmt.Sprintf("%s%s (#%d — %d apprenants)", prefix, g.Name, g.Code, g.StudentNum)
		if i == m.groupIdx {
			b.WriteString(m.palette.Selected.Render(line) + "\n")
		} else {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("\n" + m.palette.Label.Render("Theme du devoir :") + "\n" + m.devoirTheme.View() + "\n")
	b.WriteString("\n" + m.palette.Label.Render("Date (JJ/MM/AAAA) :") + "\n" + m.devoirDate.View())
	return b.String()
}

func renderCSVTab(m Model) string {
	var b strings.Builder
	b.WriteString(m.palette.Label.Render("Import CSV multi-classes & multi-devoirs") + "\n")
	b.WriteString(m.palette.Muted.Render("Colonnes : classe, devoir, matiere, date_devoir, coefficient, apprenant, code_apprenant, note, motif_absence") + "\n\n")
	b.WriteString(m.palette.Label.Render("Fichier CSV :") + "\n" + m.csvPath.View() + "\n")
	if len(m.csvReport) > 0 {
		b.WriteString("\n" + m.palette.Label.Render("Resultat :") + "\n")
		for _, line := range m.csvReport {
			b.WriteString("  " + line + "\n")
		}
	}
	return b.String()
}
