package main

import (
	"dbos-cli/internal/controller"
	"dbos-cli/internal/view"
	"fmt"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type screenState int

const (
	screenWorkflows screenState = iota
	screenSteps
	screenDetail
)

var (
	currentScreen  = screenWorkflows
	activeWorkflow = "" // Keep track of last viewed workflow ID
	activeStep     dbos.StepInfo
)

const (
	workflowHelpText = "[Enter] View Steps | [f] Fork | [c] Cancel | [r] Resume | [:] Command Mode | [j/k/h/l or Arrows] Scroll & Navigate"
	stepHelpText     = "[d] View Step Detail | [f] Fork from Step | [Esc/Backspace/u] Back to Workflows | [:] Command Mode | [j/k/h/l or Arrows] Scroll & Navigate"
	detailHelpText   = "[Esc/Backspace/u/d] Back to Steps | [j/k/Up/Down] Scroll Detail | [:] Command Mode"
)

func main() {
	app := tview.NewApplication()

	table := view.InitializeTable()
	table.SetBorder(true)

	detailView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(true)
	detailView.SetBorder(true)

	pages := tview.NewPages()
	pages.AddPage("table", table, true, true)
	pages.AddPage("detail", detailView, true, false)

	// Help / status text at top
	text := tview.NewTextView().
		SetDynamicColors(true)

	// Command input field (hidden initially)
	cmd := tview.NewInputField().
		SetLabel("Command ").
		SetFieldWidth(0).
		SetFieldBackgroundColor(tcell.ColorBlack)
	cmd.SetBorder(true)

	layout := tview.NewFlex().SetDirection(tview.FlexRow)
	layout.AddItem(text, 2, 0, false)
	layout.AddItem(cmd, 3, 0, false)
	layout.AddItem(pages, 0, 1, true)

	var loadWorkflows func()
	var loadSteps func(workflowID string)
	var showDetail func(step dbos.StepInfo)
	var showConfirmModal func(message string, onConfirm func())
	var showResultModal func(message string, onOk func())

	showConfirmModal = func(message string, onConfirm func()) {
		modal := tview.NewModal().
			SetText(message).
			AddButtons([]string{"Yes", "No"}).
			SetDoneFunc(func(buttonIndex int, buttonLabel string) {
				pages.RemovePage("forkConfirm")
				if buttonLabel == "Yes" {
					onConfirm()
				} else {
					if currentScreen == screenDetail {
						app.SetFocus(detailView)
					} else {
						app.SetFocus(table)
					}
				}
			})
		pages.AddPage("forkConfirm", modal, true, true)
		app.SetFocus(modal)
	}

	showResultModal = func(message string, onOk func()) {
		modal := tview.NewModal().
			SetText(message).
			AddButtons([]string{"OK"}).
			SetDoneFunc(func(buttonIndex int, buttonLabel string) {
				pages.RemovePage("forkResult")
				if onOk != nil {
					onOk()
				} else {
					if currentScreen == screenDetail {
						app.SetFocus(detailView)
					} else {
						app.SetFocus(table)
					}
				}
			})
		pages.AddPage("forkResult", modal, true, true)
		app.SetFocus(modal)
	}

	loadWorkflows = func() {
		currentScreen = screenWorkflows
		text.SetText(" [yellow]Workflows[white] | " + workflowHelpText)
		table.SetTitle(" Workflows ")

		workflows := controller.GetWorkflows()
		view.ShowWorkflows(table, workflows, func(workflowID string) {
			loadSteps(workflowID)
		}, func(workflowID string) {
			showConfirmModal(fmt.Sprintf("Are you sure you want to fork workflow\n%s\nfrom the first step?", workflowID), func() {
				newID, err := controller.ForkWorkflow(workflowID, 0)
				if err != nil {
					showResultModal(fmt.Sprintf("Failed to fork workflow:\n%s", err.Error()), nil)
				} else {
					showResultModal(fmt.Sprintf("Workflow successfully forked!\n\nNew Workflow ID:\n%s", newID), func() {
						loadWorkflows()
					})
				}
			})
		}, func(workflowID string) {
			showConfirmModal(fmt.Sprintf("Are you sure you want to cancel workflow\n%s?", workflowID), func() {
				err := controller.CancelWorkflow(workflowID)
				if err != nil {
					showResultModal(fmt.Sprintf("Failed to cancel workflow:\n%s", err.Error()), nil)
				} else {
					showResultModal(fmt.Sprintf("Workflow successfully cancelled!\n\nWorkflow ID:\n%s", workflowID), func() {
						loadWorkflows()
					})
				}
			})
		}, func(workflowID string) {
			showConfirmModal(fmt.Sprintf("Are you sure you want to resume workflow\n%s?", workflowID), func() {
				err := controller.ResumeWorkflow(workflowID)
				if err != nil {
					showResultModal(fmt.Sprintf("Failed to resume workflow:\n%s", err.Error()), nil)
				} else {
					showResultModal(fmt.Sprintf("Workflow successfully resumed!\n\nWorkflow ID:\n%s", workflowID), func() {
						loadWorkflows()
					})
				}
			})
		})

		pages.SwitchToPage("table")
		app.SetFocus(table)
	}

	loadSteps = func(workflowID string) {
		currentScreen = screenSteps
		activeWorkflow = workflowID
		text.SetText(" [yellow]Steps[white] | " + stepHelpText)
		table.SetTitle(" Steps of Workflow: " + workflowID + " ")

		steps, err := controller.GetSteps(workflowID)
		if err != nil {
			text.SetText(" [red]Error loading steps: " + err.Error())
			return
		}

		view.ShowSteps(table, steps, func(step dbos.StepInfo) {
			showDetail(step)
		}, func() {
			loadWorkflows()
		}, func(step dbos.StepInfo) {
			showConfirmModal(fmt.Sprintf("Are you sure you want to fork workflow\n%s\nstarting from step %d (%s)?", workflowID, step.StepID, step.StepName), func() {
				newID, err := controller.ForkWorkflow(workflowID, step.StepID)
				if err != nil {
					showResultModal(fmt.Sprintf("Failed to fork workflow:\n%s", err.Error()), nil)
				} else {
					showResultModal(fmt.Sprintf("Workflow successfully forked!\n\nNew Workflow ID:\n%s", newID), func() {
						loadWorkflows()
					})
				}
			})
		})

		pages.SwitchToPage("table")
		app.SetFocus(table)
	}

	showDetail = func(step dbos.StepInfo) {
		currentScreen = screenDetail
		activeStep = step
		text.SetText(" [yellow]Step Detail[white] | " + detailHelpText)
		detailView.SetTitle(" Detail of Step: " + step.StepName + " ")

		detailText := view.FormatStepDetail(step)
		detailView.SetText(detailText)

		pages.SwitchToPage("detail")
		app.SetFocus(detailView)
	}

	detailView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyBackspace || event.Key() == tcell.KeyBackspace2 {
			if activeWorkflow != "" {
				loadSteps(activeWorkflow)
			} else {
				loadWorkflows()
			}
			return nil
		}

		switch event.Rune() {
		case 'u', 'd':
			if activeWorkflow != "" {
				loadSteps(activeWorkflow)
			} else {
				loadWorkflows()
			}
			return nil
		}

		return event
	})

	cmd.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			command := cmd.GetText()
			if command == "q" {
				app.Stop()
				return
			}
			if command == "wfs" {
				loadWorkflows()
			}
		}

		cmd.SetText("")
		// refocus the correct view
		if currentScreen == screenDetail {
			app.SetFocus(detailView)
		} else {
			app.SetFocus(table)
		}
	})

	// Global key handler
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Open command mode
		if event.Rune() == ':' {
			app.SetFocus(cmd)
			return nil
		}

		// Exit command mode / refocus main view if Esc pressed in command field
		if event.Key() == tcell.KeyEsc {
			if app.GetFocus() == cmd {
				if currentScreen == screenDetail {
					app.SetFocus(detailView)
				} else {
					app.SetFocus(table)
				}
				return nil
			}
		}

		return event
	})

	// Initial load
	loadWorkflows()

	if err := app.SetRoot(layout, true).Run(); err != nil {
		panic(err)
	}
}
