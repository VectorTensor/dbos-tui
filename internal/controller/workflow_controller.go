package controller

import (
	"dbos-cli/internal/dbos/data"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

func GetWorkflows() []dbos.WorkflowStatus {
  return data.GetWorkflows()
}

func ForkWorkflow(originalWorkflowID string, startStep int) (string, error) {
	return data.ForkWorkflow(originalWorkflowID, startStep)
}

func CancelWorkflow(workflowID string) error {
	return data.CancelWorkflow(workflowID)
}

func ResumeWorkflow(workflowID string) error {
	return data.ResumeWorkflow(workflowID)
}


