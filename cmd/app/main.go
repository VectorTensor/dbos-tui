package main

import (
	"dbos-cli/internal/controller"
	"dbos-cli/internal/view"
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
	workflowHelpText = "[Enter] View Steps | [:] Command Mode | [j/k/h/l or Arrows] Scroll & Navigate"
	stepHelpText     = "[d] View Step Detail | [Esc/Backspace/u] Back to Workflows | [:] Command Mode | [j/k/h/l or Arrows] Scroll & Navigate"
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

	loadWorkflows = func() {
		currentScreen = screenWorkflows
		text.SetText(" [yellow]Workflows[white] | " + workflowHelpText)
		table.SetTitle(" Workflows ")

		workflows := controller.GetWorkflows()
		view.ShowWorkflows(table, workflows, func(workflowID string) {
			loadSteps(workflowID)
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
