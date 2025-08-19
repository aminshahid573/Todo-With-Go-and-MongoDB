package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aminshahid573/api-test-cli/internal/api"
	"github.com/aminshahid573/api-test-cli/internal/data"

	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"
)

type viewState int

const (
	viewCollections viewState = iota
	viewRequests
)

type paneFocus int

const (
	focusLeft paneFocus = iota
	focusRight
)

type focusField int

const (
	focusMethod focusField = iota
	focusURL
	focusAuth
	focusHeaders
	focusBody
	focusFieldCount
)

const leftPaneWidth = 40

type tickMsg time.Time
type responseMsg struct {
	tabIndex int
	response data.Response
}
type item interface {
	list.Item
	ID() string
	Title() string
	SetTitle(string)
}

type collectionItem struct{ c *data.Collection }

func (i collectionItem) ID() string          { return i.c.ID }
func (i collectionItem) Title() string       { return i.c.Name }
func (i collectionItem) SetTitle(s string)   { i.c.Name = s }
func (i collectionItem) Description() string { return fmt.Sprintf("Items: %d", len(i.c.Items)) }
func (i collectionItem) FilterValue() string { return i.c.Name }

type requestItem struct{ r *data.RequestItem }

func (i requestItem) ID() string        { return i.r.ID }
func (i requestItem) Title() string     { return i.r.Name }
func (i requestItem) SetTitle(s string) { i.r.Name = s }
func (i requestItem) Description() string {
	url := i.r.URL
	maxLen := leftPaneWidth - 5
	if len(url) > maxLen {
		url = url[:maxLen] + "..."
	}
	return fmt.Sprintf("%s %s", i.r.Method, url)
}
func (i requestItem) FilterValue() string { return i.r.Name }

type Tab struct {
	request      *data.RequestItem
	response     data.Response
	metaViewport viewport.Model
	bodyViewport viewport.Model
}

type model struct {
	width, height int
	styles        Styles
	list          list.Model
	appData       *data.AppData

	methodInput textinput.Model
	urlInput    textinput.Model
	authInput   textinput.Model
	headerInput textarea.Model
	bodyInput   textarea.Model
	editorFocus focusField

	progress  progress.Model
	isLoading bool

	listView           viewState
	paneFocus          paneFocus
	activeCollectionID string

	tabs           []*Tab
	activeTabIndex int

	isRenaming           bool
	renameInput          textinput.Model
	isShowingCachePrompt bool

	statusMessage string
}

func InitialModel() model {
	d, err := data.LoadData()
	if err != nil {
		fmt.Println("Error loading data:", err)
		os.Exit(1)
	}
	styles := DefaultStyles()
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(colorPrimary).Foreground(colorPrimary).Padding(0, 0, 0, 1)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedTitle.Copy().Foreground(colorSubtle)
	l := list.New(nil, delegate, 0, 0)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = styles.Title
	l.Styles.FilterPrompt = lipgloss.NewStyle().Foreground(colorPrimary)
	l.Styles.FilterCursor = lipgloss.NewStyle().Foreground(colorPrimary)

	methodInput := textinput.New()
	methodInput.Placeholder = "GET"
	methodInput.CharLimit = 10
	methodInput.Width = 15

	urlInput := textinput.New()
	urlInput.Placeholder = "https://api.example.com"

	authInput := textinput.New()
	authInput.Placeholder = "Bearer Token"
	authInput.EchoMode = textinput.EchoPassword
	authInput.EchoCharacter = '•'

	headerInput := textarea.New()
	headerInput.Placeholder = "Header-Name: value"
	headerInput.SetHeight(5)

	bodyInput := textarea.New()
	bodyInput.Placeholder = "Request body (JSON, etc.)"
	bodyInput.SetHeight(8)

	prog := progress.New(progress.WithDefaultGradient(), progress.WithWidth(40), progress.WithoutPercentage())

	renameInput := textinput.New()
	renameInput.Placeholder = "New Name"
	renameInput.CharLimit = 50
	renameInput.Width = 30

	m := model{
		styles:         styles,
		appData:        d,
		list:           l,
		methodInput:    methodInput,
		urlInput:       urlInput,
		authInput:      authInput,
		headerInput:    headerInput,
		bodyInput:      bodyInput,
		progress:       prog,
		renameInput:    renameInput,
		listView:       viewCollections,
		paneFocus:      focusLeft,
		tabs:           make([]*Tab, 0),
		activeTabIndex: -1,
	}

	m.syncListView()
	return m
}

