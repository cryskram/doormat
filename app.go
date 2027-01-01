package main

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	maxIdle   = 5 * time.Minute
	textWidth = 76
)

// The sixteen base colours follow the visitor's own theme.
var (
	bold   = lipgloss.NewStyle().Bold(true)
	faint  = lipgloss.NewStyle().Faint(true)
	accent = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Cyan)
	green  = lipgloss.NewStyle().Foreground(lipgloss.Green)
	red    = lipgloss.NewStyle().Foreground(lipgloss.Red)
)

type page int

const (
	home page = iota
	projects
	about
	guestbook
	signing
)

var menu = []struct {
	page  page
	title string
}{{projects, "projects"}, {about, "about"}, {guestbook, "guestbook"}}

type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(10*time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

// app is one visitor's screen.
type app struct {
	site *Site
	id   string // the key the visitor proved, empty without one

	page          page
	cursor        int
	width, height int
	body          viewport.Model
	name, message textinput.Model
	signed        bool
	note          string
	started       time.Time
	lastKey       time.Time
}

func newApp(site *Site, id, user string) app {
	a := app{
		site: site, id: id, width: 80, height: 24, started: time.Now(), lastKey: time.Now(),
		body: viewport.New(), name: newInput(maxName), message: newInput(maxMessage),
		signed: id != "" && site.book.Signed(id),
	}
	a.name.SetValue(clean(user, maxName))
	a.resize()
	return a
}

func newInput(limit int) textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.CharLimit = limit
	in.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Shape: tea.CursorBlock}})
	in.KeyMap.Paste.SetEnabled(false) // would read the server's clipboard; terminal paste still works
	return in
}

func (a app) Init() tea.Cmd { return tick() }

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.resize()
		return a, nil
	case tickMsg:
		// Leaving just before the connection is cut gives visitors their screen back.
		if time.Since(a.lastKey) > maxIdle || time.Since(a.started) > maxVisit-time.Minute {
			return a, tea.Quit
		}
		a.fill()
		return a, tick()
	case tea.PasteMsg:
		a.lastKey = time.Now()
		if a.page == signing {
			return a.typing(msg)
		}
		return a, nil
	case tea.KeyPressMsg:
		a.lastKey = time.Now()
		return a.press(msg)
	}
	if a.page == signing {
		return a.typing(msg)
	}
	return a, nil
}

func (a app) press(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		return a, tea.Quit
	}

	if a.page == signing {
		switch k {
		case "esc":
			a.open(guestbook)
			return a, nil
		case "tab", "shift+tab", "up", "down":
			return a, a.switchField()
		case "enter":
			if a.name.Focused() {
				return a, a.switchField()
			}
			a.submit()
			return a, nil
		}
		return a.typing(msg)
	}

	switch k {
	case "q":
		return a, tea.Quit
	case "esc", "left", "h", "backspace":
		a.open(home)
		return a, nil
	}

	if a.page == home {
		switch k {
		case "up", "k":
			a.cursor = max(a.cursor-1, 0)
		case "down", "j":
			a.cursor = min(a.cursor+1, len(menu)-1)
		case "enter", "right", "l", "space":
			a.open(menu[a.cursor].page)
		}
		return a, nil
	}

	if a.page == guestbook && k == "s" && a.canSign() {
		a.page, a.note = signing, ""
		a.message.Blur()
		return a, a.name.Focus()
	}
	var cmd tea.Cmd
	a.body, cmd = a.body.Update(msg)
	return a, cmd
}

func (a app) typing(msg tea.Msg) (tea.Model, tea.Cmd) {
	var first, second tea.Cmd
	a.name, first = a.name.Update(msg)
	a.message, second = a.message.Update(msg)
	return a, tea.Batch(first, second)
}

func (a *app) switchField() tea.Cmd {
	if a.name.Focused() {
		a.name.Blur()
		return a.message.Focus()
	}
	a.message.Blur()
	return a.name.Focus()
}

func (a app) canSign() bool { return a.id != "" && !a.signed }

func (a *app) submit() {
	err := a.site.book.Sign(a.id, a.name.Value(), a.message.Value())
	switch {
	case err == nil:
		a.signed = true
		a.open(guestbook)
		a.note = "Thank you. It shows up here once I've read it."
	case errors.Is(err, errEmpty), errors.Is(err, errFull), errors.Is(err, errSigned):
		a.note = "Not saved: " + err.Error() + "."
	default:
		log.Printf("guestbook: %v", err)
		a.note = "Not saved: something went wrong on my side."
	}
}

