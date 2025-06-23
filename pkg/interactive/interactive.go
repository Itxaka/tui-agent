package interactive

import (
	"fmt"
	"github.com/kairos-io/kairos-sdk/ghw"
	"github.com/kairos-io/kairos-sdk/types"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// InstallerState represents the current screen/state in the installer
type InstallerState int

const (
	StateWelcome InstallerState = iota
	StateSelectDisk
	StateConfirmErase
	StateInstallMenu
	StateCustomizeMenu // New: menu for optional steps
	StateAddUser       // Enter user/pass
	StateAddSSHKey     // Enter SSH key
	StateProviderOptions
	StateReview
	StateProgress
	StateResult
)

// DiskInfo holds information about a block device
type DiskInfo struct {
	Name       string
	Size       string
	Model      string
	UUID       string
	Partitions types.PartitionList
}

// InstallerModel is the Bubble Tea model for the installer
type InstallerModel struct {
	State         InstallerState
	Disks         []DiskInfo
	SelectedDisk  int
	ConfirmErase  bool
	CreateUser    bool
	Username      string
	Password      string
	AddSSHKey     bool
	SSHKeys       []string
	ProviderOpts  map[string]string
	ReviewConfirm bool
	Progress      string
	Result        string
	Branding      string // Customizable branding/logo
	Err           error

	// Add fields to InstallerModel for menu selection and completion
	CustomizeMenuIndex int  // Which item is selected in the customize menu
	UserDone           bool // User step completed
	SSHKeyDone         bool // SSH key step completed
}

// NewInstallerModel initializes the installer model
func NewInstallerModel(branding string) InstallerModel {
	return InstallerModel{
		State:    StateWelcome,
		Branding: branding,
	}
}

// Init implements Bubble Tea's Init function
func (m InstallerModel) Init() tea.Cmd {
	return detectDisksCmd
}

// detectDisksCmd is a Bubble Tea command to detect block devices
func detectDisksCmd() tea.Msg {
	disks, err := DetectDisks()
	if err != nil {
		return errMsg{err}
	}
	return disksMsg{disks}
}

type disksMsg struct{ Disks []DiskInfo }
type errMsg struct{ error }

const (
	_ = 1 << (10 * iota)
	KiB
	MiB
	GiB
	TiB
)

func DetectDisks() ([]DiskInfo, error) {
	var Disks []DiskInfo

	for _, disk := range ghw.GetDisks(ghw.NewPaths(""), nil) {
		// skip useless devices (/dev/ram, /dev/loop, /dev/sr, /dev/zram)
		if strings.HasPrefix(disk.Name, "loop") || strings.HasPrefix(disk.Name, "ram") || strings.HasPrefix(disk.Name, "sr") || strings.HasPrefix(disk.Name, "zram") {
			continue
		}
		size := float64(disk.SizeBytes) / float64(GiB)
		if size <= 0 {
			continue // skip disks with 0 size
		}
		Disks = append(Disks, DiskInfo{Name: disk.Name, Size: fmt.Sprintf("%.2f GiB", size), UUID: disk.UUID, Partitions: disk.Partitions})
	}
	return Disks, nil
}

// Update implements Bubble Tea's Update function
func (m InstallerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case disksMsg:
		m.Disks = msg.Disks
		m.State = StateSelectDisk
		return m, nil
	case errMsg:
		m.Err = msg.error
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}
		switch m.State {
		case StateWelcome:
			m.State = StateSelectDisk
			return m, nil
		case StateSelectDisk:
			if len(m.Disks) == 0 {
				return m, nil
			}
			switch msg.String() {
			case "up", "k":
				if m.SelectedDisk > 0 {
					m.SelectedDisk--
				}
			case "down", "j":
				if m.SelectedDisk < len(m.Disks)-1 {
					m.SelectedDisk++
				}
			case "enter":
				m.State = StateConfirmErase
			}
			return m, nil
		case StateConfirmErase:
			switch msg.String() {
			case "y", "Y":
				m.ConfirmErase = true
				m.State = StateInstallMenu // Go to customization menu, not directly to user
				return m, nil
			case "n", "N", "esc":
				m.State = StateSelectDisk
				return m, nil
			}
		case StateInstallMenu:
			switch msg.String() {
			case "up", "k":
				m.CreateUser = true
				return m, nil
			case "down", "j":
				m.CreateUser = false
				return m, nil
			case "enter":
				if m.CreateUser {
					m.State = StateCustomizeMenu
				} else {
					m.State = StateReview
				}
				return m, nil
			case "esc":
				m.State = StateSelectDisk
				return m, nil
			}
		case StateCustomizeMenu:
			switch msg.String() {
			case "up", "k":
				if m.CustomizeMenuIndex > 0 {
					m.CustomizeMenuIndex--
				}
			case "down", "j":
				if m.CustomizeMenuIndex < 2 {
					m.CustomizeMenuIndex++
				}
			case "enter":
				switch m.CustomizeMenuIndex {
				case 0:
					m.State = StateAddUser
				case 1:
					m.State = StateAddSSHKey
				case 2:
					m.State = StateReview
				}
			case "esc":
				m.State = StateInstallMenu
			}
		case StateAddUser:
			if m.UserDone {
				m.State = StateCustomizeMenu
				return m, nil
			}
			if m.Username == "" {
				if msg.Type == tea.KeyRunes {
					m.Username += msg.String()
					return m, nil
				}
				switch msg.String() {
				case "enter":
					if m.Username == "" {
						m.UserDone = true
						m.State = StateCustomizeMenu
						return m, nil
					}
					// Move to password input
					return m, nil
				case "backspace":
					if len(m.Username) > 0 {
						m.Username = m.Username[:len(m.Username)-1]
					}
					return m, nil
				case "esc":
					m.State = StateCustomizeMenu
					return m, nil
				}
			} else if m.Password == "" {
				if msg.Type == tea.KeyRunes {
					m.Password += msg.String()
					return m, nil
				}
				switch msg.String() {
				case "enter":
					m.UserDone = true
					m.State = StateCustomizeMenu
					return m, nil
				case "backspace":
					if len(m.Password) > 0 {
						m.Password = m.Password[:len(m.Password)-1]
					}
					return m, nil
				case "esc":
					m.Password = ""
					return m, nil
				}
			}
		case StateAddSSHKey:
			if m.SSHKeyDone {
				m.State = StateCustomizeMenu
				return m, nil
			}
			if msg.Type == tea.KeyRunes {
				input := msg.String()
				if input != "" {
					m.SSHKeys = append(m.SSHKeys, input)
				}
				return m, nil
			}
			switch msg.String() {
			case "enter":
				m.SSHKeyDone = true
				m.State = StateCustomizeMenu
				return m, nil
			case "backspace":
				if len(m.SSHKeys) > 0 {
					m.SSHKeys = m.SSHKeys[:len(m.SSHKeys)-1]
				}
				return m, nil
			case "esc":
				m.State = StateCustomizeMenu
				return m, nil
			}
		case StateProviderOptions:
			// Placeholder: skip to review for now
			m.State = StateReview
			return m, nil
		case StateReview:
			// Placeholder: skip to progress for now
			m.State = StateProgress
			return m, nil
		case StateProgress:
			// Placeholder: finish
			m.State = StateResult
			return m, nil
		}
	}
	// ...handle other states and messages...
	return m, nil
}