func (m model) Init() tea.Cmd {
	return tea.EnterAltScreen
}

// ---- UPDATE ----
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.isLoading {
		return m.updateLoading(msg)
	}
	if m.isRenaming {
		return m.updateRename(msg)
	}
	if m.isShowingCachePrompt {
		return m.updateCachePrompt(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		leftPaneFinalWidth := leftPaneWidth + m.styles.FocusedPane.GetHorizontalFrameSize()
		rightPaneWidth := msg.Width - leftPaneFinalWidth
		m.list.SetSize(leftPaneWidth, m.height-2)

		editorContentWidth := rightPaneWidth - m.styles.Pane.GetHorizontalFrameSize() - m.styles.FocusedPane.GetHorizontalFrameSize()
		m.urlInput.Width = editorContentWidth - m.methodInput.Width - 5
		m.authInput.Width = editorContentWidth
		m.headerInput.SetWidth(editorContentWidth)
		m.bodyInput.SetWidth(editorContentWidth)

		for _, tab := range m.tabs {
			respMetaWidth := editorContentWidth / 3
			respBodyWidth := editorContentWidth - respMetaWidth
			tab.metaViewport.Width = respMetaWidth
			tab.metaViewport.Height = m.height - 10
			tab.bodyViewport.Width = respBodyWidth
			tab.bodyViewport.Height = m.height - 10
		}
		return m, nil

	case tea.KeyMsg:
		if m.isTextInputFocused() {
			if msg.String() == "ctrl+q" {
				m.paneFocus = focusLeft
				return m, nil
			}
		} else {
			if msg.String() == "q" {
				if m.paneFocus == focusRight {
					m.paneFocus = focusLeft
				} else if m.listView == viewRequests {
					m.listView = viewCollections
					m.syncListView()
				}
				return m, nil
			}
		}

		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if msg.String() == "ctrl+k" {
			if m.paneFocus == focusLeft {
				m.paneFocus = focusRight
			} else {
				m.paneFocus = focusLeft
			}
			m.updateEditorInputsFocus()
			return m, nil
		}
		if m.paneFocus == focusLeft {
			return m.updateLeftPane(msg)
		}
		return m.updateRightPane(msg)

	case responseMsg:
		m.isLoading = false
		if msg.tabIndex >= 0 && msg.tabIndex < len(m.tabs) {
			tab := m.tabs[msg.tabIndex]
			tab.response = msg.response
			if m.appData.Cache == nil {
				m.appData.Cache = make(map[string]data.Response)
			}
			m.appData.Cache[tab.request.ID] = msg.response
			data.SaveData(m.appData)
			m.statusMessage = fmt.Sprintf("✓ Response: %s", msg.response.Status)
		}
		return m, nil
	}
	return m, nil
}

func (m model) updateLeftPane(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.list.FilterState() == list.Filtering {
		m.list, _ = m.list.Update(msg)
		return m, nil
	}
	switch msg.String() {
	case "enter":
		if sel, ok := m.list.SelectedItem().(item); ok {
			if m.listView == viewCollections {
				m.listView = viewRequests
				m.activeCollectionID = sel.ID()
				m.syncListView()
			} else if m.listView == viewRequests {
				if req, ok := sel.(requestItem); ok {
					m.openRequestInTab(req.r)
					m.paneFocus = focusRight
				}
			}
		}
		return m, nil
	case "n":
		if m.listView == viewCollections {
			m.appData.Collections = append(m.appData.Collections, &data.Collection{ID: uuid.NewString(), Name: "New Collection"})
		} else if m.listView == viewRequests {
			for _, c := range m.appData.Collections {
				if c.ID == m.activeCollectionID {
					c.Items = append(c.Items, data.NewRequestItem())
					break
				}
			}
		}
		m.syncListView()
		data.SaveData(m.appData)
		return m, nil
	case "a":
		if sel, ok := m.list.SelectedItem().(item); ok {
			m.isRenaming = true
			m.statusMessage = "Enter new name, [Enter] to save, [Esc] to cancel."
			m.renameInput.SetValue(sel.Title())
			m.renameInput.Focus()
		}
		return m, nil
	}
	m.list, _ = m.list.Update(msg)
	return m, nil
}