func (a *app) open(p page) {
	a.page, a.note = p, ""
	a.fill()
	a.body.GotoTop()
}

func (a *app) resize() {
	a.body.SetWidth(max(a.width-2, 1))
	a.body.SetHeight(max(a.height-5, 1))
	field := max(min(a.width-12, maxMessage+1), 1)
	a.name.SetWidth(field)
	a.message.SetWidth(field)
	a.fill()
}

// fill puts the current page's text into the scrolling area and keeps the position.
func (a *app) fill() {
	wrap := lipgloss.NewStyle().Width(min(a.body.Width(), textWidth))
	var parts []string
	switch a.page {
	case projects:
		for _, p := range work {
			title := bold.Render(p.name)
			if p.monitor != "" {
				title += "  " + a.mark(p.monitor)
			}
			parts = append(parts, title, wrap.Render(p.summary))
			if p.link != "" {
				parts = append(parts, faint.Render(p.link))
			}
			parts = append(parts, "")
		}
	case about:
		parts = append(parts, wrap.Render(aboutText))
	case guestbook:
		entries := a.site.Entries()
		if len(entries) == 0 {
			parts = append(parts, "Nobody has signed yet. The first line is free.")
		}
		for _, e := range entries {
			parts = append(parts, wrap.Render(e.Message), faint.Render(e.Name+", "+e.At.Format("2 Jan 2006")), "")
		}
	}
	a.body.SetContent(strings.Join(parts, "\n"))
}

func (a app) mark(monitor string) string {
	switch a.site.status.Of(monitor) {
	case "up":
		return green.Render("●") + " up"
	case "down":
		return red.Render("●") + " down"
	}
	return faint.Render("○ unknown")
}

func (a app) View() tea.View {
	var body, help string
	switch a.page {
	case home:
		body, help = a.homeView(), "↑↓ move   enter open   q leave"
	case signing:
		body, help = a.signView(), "tab switch   enter next   esc back"
	default:
		body, help = a.body.View(), "↑↓ scroll   esc back   q leave"
		if a.page == guestbook {
			switch {
			case a.canSign():
				help = "s sign   " + help
			case a.id == "":
				help += "   to sign, connect with an SSH key"
			default:
				help += "   this key has already signed"
			}
		}
	}
	if a.note != "" {
		help = a.note
	}
	title := accent.Render("vageesh") + faint.Render(" · backend & infra")
	if a.page != home {
		title = accent.Render("vageesh") + faint.Render(" / "+a.pageName())
	}

	v := tea.NewView(lipgloss.NewStyle().MaxWidth(a.width).MaxHeight(a.height).Render(
		lipgloss.NewStyle().PaddingLeft(1).Render(title + "\n\n" + body + "\n\n" + faint.Render(help))))
	v.AltScreen = true
	v.WindowTitle = "vageesh.in"
	return v
}

func (a app) pageName() string {
	if a.page == signing {
		return "guestbook / sign"
	}
	for _, m := range menu {
		if m.page == a.page {
			return m.title
		}
	}
	return ""
}

func (a app) homeView() string {
	latest := "nobody has signed yet"
	if entries := a.site.Entries(); len(entries) > 0 {
		latest = fmt.Sprintf("\"%s\" - %s", entries[0].Message, entries[0].Name)
	}
	previews := []string{
		"nightjar " + a.mark("nightjar") + "   commitfm " + a.mark("commitfm"),
		"who built this, and with what",
		latest,
	}
	var b strings.Builder
	for i, m := range menu {
		row := fmt.Sprintf("  %-12s", m.title)
		if i == a.cursor {
			row = accent.Render(fmt.Sprintf("> %-12s", m.title))
		}
		b.WriteString(row + previews[i] + "\n")
	}
	b.WriteString("\n" + faint.Render("bots turned away today: "+thousands(a.site.bots.Today())))
	return b.String()
}

func (a app) signView() string {
	return "name      " + a.name.View() + "\nmessage   " + a.message.View() +
		"\n\n" + faint.Render(fmt.Sprintf("Up to %d characters, one entry per key.", maxMessage))
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
