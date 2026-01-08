package ui

import (
	"fmt"
	"time"

	"github.com/SubhanAfz/cf_ai_coding_sandbox/tui/pkg/agent"
	"github.com/SubhanAfz/cf_ai_coding_sandbox/tui/pkg/session"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	defaultStatusText = " Ctrl+S: Sidebar | Ctrl+N: New Chat | Ctrl+Q: Quit"
	sidebarWidth      = 24
	errorDisplayTime  = 5 * time.Second
)

// AppState holds all UI components and application state
type AppState struct {
	// tview components
	app         *tview.Application
	pages       *tview.Pages
	mainFlex    *tview.Flex
	contentFlex *tview.Flex
	sidebarFlex *tview.Flex
	sidebar     *tview.List
	chatFlex    *tview.Flex
	chatView    *tview.TextView
	inputField  *tview.InputField
	statusBar   *tview.TextView

	// state
	agent          agent.Agent
	currentSession agent.AgentSession
	sessions       []string
	sidebarVisible bool
}

// InitializeUI creates and runs the TUI application
func InitializeUI(workerURL string) {
	state := &AppState{
		app:            tview.NewApplication(),
		sidebarVisible: true,
		agent:          agent.NewCodingAgentCloudFlare(workerURL),
	}

	state.buildUI()
	state.setupGlobalShortcuts()
	state.loadSessionList()

	if err := state.app.SetRoot(state.pages, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}

// buildUI constructs all UI components
func (s *AppState) buildUI() {
	// Create pages container (for main view and modals)
	s.pages = tview.NewPages()

	// Build main layout
	s.buildMainLayout()

	// Add main page
	s.pages.AddPage("main", s.mainFlex, true, true)
}

// buildMainLayout creates the main flex layout with sidebar, chat, and status bar
func (s *AppState) buildMainLayout() {
	// === Sidebar ===
	s.sidebar = tview.NewList().
		ShowSecondaryText(false)
	s.sidebar.SetBorder(true).SetTitle(" Sessions ")

	// Handle session selection
	s.sidebar.SetSelectedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		s.onSessionSelect(index)
	})

	// New chat button
	newButton := tview.NewButton("[+ New Chat]").SetSelectedFunc(func() {
		s.showNewChatModal()
	})

	s.sidebarFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(s.sidebar, 0, 1, true).
		AddItem(newButton, 1, 0, false)

	// === Chat Area ===
	s.chatView = tview.NewTextView().
		SetScrollable(true).
		SetWordWrap(true).
		SetChangedFunc(func() {
			s.app.Draw()
		})
	s.chatView.SetBorder(true).SetTitle(" Chat ")

	s.inputField = tview.NewInputField().
		SetLabel("> ").
		SetFieldWidth(0).
		SetFieldBackgroundColor(tcell.ColorDefault)
	s.inputField.SetBorder(true)

	// Handle message submission
	s.inputField.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			s.onMessageSubmit()
		}
	})

	s.chatFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(s.chatView, 0, 1, false).
		AddItem(s.inputField, 3, 0, true)

	// === Status Bar ===
	s.statusBar = tview.NewTextView().
		SetText(defaultStatusText)
	s.statusBar.SetBackgroundColor(tcell.ColorDarkBlue)
	s.statusBar.SetTextColor(tcell.ColorWhite)

	// === Content Flex (sidebar + chat) ===
	s.contentFlex = tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(s.sidebarFlex, sidebarWidth, 0, false).
		AddItem(s.chatFlex, 0, 1, true)

	// === Main Flex (content + status bar) ===
	s.mainFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(s.contentFlex, 0, 1, true).
		AddItem(s.statusBar, 1, 0, false)
}

// setupGlobalShortcuts configures keyboard shortcuts
func (s *AppState) setupGlobalShortcuts() {
	s.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlS:
			s.toggleSidebar()
			return nil
		case tcell.KeyCtrlN:
			s.showNewChatModal()
			return nil
		case tcell.KeyCtrlQ:
			s.app.Stop()
			return nil
		case tcell.KeyTab:
			s.cycleFocus()
			return nil
		case tcell.KeyEsc:
			// Close modal if open, otherwise focus input
			if s.pages.HasPage("modal") {
				s.pages.RemovePage("modal")
			}
			s.app.SetFocus(s.inputField)
			return nil
		}
		return event
	})
}

// loadSessionList loads sessions from file and populates sidebar
func (s *AppState) loadSessionList() {
	sessions, err := session.LoadSessions()
	if err != nil {
		s.showError(fmt.Sprintf("Failed to load sessions: %v", err))
		return
	}

	s.sessions = sessions
	s.sidebar.Clear()

	for _, sessionID := range sessions {
		truncated := truncateSessionID(sessionID)
		s.sidebar.AddItem(truncated, "", 0, nil)
	}
}

// toggleSidebar shows/hides the sidebar
func (s *AppState) toggleSidebar() {
	if s.sidebarVisible {
		s.contentFlex.RemoveItem(s.sidebarFlex)
	} else {
		// Re-add sidebar at the beginning
		s.contentFlex.Clear()
		s.contentFlex.AddItem(s.sidebarFlex, sidebarWidth, 0, false)
		s.contentFlex.AddItem(s.chatFlex, 0, 1, true)
	}
	s.sidebarVisible = !s.sidebarVisible
}