func (m model) updateRightPane(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	tab := m.activeTab()
	if tab == nil {
		m.paneFocus = focusLeft
		return m, nil
	}
	var cmd tea.Cmd
	switch msg.String() {
	case "ctrl+n":
		m.nextTab()
		m.loadStateFromActiveTab()
		return m, nil
	case "ctrl+b":
		m.prevTab()
		m.loadStateFromActiveTab()
		return m, nil
	case "ctrl+s":
		m.saveRequestFromEditor()
		data.SaveData(m.appData)
		m.statusMessage = "✓ Saved"
		return m, nil
	case "ctrl+p":
		if p, err := json.MarshalIndent(json.RawMessage(m.bodyInput.Value()), "", "  "); err == nil {
			m.bodyInput.SetValue(string(p))
		} else {
			m.statusMessage = "✗ Invalid JSON"
		}
		return m, nil
	case "ctrl+r":
		if _, exists := m.appData.Cache[tab.request.ID]; exists {
			m.isShowingCachePrompt = true
			m.statusMessage = "Cached response found. Overwrite? (y/n)"
			return m, nil
		}
		return m.forceRunRequest(tab)
	case "ctrl+w":
		m.closeActiveTab()
		return m, nil
	}

	if !m.isResponseViewActive(tab) {
		switch msg.Type {
		case tea.KeyTab:
			m.editorFocus = (m.editorFocus + 1) % focusFieldCount
			m.updateEditorInputsFocus()
			return m, nil
		case tea.KeyShiftTab:
			m.editorFocus = (m.editorFocus - 1 + focusFieldCount) % focusFieldCount
			m.updateEditorInputsFocus()
			return m, nil
		}
	}

	if m.isResponseViewActive(tab) {
		if msg.Type == tea.KeyLeft || msg.Type == tea.KeyRight {
			tab.bodyViewport, cmd = tab.bodyViewport.Update(msg)
		} else {
			tab.metaViewport, cmd = tab.metaViewport.Update(msg)
		}
	} else {
		switch m.editorFocus {
		case focusMethod:
			m.methodInput, cmd = m.methodInput.Update(msg)
		case focusURL:
			m.urlInput, cmd = m.urlInput.Update(msg)
		case focusAuth:
			m.authInput, cmd = m.authInput.Update(msg)
		case focusHeaders:
			m.headerInput, cmd = m.headerInput.Update(msg)
		case focusBody:
			m.bodyInput, cmd = m.bodyInput.Update(msg)
		}
	}
	return m, cmd
}

func (m model) updateRename(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if sel, ok := m.list.SelectedItem().(item); ok {
				sel.SetTitle(m.renameInput.Value())
			}
			data.SaveData(m.appData)
			m.isRenaming = false
			m.statusMessage = "✓ Renamed."
			m.renameInput.Blur()
			m.list.SetItems(m.list.Items())
		case "esc":
			m.isRenaming = false
			m.statusMessage = ""
			m.renameInput.Blur()
		}
	}
	m.renameInput, cmd = m.renameInput.Update(msg)
	return m, cmd
}

func (m model) updateLoading(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyMsg:
		return m, nil
	}
	switch msg := msg.(type) {
	case responseMsg:
		m.isLoading = false
		if msg.tabIndex >= 0 && msg.tabIndex < len(m.tabs) {
			tab := m.tabs[msg.tabIndex]
			tab.response = msg.response
			if m.appData.Cache == nil {
				m.appData.Cache = make(map[string]data.Response)
			}
			m.appData.Cache[tab.request.ID] = msg.response
			data.SaveData(m.appData)
			m.statusMessage = fmt.Sprintf("✓ Response: %s", msg.response.Status)
		}
		return m, nil
	case tickMsg:
		m.progress.IncrPercent(0.1)
		return m, tickCmd()
	case progress.FrameMsg:
		p, cmd := m.progress.Update(msg)
		m.progress = p.(progress.Model)
		return m, cmd
	}
	return m, nil
}

