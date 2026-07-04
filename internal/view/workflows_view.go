package view

import (
	"fmt"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func InitializeTable() *tview.Table {
	table := tview.NewTable()
	return table
}

func ShowWorkflows(table *tview.Table, workflows []dbos.WorkflowStatus, onSelectWorkflow func(workflowID string), onForkWorkflow func(workflowID string), onCancelWorkflow func(workflowID string), onResumeWorkflow func(workflowID string)) {
	table.Clear()
	table.SetFixed(1, 0)
	table.SetSelectable(true, true)

	headers := []string{"No.", "Workflow ID", "Type / Name", "Status", "Created At", "Updated At", "Deduplication ID", "Queue Name", "Authenticated User"}
	for col, h := range headers {
		cell := tview.NewTableCell(h).
			SetTextColor(tcell.ColorYellow).
			SetSelectable(false)
		table.SetCell(0, col, cell)
	}

	for i, v := range workflows {
		row := i + 1
		table.SetCell(row, 0, tview.NewTableCell(fmt.Sprintf("%d", row)))
		table.SetCell(row, 1, tview.NewTableCell(v.ID))
		table.SetCell(row, 2, tview.NewTableCell(v.Name))
		table.SetCell(row, 3, tview.NewTableCell(string(v.Status)))
		table.SetCell(row, 4, tview.NewTableCell(v.CreatedAt.Format("2006-01-02 15:04:05")))
		table.SetCell(row, 5, tview.NewTableCell(v.UpdatedAt.Format("2006-01-02 15:04:05")))
		table.SetCell(row, 6, tview.NewTableCell(v.DeduplicationID))
		table.SetCell(row, 7, tview.NewTableCell(v.QueueName))
		table.SetCell(row, 8, tview.NewTableCell(v.AuthenticatedUser))
	}

	if len(workflows) > 0 {
		table.Select(1, 0)
	}

	table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		row, col := table.GetSelection()

		switch event.Key() {
		case tcell.KeyEnter:
			if row > 0 && row < table.GetRowCount() {
				workflowID := table.GetCell(row, 1).Text
				onSelectWorkflow(workflowID)
			}
			return nil
		}

		switch event.Rune() {
		case 'f':
			if row > 0 && row < table.GetRowCount() {
				workflowID := table.GetCell(row, 1).Text
				onForkWorkflow(workflowID)
			}
			return nil

		case 'c':
			if row > 0 && row < table.GetRowCount() {
				workflowID := table.GetCell(row, 1).Text
				onCancelWorkflow(workflowID)
			}
			return nil

		case 'r':
			if row > 0 && row < table.GetRowCount() {
				workflowID := table.GetCell(row, 1).Text
				onResumeWorkflow(workflowID)
			}
			return nil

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

		case 'h':
			if col > 0 {
				table.Select(row, col-1)
			}
			return nil

		case 'l':
			if col < table.GetColumnCount()-1 {
				table.Select(row, col+1)
			}
			return nil
		}

		return event
	})
}