// View implements Bubble Tea's View function
func (m InstallerModel) View() string {
	footer := fmt.Sprintf("\nSelected disk: %s | Version: v1.0.0", func() string {
		if m.State != StateSelectDisk && len(m.Disks) > 0 && m.SelectedDisk < len(m.Disks) {
			return m.Disks[m.SelectedDisk].Name
		}
		return "-"
	}())

	var content string
	switch m.State {
	case StateWelcome:
		content = fmt.Sprintf("%s\n\nWelcome to the Kairos Installer!\nPress any key to continue...", m.Branding)
	case StateSelectDisk:
		if len(m.Disks) == 0 {
			content = "No disks found."
			break
		}
		view := "Select a disk for installation:\n"
		for i, d := range m.Disks {
			selected := " "
			if i == m.SelectedDisk {
				selected = ">"
			}
			view += fmt.Sprintf("%s %s (%s, UUID: %s)\n", selected, d.Name, d.Size, d.UUID)
			if len(d.Partitions) > 0 {
				for _, p := range d.Partitions {
					view += fmt.Sprintf("    • %s (Label: %s)\n", p.Name, p.FilesystemLabel)
				}
			} else {
				view += "    (No partitions found)\n"
			}
		}
		content = view + "\nUse arrow keys to select, enter to confirm."
	case StateConfirmErase:
		content = fmt.Sprintf(
			"WARNING: This will erase all data on %s!\nAre you sure you want to continue? (y/n)",
			m.Disks[m.SelectedDisk].Name,
		)
	case StateInstallMenu:
		menu := "How do you want to proceed?\n"
		if m.CreateUser {
			menu += "> Customize installation (set user, SSH key, provider options)\n  Install now (use defaults)\n"
		} else {
			menu += "  Customize installation (set user, SSH key, provider options)\n> Install now (use defaults)\n"
		}
		menu += "\nUse up/down to select, enter to confirm, esc to go back."
		content = menu
	case StateCustomizeMenu:
		menu := "Customize installation steps:\n\n"
		items := []struct {
			label string
			done  bool
		}{
			{"Add a user", m.UserDone},
			{"Add an SSH key", m.SSHKeyDone},
			{"Continue", false},
		}
		for i, item := range items {
			cursor := "  "
			if i == m.CustomizeMenuIndex {
				cursor = "> "
			}
			tick := ""
			if item.done {
				tick = " \033[32m✓\033[0m" // green tick
			}
			menu += fmt.Sprintf("%s%s%s\n", cursor, item.label, tick)
		}
		menu += "\nUse up/down to select, enter to confirm, esc to go back."
		content = menu
	case StateAddUser:
		if m.Username != "" && m.Password == "" {
			content = fmt.Sprintf(
				"Set up a user (optional):\n\nUsername: %s\nPassword: %s\n\nType password and press enter, or esc to go back.",
				m.Username, maskPassword(m.Password),
			)
		} else {
			content = fmt.Sprintf(
				"Set up a user (optional):\n\nUsername: %s\nPassword: %s\n\nType username and press enter, or leave blank to skip. Press esc to go back.",
				m.Username, maskPassword(m.Password),
			)
		}
	case StateAddSSHKey:
		content = fmt.Sprintf(
			"Set up an SSH key from GitHub or GitLab (optional):\n\nCurrent: %s\n\nType github:USERNAME or gitlab:USERNAME and press enter, or leave blank to skip. Press esc to go back.",
			strings.Join(m.SSHKeys, ", "),
		)
	case StateProviderOptions:
		content = "Provider options (optional):\n\n(Provider options UI placeholder)\n\nPress enter to continue, esc to go back."
	case StateReview:
		content = "Review your choices:\n\n(Review UI placeholder)\n\nPress enter to start installation, esc to go back."
	case StateProgress:
		content = "Installing... (progress UI placeholder)"
	case StateResult:
		content = "Installation complete! (result UI placeholder)"
	default:
		// ...existing code for other states...
		content = m.ViewWithoutFooter() // fallback or call the rest of the view logic
	}

	// Print enough newlines to push the footer to the bottom (simple approach)
	lines := strings.Count(content, "\n")
	termHeight := 24 // default, can be made dynamic
	if lines < termHeight-2 {
		content += strings.Repeat("\n", termHeight-2-lines)
	}
	return content + footer
}

// Optionally, you can refactor the rest of the view logic into ViewWithoutFooter if needed.
// ...existing code...

// maskPassword masks the password for display
func maskPassword(pw string) string {
	if len(pw) == 0 {
		return ""
	}
	return strings.Repeat("*", len(pw))
}

// RunInstaller runs the interactive installer
func RunInstaller(branding string) error {
	p := tea.NewProgram(NewInstallerModel(branding), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