func (m model) updateCachePrompt(msg tea.Msg) (tea.Model, tea.Cmd) {
	tab := m.activeTab()
	if tab == nil {
		m.isShowingCachePrompt = false
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch strings.ToLower(msg.String()) {
		case "y":
			m.isShowingCachePrompt = false
			m.statusMessage = ""
			return m.forceRunRequest(tab)
		case "n":
			cachedResp := m.appData.Cache[tab.request.ID]
			tab.response = cachedResp
			m.isShowingCachePrompt = false
			m.statusMessage = "✓ Loaded from cache."
			return m, nil
		case "esc":
			m.isShowingCachePrompt = false
			m.statusMessage = ""
			return m, nil
		}
	}
	return m, nil
}

// ---- VIEW ----
func (m model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}
	if m.isLoading {
		loadingMsg := "Sending Request...\n\n" + m.progress.View()
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, loadingMsg)
	}
	mainView := m.renderMainView()
	if m.isRenaming {
		dialog := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			lipgloss.NewStyle().Padding(1, 2).Border(lipgloss.DoubleBorder()).BorderForeground(colorPrimary).Render(
				lipgloss.JoinVertical(lipgloss.Left, "Enter new name:", m.renameInput.View()),
			),
		)
		return lipgloss.JoinVertical(lipgloss.Left, mainView, dialog)
	}
	if m.isShowingCachePrompt {
		dialog := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			lipgloss.NewStyle().Padding(1, 2).Border(lipgloss.DoubleBorder()).BorderForeground(colorWarning).Render(
				lipgloss.JoinVertical(lipgloss.Center, m.statusMessage, "[Y]es / [N]o"),
			),
		)
		return lipgloss.JoinVertical(lipgloss.Left, mainView, dialog)
	}
	return mainView
}

func (m model) renderMainView() string {
	leftPaneStyle, rightPaneStyle := m.styles.Pane, m.styles.Pane
	if m.paneFocus == focusLeft {
		leftPaneStyle = m.styles.FocusedPane
	} else {
		rightPaneStyle = m.styles.FocusedPane
	}

	paneHeight := m.height - lipgloss.Height(m.renderHelp()) - 1
	leftPane := leftPaneStyle.Height(paneHeight).Render(m.list.View())
	rightPane := rightPaneStyle.Height(paneHeight).Render(m.renderRightPaneContent())

	return lipgloss.JoinVertical(lipgloss.Bottom,
		lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane),
		m.renderHelp(),
	)
}

func (m model) renderRightPaneContent() string {
	var content string
	if tab := m.activeTab(); tab == nil {
		content = "Open a request from the list.\n\n[Ctrl+K] to switch focus."
	} else {
		if m.isResponseViewActive(tab) {
			content = m.renderResponseView(tab)
		} else {
			content = m.renderEditorView()
		}
	}

	return lipgloss.NewStyle().Padding(0, 1).Render(lipgloss.JoinVertical(lipgloss.Left, m.renderTabs(), content))
}

func (m model) renderTabs() string {
	var renderedTabs []string
	for i, t := range m.tabs {
		style := m.styles.Tab
		if i == m.activeTabIndex {
			style = m.styles.ActiveTab
		}
		name := t.request.Name
		if len(name) > 20 {
			name = name[:18] + ".."
		}
		renderedTabs = append(renderedTabs, style.Render(name))
	}
	return lipgloss.JoinHorizontal(lipgloss.Left, renderedTabs...)
}

