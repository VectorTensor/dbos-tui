package controller

import (
	"dbos-cli/internal/dbos/data"
	"dbos-cli/internal/view"
	"github.com/rivo/tview"
)

func SetTable(table *tview.Table ){
  workflows := data.GetWorkflows()

  view.ShowWorkflows(table, workflows)

}
