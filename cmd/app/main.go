package main

import (
	"github.com/rivo/tview"
	"github.com/gdamore/tcell/v2"
	"dbos-cli/internal/dbos/data"
	"fmt"

)
func main() {
	app := tview.NewApplication()


	table := tview.NewTable()

	table.SetTitle("bottom")
	table.SetBorder(true)
	table.SetSelectable(true, false)

 	table.SetCell(0, 0, tview.NewTableCell("ID").
    SetExpansion(1))
  table.SetCell(0, 1, tview.NewTableCell("Name").
    SetExpansion(2))
  table.SetCell(0, 2, tview.NewTableCell("Status").
    SetExpansion(3))

  workflows := data.GetWorkflows()
  for i, v := range workflows {

    name := v.Name
    table.SetCell(1, 0, tview.NewTableCell(fmt.Sprintf("%d", i)))
    table.SetCell(1, 1, tview.NewTableCell(name))
    table.SetCell(1, 2, tview.NewTableCell(string(v.Status)))

  }

  // table.SetCell(2, 0, tview.NewTableCell("2"))
  // table.SetCell(2, 1, tview.NewTableCell("Pod-B"))
  // table.SetCell(2, 2, tview.NewTableCell("Error"))



	table.Select(1,0)
  table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
    row, col := table.GetSelection()

    switch event.Rune() {
    case 'j':
        if row < table.GetRowCount()-1 {
            table.Select(row+1, col)
        }
        return nil

    case 'k':
        if row > 1 {
            table.Select(row-1, col)
        }
        return nil
    }

    return event
  })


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