func (m model) renderResponseView(tab *Tab) string {
	statusColor := colorSuccess
	if tab.response.StatusCode >= 400 {
		statusColor = colorError
	}
	if tab.response.StatusCode >= 300 && tab.response.StatusCode < 400 {
		statusColor = colorWarning
	}
	statusText := lipgloss.NewStyle().Bold(true).Foreground(statusColor).Render(tab.response.Status)
	statusPane := m.styles.Inset.Render(lipgloss.JoinHorizontal(lipgloss.Left, m.styles.Label.Render("Status"), statusText))

	var rhb, rqhb strings.Builder
	rhkeys := make([]string, 0, len(tab.response.Headers))
	for k := range tab.response.Headers {
		rhkeys = append(rhkeys, k)
	}
	sort.Strings(rhkeys)
	for _, k := range rhkeys {
		rhb.WriteString(fmt.Sprintf("%s: %s\n", k, strings.Join(tab.response.Headers[k], ", ")))
	}

	rqkeys := make([]string, 0, len(tab.response.RequestSent))
	for k := range tab.response.RequestSent {
		rqkeys = append(rqkeys, k)
	}
	sort.Strings(rqkeys)
	for _, k := range rqkeys {
		rqhb.WriteString(fmt.Sprintf("%s: %s\n", k, strings.Join(tab.response.RequestSent[k], ", ")))
	}

	metaContent := lipgloss.JoinVertical(lipgloss.Left,
		m.styles.Border.Render(statusPane),
		m.styles.Title.Render("Response Headers"),
		m.styles.Border.Render(m.styles.Inset.Render(rhb.String())),
		m.styles.Title.Render("Request Headers"),
		m.styles.Border.Render(m.styles.Inset.Render(rqhb.String())),
	)

	body, _ := highlightJSON(string(tab.response.Body))
	tab.metaViewport.SetContent(metaContent)
	tab.bodyViewport.SetContent(body)

	leftSubPane := m.styles.Pane.Render(tab.metaViewport.View())
	rightSubPane := m.styles.Pane.Render(tab.bodyViewport.View())

	return lipgloss.JoinHorizontal(lipgloss.Top, leftSubPane, rightSubPane)
}

func (m model) renderEditorView() string {
	var method, url, auth, headers, body lipgloss.Style
	if m.paneFocus == focusRight {
		if m.editorFocus == focusMethod {
			method = m.styles.FocusedBorder
		} else {
			method = m.styles.Border
		}
		if m.editorFocus == focusURL {
			url = m.styles.FocusedBorder
		} else {
			url = m.styles.Border
		}
		if m.editorFocus == focusAuth {
			auth = m.styles.FocusedBorder
		} else {
			auth = m.styles.Border
		}
		if m.editorFocus == focusHeaders {
			headers = m.styles.FocusedBorder
		} else {
			headers = m.styles.Border
		}
		if m.editorFocus == focusBody {
			body = m.styles.FocusedBorder
		} else {
			body = m.styles.Border
		}
	} else {
		method, url, auth, headers, body = m.styles.Border, m.styles.Border, m.styles.Border, m.styles.Border, m.styles.Border
	}

	methodBox := lipgloss.NewStyle().Width(m.methodInput.Width + 2).Render(lipgloss.JoinVertical(lipgloss.Left, m.styles.Label.Render("Method"), method.Render(m.methodInput.View())))
	urlBox := lipgloss.NewStyle().Width(m.urlInput.Width).Render(lipgloss.JoinVertical(lipgloss.Left, m.styles.Label.Render("URL"), url.Render(m.urlInput.View())))

	editorContent := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Bottom, methodBox, urlBox),
		m.styles.Label.Render("Authorization"), auth.Render(m.authInput.View()),
		m.styles.Label.Render("Headers"), headers.Render(m.headerInput.View()),
		m.styles.Label.Render("Body"), body.Render(m.bodyInput.View()),
	)

	button := m.styles.RunButton
	if m.paneFocus != focusRight {
		button = button.Copy().Background(colorSubtle).Foreground(colorBg).SetString("▶ Focus to Run")
	}
	return lipgloss.JoinVertical(lipgloss.Right, editorContent, button.String())
}

