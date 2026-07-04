package view

import (
	"encoding/json"
	"fmt"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func ShowSteps(
	table *tview.Table,
	steps []dbos.StepInfo,
	onSelectStep func(step dbos.StepInfo),
	onBack func(),
	onForkStep func(step dbos.StepInfo),
) {
	table.Clear()
	table.SetFixed(1, 0)
	table.SetSelectable(true, true)

	headers := []string{"Step ID", "Step Name", "Started At", "Completed At", "Duration", "Error", "Output Preview"}
	for col, h := range headers {
		cell := tview.NewTableCell(h).
			SetTextColor(tcell.ColorYellow).
			SetSelectable(false)
		table.SetCell(0, col, cell)
	}

	for i, s := range steps {
		row := i + 1
		table.SetCell(row, 0, tview.NewTableCell(fmt.Sprintf("%d", s.StepID)))
		table.SetCell(row, 1, tview.NewTableCell(s.StepName))
		table.SetCell(row, 2, tview.NewTableCell(s.StartedAt.Format("2006-01-02 15:04:05")))
		table.SetCell(row, 3, tview.NewTableCell(s.CompletedAt.Format("2006-01-02 15:04:05")))

		durationStr := ""
		if !s.CompletedAt.IsZero() && !s.StartedAt.IsZero() {
			durationStr = s.CompletedAt.Sub(s.StartedAt).String()
		}
		table.SetCell(row, 4, tview.NewTableCell(durationStr))

		errStr := ""
		if s.Error != nil {
			errStr = s.Error.Error()
		}
		table.SetCell(row, 5, tview.NewTableCell(errStr))

		outStr := ""
		if s.Output != nil {
			outStr = fmt.Sprintf("%v", s.Output)
			if len(outStr) > 50 {
				outStr = outStr[:47] + "..."
			}
		}
		table.SetCell(row, 6, tview.NewTableCell(outStr))
	}

	if len(steps) > 0 {
		table.Select(1, 0)
	}

	table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		row, col := table.GetSelection()

		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyBackspace || event.Key() == tcell.KeyBackspace2 {
			onBack()
			return nil
		}

		switch event.Rune() {
		case 'f':
			if row > 0 && row <= len(steps) {
				onForkStep(steps[row-1])
			}
			return nil
		case 'u':
			onBack()
			return nil
		case 'd':
			if row > 0 && row <= len(steps) {
				onSelectStep(steps[row-1])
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

func FormatStepDetail(step dbos.StepInfo) string {
	var outputStr string
	if step.Output != nil {
		indentJSON, err := json.MarshalIndent(step.Output, "", "  ")
		if err == nil {
			outputStr = string(indentJSON)
		} else {
			outputStr = fmt.Sprintf("%+v", step.Output)
		}
	} else {
		outputStr = "<nil>"
	}

	var errStr string
	if step.Error != nil {
		errStr = step.Error.Error()
	} else {
		errStr = "None"
	}

	durationStr := "N/A"
	if !step.CompletedAt.IsZero() && !step.StartedAt.IsZero() {
		durationStr = step.CompletedAt.Sub(step.StartedAt).String()
	}

	return fmt.Sprintf(`--- Step Detail ---
Step ID:      %d
Step Name:    %s
Started At:   %s
Completed At: %s
Duration:     %s
Error:        %s

--- Step Output ---
%s`,
		step.StepID,
		step.StepName,
		step.StartedAt.Format("2006-01-02 15:04:05"),
		step.CompletedAt.Format("2006-01-02 15:04:05"),
		durationStr,
		errStr,
		outputStr,
	)
}
