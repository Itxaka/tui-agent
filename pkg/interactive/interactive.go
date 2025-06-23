package interactive

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"github.com/kairos-io/kairos-sdk/ghw"
	"github.com/kairos-io/kairos-sdk/types"
	"github.com/rivo/tview"
	"strings"
	"time"
)

const (
	_ = 1 << (10 * iota)
	_
	_
	GiB
)

func getDisks() []*types.Disk {
	var disks []*types.Disk
	for _, disk := range ghw.GetDisks(ghw.NewPaths(""), nil) {
		if strings.HasPrefix(disk.Name, "loop") || strings.HasPrefix(disk.Name, "ram") || strings.HasPrefix(disk.Name, "sr") || strings.HasPrefix(disk.Name, "zram") {
			continue
		}
		if disk.SizeBytes <= 0 {
			continue
		}
		disks = append(disks, disk)
	}

	return disks
}

// Struct to hold install configuration
type InstallConfig struct {
	User      string
	Password  string
	SSHKey    string
	DiskIndex int
}

// State for customization
var config = &InstallConfig{DiskIndex: 0}

// Helper to get checkmark
func getCheck(filled bool) string {
	if filled {
		return " [green]✔[::-]"
	}
	return ""
}

// RunInstaller starts the interactive installer with the given title.
func RunInstaller(title string) error {
	disks := getDisks()
	app := tview.NewApplication()
	pages := tview.NewPages()

	footer := tview.NewTextView().SetDynamicColors(false)
	setFooter := func(step, controls string) {
		footer.SetText(fmt.Sprintf("Step: %s  |  Controls: %s", step, controls))
	}

	// Centering helper
	center := func(p tview.Primitive) tview.Primitive {
		return tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(
				tview.NewFlex().SetDirection(tview.FlexColumn).
					AddItem(nil, 0, 1, false).
					AddItem(p, 0, 2, true).
					AddItem(nil, 0, 1, false),
				0, 2, true,
			).
			AddItem(nil, 0, 1, false)
	}

	// Helper function for conditional text
	ifThen := func(cond bool, a, b string) string {
		if cond {
			return a
		}
		return b
	}

	// Summary page items
	var summarySummary *tview.TextView
	var summaryLayout tview.Primitive

	// Create the installation progress page components
	progressText := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	progressText.SetText("\n[::b]Preparing to install...[-]") // Initialize with text

	progressBar := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	progressBar.SetText("[yellow]" + strings.Repeat("░", 50) + "[-]") // Show empty bar

	progressStatus := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	progressStatus.SetText("\n[yellow]0%[-] complete") // Initialize percentage

	// Function to simulate installation progress
	simulateProgress := func() {
		go func() {
			installSteps := []string{
				"Preparing disk...",
				"Creating partitions...",
				"Formatting partitions...",
				"Installing base system...",
				"Configuring system...",
				"Setting up user...",
				"Installing bootloader...",
				"Finalizing installation...",
			}

			totalSteps := len(installSteps)

			for i, step := range installSteps {
				percentComplete := (i * 100) / totalSteps

				// Update the display with the current progress
				app.QueueUpdateDraw(func() {
					progressText.SetText(fmt.Sprintf("\n[::b]%s[-]", step))

					// Create a visual progress bar
					barWidth := 50
					progress := (percentComplete * barWidth) / 100
					progressBar.SetText("[green]" + strings.Repeat("█", progress) +
						"[-]" + strings.Repeat("░", barWidth-progress))

					progressStatus.SetText(fmt.Sprintf("\n[yellow]%d%%[-] complete", percentComplete))
				})

				// Wait for a bit to simulate work being done
				time.Sleep(1 * time.Second)
			}

			// Show 100% at the end
			app.QueueUpdateDraw(func() {
				progressText.SetText("\n[::b]Installation complete![-]")
				progressBar.SetText("[green]" + strings.Repeat("█", 50) + "[-]")
				progressStatus.SetText("\n[green]100%[-] complete")

				footer.SetText("Press [Enter] to exit")
			})
		}()
	}

	// Function to update the summary page content
	updateSummary := func() {
		// Create a unified summary format
		disk := disks[config.DiskIndex]
		userSet := config.User != "" && config.Password != ""
		sshSet := config.SSHKey != ""

		userStatus := ifThen(userSet, "[green]Set[-]", "[red]Not set[-]")
		sshStatus := ifThen(sshSet, "[green]Set[-]", "[red]Not set[-]")
		providerStatus := "[yellow]Not configured[-]"

		summaryText := fmt.Sprintf(
			"\n[::b]Installation Summary[::-]\n\n"+
				"[white]Disk: [yellow]%s (%.2f GiB)[-]\n\n"+
				"[white]User & Password:[-] %s%s\n"+
				"[white]SSH Keys:[-] %s%s\n"+
				"[white]Provider Options:[-] %s\n\n"+
				"[green::b]Ready to Install[::-][white]\n\n"+
				"Press [yellow]Enter[-] or select [yellow]Start Installation[-] below to begin.",
			disk.Name, float64(disk.SizeBytes)/float64(GiB),
			userStatus, getCheck(userSet),
			sshStatus, getCheck(sshSet),
			providerStatus,
		)

		// Update any active summary view
		if summarySummary != nil {
			summarySummary.SetText(summaryText)
		}
	}

	// Disk selection list
	// Add a centered title box with padding at the top
	centeredTitle := center(tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).SetText("[::b]Select a disk to install to[::-]"))
	diskList := tview.NewList()
	for _, d := range disks {
		info := fmt.Sprintf("/dev/%s (%.2f GiB)", d.Name, float64(d.SizeBytes)/float64(GiB))
		diskList.AddItem(info, "", 0, nil)
	}
	selectedDisk := 0
	diskList.SetChangedFunc(func(i int, _ string, _ string, _ rune) {
		selectedDisk = i
	})
	diskList.SetSelectedFunc(func(i int, _ string, _ string, _ rune) {
		pages.SwitchToPage("confirm")
		setFooter("Confirm Erase", "[Tab] Switch  [Enter] Select  [Esc] Back")
	})
	diskLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(centeredTitle, 5, 0, false).
		AddItem(center(diskList), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// Confirmation screen
	centeredConfirmTitle := center(tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).SetText("[::b]Confirm Disk Erase[::-]"))
	confirmText := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	confirmForm := tview.NewForm().
		AddButton("[green]Yes, erase disk[-]", func() {
			pages.SwitchToPage("installOrCustomize")
			setFooter("Installing", "[Esc] Quit")
		}).
		AddButton("[red]No, go back[-]", func() {
			pages.SwitchToPage("diskSelect")
			setFooter("Disk Selection", "[Up/Down] Select  [Enter] Next")
		})
	confirmLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(centeredConfirmTitle, 5, 0, false).
		AddItem(center(confirmText), 3, 0, false).
		AddItem(center(confirmForm), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// Install or Customize screen
	centeredChoiceTitle := center(tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).SetText("[::b]Choose installation type:[-]"))
	choiceForm := tview.NewForm().
		AddButton("Install Now", func() {
			updateSummary()
			pages.SwitchToPage("summary")
			setFooter("Review & Confirm", "[Enter] Start Install  [Esc] Back")
		}).
		AddButton("Customize", func() {
			pages.SwitchToPage("customize")
			setFooter("Customize", "[Tab] Switch  [Enter] Select  [Esc] Back")
		})
	choiceLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(centeredChoiceTitle, 5, 0, false).
		AddItem(center(choiceForm), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// Install info screen
	centeredInstallTitle := center(tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).SetText("[::b]Installation in progress...[-]"))
	installInfo := tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)

	installLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(centeredInstallTitle, 5, 0, false).
		AddItem(center(installInfo), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// --- Begin Customize Section ---
	customizeList := tview.NewList().ShowSecondaryText(false)
	customizeList.SetBorder(true).SetTitle(" Customize ")

	// updateConfigSummary is a unified function that can update either the install info or summary views
	updateConfigSummary := func(target *tview.TextView, detailed bool) {
		disk := disks[config.DiskIndex]
		userSet := config.User != "" && config.Password != ""
		sshSet := config.SSHKey != ""

		userStatus := ifThen(userSet, "[green]Set[-]", "[red]Not set[-]")
		sshStatus := ifThen(sshSet, "[green]Set[-]", "[red]Not set[-]")
		providerStatus := "[yellow]Not configured[-]"

		if detailed {
			// Detailed format for summary page
			target.SetText(fmt.Sprintf(
				"\n[::b]Current Install Configuration[::-]\n\n"+
					"Disk: [yellow]%s (%.2f GiB)[-]\n\n"+
					"[white]User[-]: %s%s\n"+
					"[white]Password[-]: %s%s\n"+
					"[white]SSH Key[-]: %s%s\n\n"+
					"[green::b]Ready to Install[::-][white]\n\n"+
					"Press [yellow]Enter[-] or select [yellow]Start Installation[-] below to begin.",
				disk.Name, float64(disk.SizeBytes)/float64(GiB),
				userStatus, getCheck(userSet),
				ifThen(userSet, "[green]Set[-]", "[red]Not set[-]"), getCheck(userSet),
				sshStatus, getCheck(sshSet),
			))
		} else {
			// Simple format for install info
			target.SetText(fmt.Sprintf(
				"[::b]Install Summary[::-]\n\nDisk: [white]%s[-]\nUser & Password: %s\nSSH Keys: %s\nProvider Options: %s\n\n[gray]Press [Esc] to go back or [Enter] to finish...[-]",
				disk.Name,
				userStatus,
				sshStatus,
				providerStatus,
			))
		}
	}

	// Wrapper function to maintain backward compatibility
	updateInstallInfo := func() {
		updateConfigSummary(installInfo, false)
	}

	updateCustomizeList := func() {
		customizeList.Clear()
		customizeList.AddItem(
			fmt.Sprintf("[::b]👤 Set the user and password for the system.%s", getCheck(config.User != "" && config.Password != "")),
			"", 0, func() {
				pages.SwitchToPage("customUser")
				setFooter("User + Password", "[Tab] Switch  [Enter] Save  [Esc] Back")
			},
		)
		customizeList.AddItem(
			fmt.Sprintf("[::b]🔑 Add SSH keys.%s", getCheck(config.SSHKey != "")),
			"", 0, func() {
				pages.SwitchToPage("customSSH")
				setFooter("SSH Keys", "[Tab] Switch  [Enter] Save  [Esc] Back")
			},
		)
		customizeList.AddItem("[gray]⚙ Provider Options.", "", 0, func() {
			pages.SwitchToPage("customProvider")
			setFooter("Provider Options", "[Esc] Back")
		})
		customizeList.AddItem("[green::b]✔ Finalize & Install.", "", 0, func() {
			updateInstallInfo()
			updateSummary()
			pages.SwitchToPage("summary")
			setFooter("Review & Confirm", "[Enter] Start Install  [Esc] Back")
		})
	}

	updateCustomizeList()

	// User + Password form page
	userForm := tview.NewForm().
		AddInputField("User", config.User, 20, nil, func(text string) { config.User = text }).
		AddPasswordField("Password", config.Password, 20, '*', func(text string) { config.Password = text }).
		AddButton("Save", func() {
			updateCustomizeList()
			pages.SwitchToPage("customize")
			setFooter("Customize", "[Up/Down] Select  [Enter] Choose  [Esc] Back")
		})
	userForm.SetBorder(true).SetTitle(" User + Password ")
	userFormPage := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(center(userForm), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// SSH Keys form page
	sshForm := tview.NewForm().
		AddInputField("SSH Keys", config.SSHKey, 40, nil, func(text string) { config.SSHKey = text }).
		AddButton("Save", func() {
			updateCustomizeList()
			pages.SwitchToPage("customize")
			setFooter("Customize", "[Up/Down] Select  [Enter] Choose  [Esc] Back")
		})
	sshForm.SetBorder(true).SetTitle(" SSH Keys ")
	sshFormPage := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(center(sshForm), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// Provider Options placeholder page
	providerText := tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignCenter).
		SetText("[gray]Provider options coming soon![-]")
	providerPage := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(center(providerText), 0, 1, true).
		AddItem(footer, 1, 0, false)

	customizeList.SetMainTextColor(tcell.ColorWhite)
	customizeList.SetSelectedBackgroundColor(tcell.ColorBlue)
	customizeList.SetSelectedTextColor(tcell.ColorYellow)

	// Customize screen
	centeredCustomizeTitle := center(tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).SetText("[::b]Customize your installation[::-]"))
	customizeScreen := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(centeredCustomizeTitle, 5, 0, false).
		AddItem(center(customizeList), 0, 1, true).
		AddItem(footer, 1, 0, false)

	// Summary page to show current config, with navigation
	summaryPage := func() tview.Primitive {
		summarySummary = tview.NewTextView().SetDynamicColors(true)
		summarySummary.SetTextAlign(tview.AlignLeft)

		// Wrapper function to maintain backward compatibility
		updateSummaryInfo := func() {
			updateConfigSummary(summarySummary, true)
		}

		// Initial update
		updateSummaryInfo()

		// Create buttons for navigation
		form := tview.NewForm().
			AddButton("Back", func() {
				pages.SwitchToPage("installOrCustomize")
				setFooter("Install or Customize", "[Tab] Switch  [Enter] Select  [Esc] Back")
			}).
			AddButton("Start Installation", func() {
				pages.SwitchToPage("installProgress")
				setFooter("Installing", "[yellow]Controls disabled until installation completes[-]")
				simulateProgress() // Start the installation simulation
			})

		form.SetButtonsAlign(tview.AlignCenter)

		summaryLayout = tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(center(summarySummary), 0, 2, false).
			AddItem(center(form), 3, 0, true).
			AddItem(footer, 1, 0, false)
		return summaryLayout
	}

	pages.AddPage("customUser", userFormPage, true, false)
	pages.AddPage("customSSH", sshFormPage, true, false)
	pages.AddPage("customProvider", providerPage, true, false)
	// --- End Customize Section ---

	// Add all pages
	pages.AddPage("diskSelect", diskLayout, true, true)
	pages.AddPage("confirm", confirmLayout, true, false)
	pages.AddPage("installOrCustomize", choiceLayout, true, false)
	pages.AddPage("installInfo", installLayout, true, false)
	pages.AddPage("customize", customizeScreen, true, false)
	pages.AddPage("summary", summaryPage(), true, false)

	// Create the installation progress page
	progressText = tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	progressText.SetText("\n[::b]Preparing to install...[-]") // Initialize with text

	progressBar = tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	progressBar.SetText("[yellow]" + strings.Repeat("░", 50) + "[-]") // Show empty bar

	progressStatus = tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true)
	progressStatus.SetText("\n[yellow]0%[-] complete") // Initialize percentage

	// Setup the progress layout
	progressLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(center(tview.NewTextView().SetTextAlign(tview.AlignCenter).SetDynamicColors(true).
			SetText("[::b]Installation in Progress[::-]")), 3, 0, false).
		//AddItem(center(progressStepView), 1, 0, false). // Added label for current step
		AddItem(center(progressText), 3, 0, false). // Increased height for better visibility
		AddItem(center(progressBar), 2, 0, false).
		AddItem(center(progressStatus), 2, 0, false).
		AddItem(nil, 0, 1, false).
		AddItem(footer, 1, 0, false)

	// Add the progress page
	pages.AddPage("installProgress", progressLayout, true, false)

	// Function to simulate installation progress
	simulateProgress = func() {
		go func() {
			installSteps := []string{
				"Preparing disk...",
				"Creating partitions...",
				"Formatting partitions...",
				"Installing base system...",
				"Configuring system...",
				"Setting up user...",
				"Installing bootloader...",
				"Finalizing installation...",
			}

			totalSteps := len(installSteps)

			for i, step := range installSteps {
				percentComplete := (i * 100) / totalSteps

				// Update the display with the current progress
				app.QueueUpdateDraw(func() {
					progressText.SetText(fmt.Sprintf("\n[::b]%s[-]", step))

					// Create a visual progress bar
					barWidth := 50
					progress := (percentComplete * barWidth) / 100
					progressBar.SetText("[green]" + strings.Repeat("█", progress) +
						"[-]" + strings.Repeat("░", barWidth-progress))

					progressStatus.SetText(fmt.Sprintf("\n[yellow]%d%%[-] complete", percentComplete))
				})

				// Wait for a bit to simulate work being done
				time.Sleep(1 * time.Second)
			}

			// Show 100% at the end
			app.QueueUpdateDraw(func() {
				progressText.SetText("\n[::b]Installation complete![-]")
				progressBar.SetText("[green]" + strings.Repeat("█", 50) + "[-]")
				progressStatus.SetText("\n[green]100%[-] complete")

				// Add a "Reboot" button when done
				rebootButton := tview.NewButton("[::b]Exit[-]")
				rebootButton.SetSelectedFunc(func() {
					app.Stop()
				})

				footer.SetText("Press [Enter] to exit")
			})

		}()
	}

	// Set initial footer
	setFooter("Disk Selection", "[Up/Down] Select  [Enter] Next")

	// Set confirmation text dynamically
	pages.ShowPage("diskSelect")
	confirmText.SetText(func() string {
		if len(disks) > 0 {
			return fmt.Sprintf("[red::b]Are you sure you want to erase %s? This cannot be undone![-]", disks[selectedDisk].Name)
		}
		return "No disk selected."
	}())

	// Set up key handling for Esc to go back
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		current, _ := pages.GetFrontPage()

		// Disable Escape key on the installation progress page
		if current == "installProgress" {
			// Only allow Enter key at the end of installation
			if event.Key() == tcell.KeyEnter && progressStatus.GetText(true) == "\n100% complete" {
				app.Stop() // Reboot the system
				return nil
			}
			return nil // Consume all keys during installation
		}

		if event.Key() == tcell.KeyEsc {
			switch current {
			case "confirm":
				pages.SwitchToPage("diskSelect")
				setFooter("Disk Selection", "[Up/Down] Select  [Enter] Next")
			case "installOrCustomize":
				pages.SwitchToPage("diskSelect")
				setFooter("Disk Selection", "[Up/Down] Select  [Enter] Next")
			case "customize":
				pages.SwitchToPage("installOrCustomize")
				setFooter("Install or Customize", "[Tab] Switch  [Enter] Select  [Esc] Back")
			case "customProvider", "customUser", "customSSH":
				pages.SwitchToPage("customize")
				setFooter("Customize", "[Up/Down] Select  [Enter] Choose  [Esc] Back")
			case "summary":
				pages.SwitchToPage("installOrCustomize")
				setFooter("Install or Customize", "[Tab] Switch  [Enter] Select  [Esc] Back")
			}
		} else if event.Key() == tcell.KeyEnter {
			if current == "summary" {
				// Start installation when Enter is pressed on the summary page
				pages.SwitchToPage("installProgress")
				setFooter("Installing", "Controls disabled until installation completes")
				simulateProgress() // Start the installation simulation
				return nil         // Consume the Enter key
			}
		}
		return event
	})

	// Set the root view
	app.SetRoot(pages, true)

	return app.Run()
}