func (m model) renderHelp() string {
	if m.isRenaming {
		return m.styles.Help.Render("enter: save | esc: cancel")
	}
	var parts []string
	renderPart := func(key, val string) {
		parts = append(parts, lipgloss.JoinHorizontal(lipgloss.Top, m.styles.HelpKey.Render(key), m.styles.HelpValue.Render(val)))
	}

	renderPart("Ctrl+K", "Focus")
	renderPart("Ctrl+C", "Quit")
	if m.paneFocus == focusLeft {
		renderPart("↑/↓", "Nav")
		renderPart("Enter", "Select")
		renderPart("a", "Rename")
		if m.listView == viewRequests {
			renderPart("q", "Back")
		}
	} else {
		if tab := m.activeTab(); tab != nil && !m.isResponseViewActive(tab) {
			renderPart("Tab", "Field")
			renderPart("Ctrl+S", "Save")
			renderPart("Ctrl+R", "Run")
		}
		if len(m.tabs) > 0 {
			renderPart("Ctrl+W", "Close")
			renderPart("Ctrl+B/N", "Tabs")
		}
	}

	status := m.styles.Status.Render(m.statusMessage)
	help := strings.Join(parts, m.styles.HelpSeparator.String())
	return lipgloss.NewStyle().Margin(0, 2).Render(lipgloss.JoinHorizontal(lipgloss.Bottom,
		m.styles.Help.Render(help),
		lipgloss.NewStyle().SetString(strings.Repeat(" ", max(0, m.width-lipgloss.Width(help)-lipgloss.Width(status)-4))).String(),
		status,
	))
}

