package view

import(
	"github.com/rivo/tview"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"fmt"
	"github.com/gdamore/tcell/v2"
)

func InitializeTable()*tview.Table{

	table := tview.NewTable()
	return table
}


func ShowWorkflows(table *tview.Table,workflows []dbos.WorkflowStatus){

	table.SetTitle("bottom")
	table.SetBorder(true)
	table.SetSelectable(true, false)

 	table.SetCell(0, 0, tview.NewTableCell("No.").
    SetExpansion(1))
  table.SetCell(0, 1, tview.NewTableCell("Workflow Id").
    SetExpansion(2))
  table.SetCell(0, 2, tview.NewTableCell("Type").
    SetExpansion(3))
  table.SetCell(0, 2, tview.NewTableCell("Status").
    SetExpansion(4))

  for i, v := range workflows {

    name := v.Name
    table.SetCell(i+1, 0, tview.NewTableCell(fmt.Sprintf("%d", i)))
    table.SetCell(i+1, 1, tview.NewTableCell(v.ID))
    table.SetCell(i+1, 2, tview.NewTableCell(name))
    table.SetCell(i+1, 3, tview.NewTableCell(string(v.Status)))

  }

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


}