// cycleFocus switches focus between input and sidebar
func (s *AppState) cycleFocus() {
	if !s.sidebarVisible {
		return
	}

	if s.inputField.HasFocus() {
		s.app.SetFocus(s.sidebar)
	} else {
		s.app.SetFocus(s.inputField)
	}
}

// showNewChatModal displays the repository URL input modal
func (s *AppState) showNewChatModal() {
	var repoURL string

	form := tview.NewForm().
		AddInputField("Repository URL", "", 30, nil, func(text string) {
			repoURL = text
		}).
		AddButton("Create", func() {
			if repoURL != "" {
				s.createNewSession(repoURL)
			}
			s.pages.RemovePage("modal")
			s.app.SetFocus(s.inputField)
		}).
		AddButton("Cancel", func() {
			s.pages.RemovePage("modal")
			s.app.SetFocus(s.inputField)
		})

	form.SetBorder(true).SetTitle(" New Chat ").SetTitleAlign(tview.AlignCenter)

	// Center the modal
	modal := s.createCenteredModal(form, 60, 9)
	s.pages.AddPage("modal", modal, true, true)
	s.app.SetFocus(form)
}

// createCenteredModal wraps a primitive in a centered flex layout
func (s *AppState) createCenteredModal(p tview.Primitive, width, height int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
}

// createNewSession creates a new agent session
func (s *AppState) createNewSession(repoURL string) {
	sessionID := session.GenerateSessionID()

	// Save to file
	if err := session.SaveSession(sessionID); err != nil {
		s.showError(fmt.Sprintf("Failed to save session: %v", err))
		return
	}

	// Create agent session
	agentSession, err := s.agent.StartSession(sessionID, repoURL)
	if err != nil {
		s.showError(fmt.Sprintf("Failed to start session: %v", err))
		return
	}

	// Update state
	s.sessions = append(s.sessions, sessionID)
	s.currentSession = agentSession

	// Update sidebar
	truncated := truncateSessionID(sessionID)
	s.sidebar.AddItem(truncated, "", 0, nil)
	s.sidebar.SetCurrentItem(s.sidebar.GetItemCount() - 1)

	// Clear chat view for new session
	s.chatView.Clear()
	s.chatView.SetTitle(fmt.Sprintf(" Chat - %s ", truncated))
}

// onSessionSelect handles session selection from sidebar
func (s *AppState) onSessionSelect(index int) {
	if index < 0 || index >= len(s.sessions) {
		return
	}

	sessionID := s.sessions[index]

	// Get or create session
	agentSession, err := s.agent.GetSession(sessionID)
	if err != nil {
		s.showError(fmt.Sprintf("Failed to load session: %v", err))
		return
	}

	s.currentSession = agentSession

	// Update chat view with history
	s.chatView.Clear()
	truncated := truncateSessionID(sessionID)
	s.chatView.SetTitle(fmt.Sprintf(" Chat - %s ", truncated))

	// Display message history
	history := agentSession.GetHistory()
	for _, msg := range history {
		fmt.Fprintf(s.chatView, "%s: %s\n\n", msg.Role, msg.Content)
	}

	// Scroll to bottom
	s.chatView.ScrollToEnd()
	s.app.SetFocus(s.inputField)
}

// onMessageSubmit handles sending a message
func (s *AppState) onMessageSubmit() {
	message := s.inputField.GetText()
	if message == "" {
		return
	}

	if s.currentSession == nil {
		s.showError("No active session. Press Ctrl+N to create a new chat.")
		return
	}

	// Clear input
	s.inputField.SetText("")

	// Display user message
	fmt.Fprintf(s.chatView, "user: %s\n\n", message)
	s.chatView.ScrollToEnd()

	// Send message to agent (blocking - wait for full response)
	go func() {
		response, err := s.currentSession.SendMessage(message)
		s.app.QueueUpdateDraw(func() {
			if err != nil {
				s.showError(fmt.Sprintf("Failed to send message: %v", err))
				return
			}

			// Display assistant response
			fmt.Fprintf(s.chatView, "assistant: %s\n\n", response)
			s.chatView.ScrollToEnd()
		})
	}()
}

// showError displays an error message in the status bar
func (s *AppState) showError(msg string) {
	s.statusBar.SetText(" Error: " + msg)
	s.statusBar.SetBackgroundColor(tcell.ColorDarkRed)

	// Reset after timeout
	go func() {
		time.Sleep(errorDisplayTime)
		s.app.QueueUpdateDraw(func() {
			s.clearError()
		})
	}()
}

// clearError resets the status bar to default
func (s *AppState) clearError() {
	s.statusBar.SetText(defaultStatusText)
	s.statusBar.SetBackgroundColor(tcell.ColorDarkBlue)
}

// truncateSessionID returns a truncated version of the session ID
func truncateSessionID(sessionID string) string {
	if len(sessionID) <= 8 {
		return sessionID
	}
	return sessionID[:8] + "..."
}
