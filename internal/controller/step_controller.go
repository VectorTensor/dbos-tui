package controller



import (
	"dbos-cli/internal/dbos/data"
	"dbos-cli/internal/view"
	"github.com/rivo/tview"
)

func ShowSteps(table *tview.Table ){

  steps := data.GetSteps()

  view.ShowSteps(table, steps)


}
