package view
import(
	"github.com/rivo/tview"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/gdamore/tcell/v2"
	"fmt"
)

func ShowSteps(table *tview.Table,steps []dbos.StepInfo){
  table.Clear()

 	table.SetCell(0, 1, tview.NewTableCell("Step ID").
    SetExpansion(1))
  table.SetCell(0, 2, tview.NewTableCell("Step Name").
    SetExpansion(2))
  table.SetCell(0, 5, tview.NewTableCell("Output").
    SetExpansion(5))

  for i, v := range steps{

    table.SetCell(i+1, 1, tview.NewTableCell(fmt.Sprintf("%d",v.StepID)))
    table.SetCell(i+1, 2, tview.NewTableCell(v.StepName))
    table.SetCell(i+1, 5, tview.NewTableCell(v.Output.(string)))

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
