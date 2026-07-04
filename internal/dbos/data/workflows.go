package data

import (
	dbosClient "dbos-cli/internal/dbos"

	"log"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
)


func GetWorkflows()([]dbos.WorkflowStatus) {
  cntx, err := dbosClient.Get()
  if err != nil {
    log.Fatal("Error while creating client ")
  }
  result, err:= dbos.ListWorkflows(*cntx )

  if err != nil{
    log.Fatal("Error listing workflows")

  }

  return result
}

func ForkWorkflow(originalWorkflowID string, startStep int) (string, error) {
	cntx, err := dbosClient.Get()
	if err != nil {
		return "", err
	}
	input := dbos.ForkWorkflowInput{
		OriginalWorkflowID: originalWorkflowID,
		StartStep:          uint(startStep),
	}
	handle, err := dbos.ForkWorkflow[any](*cntx, input)
	if err != nil {
		return "", err
	}
	return handle.GetWorkflowID(), nil
}

func CancelWorkflow(workflowID string) error {
	cntx, err := dbosClient.Get()
	if err != nil {
		return err
	}
	return dbos.CancelWorkflow(*cntx, workflowID)
}

func ResumeWorkflow(workflowID string) error {
	cntx, err := dbosClient.Get()
	if err != nil {
		return err
	}
	_, err = dbos.ResumeWorkflow[any](*cntx, workflowID)
	return err
}

