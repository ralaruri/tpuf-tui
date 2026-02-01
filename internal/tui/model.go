package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ralaruri/tpuf-tui/internal/api"
)

type View int

const (
	NamespacesView View = iota
	DocumentsView
	DocumentDetailView
)

type Model struct {
	client       *api.Client
	currentView  View
	namespaces   list.Model
	documents    list.Model
	detail       viewport.Model
	err          error
	width        int
	height       int
	selectedNS   string
	selectedDoc  *api.Document
	loading      bool
	nextCursor   string
}

type namespaceItem struct {
	ns api.Namespace
}

func (i namespaceItem) Title() string       { return i.ns.ID }
func (i namespaceItem) Description() string { return fmt.Sprintf("%d vectors, %d dims", i.ns.ApproxCount, i.ns.Dimensions) }
func (i namespaceItem) FilterValue() string { return i.ns.ID }

type documentItem struct {
	doc api.Document
}

func (i documentItem) Title() string {
	return fmt.Sprintf("%v", i.doc.ID)
}

func (i documentItem) Description() string {
	if preview, ok := i.doc.Attributes["content_preview"]; ok {
		s := fmt.Sprintf("%v", preview)
		if len(s) > 60 {
			return s[:60] + "..."
		}
		return s
	}
	return fmt.Sprintf("%d attributes", len(i.doc.Attributes))
}

func (i documentItem) FilterValue() string { return fmt.Sprintf("%v", i.doc.ID) }

func NewModel(client *api.Client) Model {
	// Create namespace list
	nsList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	nsList.Title = "Turbopuffer Namespaces"
	nsList.SetShowStatusBar(true)
	nsList.SetFilteringEnabled(true)
	nsList.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	// Create documents list
	docList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	docList.Title = "Documents"
	docList.SetShowStatusBar(true)
	docList.SetFilteringEnabled(true)

	// Create detail viewport
	vp := viewport.New(80, 20)

	return Model{
		client:      client,
		currentView: NamespacesView,
		namespaces:  nsList,
		documents:   docList,
		detail:      vp,
		loading:     true,
	}
}

type namespacesLoadedMsg struct {
	namespaces []api.Namespace
	cursor     string
}

type documentsLoadedMsg struct {
	documents []api.Document
	cursor    string
}

type errMsg struct{ err error }

func (m Model) loadNamespaces() tea.Cmd {
	return func() tea.Msg {
		resp, err := m.client.ListNamespaces("")
		if err != nil {
			return errMsg{err}
		}
		return namespacesLoadedMsg{namespaces: resp.Namespaces, cursor: resp.NextCursor}
	}
}

func (m Model) loadDocuments(namespace string) tea.Cmd {
	return func() tea.Msg {
		resp, err := m.client.ListVectors(namespace, "")
		if err != nil {
			return errMsg{err}
		}
		return documentsLoadedMsg{documents: resp.Vectors, cursor: resp.NextCursor}
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadNamespaces()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.currentView == NamespacesView {
				return m, tea.Quit
			}
			// Go back
			if m.currentView == DocumentDetailView {
				m.currentView = DocumentsView
				return m, nil
			}
			if m.currentView == DocumentsView {
				m.currentView = NamespacesView
				return m, nil
			}
		case "esc":
			if m.currentView == DocumentDetailView {
				m.currentView = DocumentsView
				return m, nil
			}
			if m.currentView == DocumentsView {
				m.currentView = NamespacesView
				return m, nil
			}
		case "enter":
			if m.currentView == NamespacesView {
				if item, ok := m.namespaces.SelectedItem().(namespaceItem); ok {
					m.selectedNS = item.ns.ID
					m.currentView = DocumentsView
					m.loading = true
					m.documents.Title = fmt.Sprintf("Documents in %s", m.selectedNS)
					return m, m.loadDocuments(m.selectedNS)
				}
			}
			if m.currentView == DocumentsView {
				if item, ok := m.documents.SelectedItem().(documentItem); ok {
					m.selectedDoc = &item.doc
					m.currentView = DocumentDetailView
					m.detail.SetContent(m.formatDocument(item.doc))
					return m, nil
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		h := msg.Height - 4
		w := msg.Width - 4
		m.namespaces.SetSize(w, h)
		m.documents.SetSize(w, h)
		m.detail.Width = w
		m.detail.Height = h

	case namespacesLoadedMsg:
		m.loading = false
		items := make([]list.Item, len(msg.namespaces))
		for i, ns := range msg.namespaces {
			items[i] = namespaceItem{ns: ns}
		}
		m.namespaces.SetItems(items)
		m.nextCursor = msg.cursor

	case documentsLoadedMsg:
		m.loading = false
		items := make([]list.Item, len(msg.documents))
		for i, doc := range msg.documents {
			items[i] = documentItem{doc: doc}
		}
		m.documents.SetItems(items)
		m.nextCursor = msg.cursor

	case errMsg:
		m.loading = false
		m.err = msg.err
	}

	// Update the active list/viewport
	switch m.currentView {
	case NamespacesView:
		m.namespaces, cmd = m.namespaces.Update(msg)
		cmds = append(cmds, cmd)
	case DocumentsView:
		m.documents, cmd = m.documents.Update(msg)
		cmds = append(cmds, cmd)
	case DocumentDetailView:
		m.detail, cmd = m.detail.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) formatDocument(doc api.Document) string {
	var sb strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))

	sb.WriteString(titleStyle.Render(fmt.Sprintf("Document: %v", doc.ID)))
	sb.WriteString("\n\n")

	if len(doc.Attributes) > 0 {
		sb.WriteString(labelStyle.Render("Attributes:"))
		sb.WriteString("\n")
		for k, v := range doc.Attributes {
			val := fmt.Sprintf("%v", v)
			if len(val) > 200 {
				val = val[:200] + "..."
			}
			sb.WriteString(fmt.Sprintf("  %s: %s\n", labelStyle.Render(k), val))
		}
	}

	if len(doc.Vector) > 0 {
		sb.WriteString("\n")
		sb.WriteString(labelStyle.Render(fmt.Sprintf("Vector: [%d dimensions]", len(doc.Vector))))
		sb.WriteString("\n")
		// Show first few values
		preview := doc.Vector
		if len(preview) > 5 {
			preview = preview[:5]
		}
		sb.WriteString(fmt.Sprintf("  %v...\n", preview))
	}

	return sb.String()
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err)
	}

	if m.loading {
		return "Loading..."
	}

	var content string
	switch m.currentView {
	case NamespacesView:
		content = m.namespaces.View()
	case DocumentsView:
		content = m.documents.View()
	case DocumentDetailView:
		header := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Render("Press ESC or q to go back\n\n")
		content = header + m.detail.View()
	}

	return content
}