// ---- HELPERS ----
func (m *model) isTextInputFocused() bool {
	return m.methodInput.Focused() || m.urlInput.Focused() || m.authInput.Focused() || m.headerInput.Focused() || m.bodyInput.Focused()
}
func (m *model) isResponseViewActive(t *Tab) bool {
	return t != nil && len(t.response.Body) > 0
}
func (m *model) forceRunRequest(tab *Tab) (model, tea.Cmd) {
	m.isLoading, m.statusMessage, _ = true, "⏳ Sending...", m.progress.SetPercent(0)
	return *m, tea.Batch(m.runRequestCmd(tab.request, m.activeTabIndex), tickCmd())
}
func highlightJSON(rawJSON string) (string, error) {
	lexer := lexers.Get("json")
	iterator, err := lexer.Tokenise(nil, rawJSON)
	if err != nil {
		return "", err
	}
	style := styles.Get("dracula")
	if style == nil {
		style = styles.Fallback
	}
	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}
	var builder strings.Builder
	err = formatter.Format(&builder, style, iterator)
	if err != nil {
		return "", err
	}
	return builder.String(), nil
}
func (m *model) syncListView() {
	switch m.listView {
	case viewCollections:
		m.list.Title = "Collections"
		items := make([]list.Item, len(m.appData.Collections))
		for i, c := range m.appData.Collections {
			items[i] = collectionItem{c}
		}
		m.list.SetItems(items)
	case viewRequests:
		for _, coll := range m.appData.Collections {
			if coll.ID == m.activeCollectionID {
				m.list.Title = coll.Name
				items := make([]list.Item, len(coll.Items))
				for i, r := range coll.Items {
					items[i] = requestItem{r}
				}
				m.list.SetItems(items)
				break
			}
		}
	}
}
func (m *model) updateEditorInputsFocus() {
	m.methodInput.Blur()
	m.urlInput.Blur()
	m.authInput.Blur()
	m.headerInput.Blur()
	m.bodyInput.Blur()
	if m.paneFocus == focusRight {
		switch m.editorFocus {
		case focusMethod:
			m.methodInput.Focus()
		case focusURL:
			m.urlInput.Focus()
		case focusAuth:
			m.authInput.Focus()
		case focusHeaders:
			m.headerInput.Focus()
		case focusBody:
			m.bodyInput.Focus()
		}
	}
}
func (m *model) openRequestInTab(r *data.RequestItem) {
	for i, t := range m.tabs {
		if t.request.ID == r.ID {
			m.activeTabIndex = i
			m.loadStateFromActiveTab()
			return
		}
	}

	metaVP, bodyVP := viewport.New(0, 0), viewport.New(0, 0)
	leftPaneFinalWidth := leftPaneWidth + m.styles.FocusedPane.GetHorizontalFrameSize()
	rightPaneWidth := m.width - leftPaneFinalWidth
	editorContentWidth := rightPaneWidth - m.styles.Pane.GetHorizontalFrameSize() - m.styles.FocusedPane.GetHorizontalFrameSize()
	respMetaWidth := editorContentWidth / 3
	respBodyWidth := editorContentWidth - respMetaWidth
	metaVP.Width, metaVP.Height = respMetaWidth, m.height-10
	bodyVP.Width, bodyVP.Height = respBodyWidth, m.height-10

	m.tabs = append(m.tabs, &Tab{request: r, metaViewport: metaVP, bodyViewport: bodyVP})
	m.activeTabIndex = len(m.tabs) - 1
	m.loadStateFromActiveTab()
}
func (m *model) loadStateFromActiveTab() {
	tab := m.activeTab()
	if tab == nil {
		return
	}
	r := tab.request
	m.methodInput.SetValue(r.Method)
	m.urlInput.SetValue(r.URL)
	if r.Auth != nil && r.Auth.Type == "bearer" {
		m.authInput.SetValue(r.Auth.Token)
	} else {
		m.authInput.SetValue("")
	}
	var hl []string
	for k, v := range r.Headers {
		hl = append(hl, fmt.Sprintf("%s: %s", k, v))
	}
	sort.Strings(hl)
	m.headerInput.SetValue(strings.Join(hl, "\n"))
	m.bodyInput.SetValue(r.Body)
	m.editorFocus = focusMethod
	m.updateEditorInputsFocus()
}
func (m *model) saveRequestFromEditor() {
	tab := m.activeTab()
	if tab == nil {
		return
	}
	r := tab.request
	r.Method, r.URL, r.Body = m.methodInput.Value(), m.urlInput.Value(), m.bodyInput.Value()

	if authToken := m.authInput.Value(); authToken != "" {
		if r.Auth == nil {
			r.Auth = &data.Auth{}
		}
		r.Auth.Type, r.Auth.Token = "bearer", authToken
	} else {
		r.Auth = nil
	}
	newHeaders := make(map[string]string)
	for _, l := range strings.Split(m.headerInput.Value(), "\n") {
		if p := strings.SplitN(l, ":", 2); len(p) == 2 {
			if k := strings.TrimSpace(p[0]); k != "" {
				newHeaders[k] = strings.TrimSpace(p[1])
			}
		}
	}
	r.Headers = newHeaders
}
func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
func (m *model) runRequestCmd(r *data.RequestItem, tabIndex int) tea.Cmd {
	return func() tea.Msg {
		reqToSend := *r
		if token := m.authInput.Value(); token != "" {
			reqToSend.Auth = &data.Auth{Type: "bearer", Token: token}
		}
		res, err := api.DoRequest(context.Background(), &reqToSend)
		if err != nil {
			res = data.Response{Status: "CLIENT ERROR", Body: []byte(err.Error())}
		}
		return responseMsg{tabIndex: tabIndex, response: res}
	}
}
func (m *model) activeTab() *Tab {
	if m.activeTabIndex < 0 || m.activeTabIndex >= len(m.tabs) {
		return nil
	}
	return m.tabs[m.activeTabIndex]
}
func (m *model) nextTab() {
	if len(m.tabs) > 0 {
		m.activeTabIndex = (m.activeTabIndex + 1) % len(m.tabs)
	}
}
func (m *model) prevTab() {
	if len(m.tabs) > 0 {
		m.activeTabIndex = (m.activeTabIndex - 1 + len(m.tabs)) % len(m.tabs)
	}
}
func (m *model) closeActiveTab() {
	if tab := m.activeTab(); tab == nil {
		return
	}
	m.tabs = append(m.tabs[:m.activeTabIndex], m.tabs[m.activeTabIndex+1:]...)
	if len(m.tabs) == 0 {
		m.activeTabIndex = -1
		m.paneFocus = focusLeft
	} else {
		if m.activeTabIndex >= len(m.tabs) {
			m.activeTabIndex = len(m.tabs) - 1
		}
		m.loadStateFromActiveTab()
	}
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
