package main

import (
	"github.com/rivo/tview"
	"github.com/gdamore/tcell/v2"
	"dbos-cli/internal/view"
	"dbos-cli/internal/controller"

)
func main() {
	app := tview.NewApplication()


	table := view.InitializeTable()
	controller.SetTable(table)

	table.SetTitle("bottom")
	table.SetBorder(true)
	table.SetSelectable(true, false)

	text := tview.NewTextView().
		SetText("Press ':' to open command mode")

	// Command input field (hidden initially)
	cmd:= tview.NewInputField().
		SetLabel("Command ").
		 SetFieldWidth(0).
    SetFieldBackgroundColor(tcell.ColorBlack)
  	cmd.SetBorder(true)

	layout := tview.NewFlex().SetDirection(tview.FlexRow)

	layout.AddItem(nil, 0,1, false)
	layout.AddItem(text, 0,2, true)
	layout.AddItem(cmd, 0,1, false)

	layout.AddItem(table, 0, 7, true)
		// Handle command execution
	cmd.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			command := cmd.GetText()
			text.SetText("Executed: " + command)
  		if command == "q"{
			  app.Stop()
  		}

      if command == "wfs"{
        table.SetTitle("workflows")
      }
      if command == "steps"{
        controller.ShowSteps(table)


      }

		}

		cmd.SetText("")
		app.SetFocus(text)
	})

	// Global key handler (like Vim/k9s)
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {

		// Open command mode
		if event.Rune() == ':' {
			app.SetFocus(cmd)
			return nil
		}

		// Exit
		if event.Key() == tcell.KeyEsc {
			app.SetFocus(table)
			return nil
		}

		return event
	})


	if err:= app.SetRoot(layout, true).Run(); err != nil {
	  panic(err)

	}


}
