package data

import (
	dbosClient "dbos-cli/internal/dbos"

	"fmt"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

func GetSteps(workflowID string) ([]dbos.StepInfo, error) {
  cntx, err := dbosClient.Get()
  if err != nil {
    return nil, fmt.Errorf("error while creating client: %w", err)
  }
  steps, err := dbos.GetWorkflowSteps(*cntx, workflowID)
  if err != nil {
    return nil, fmt.Errorf("error while getting steps: %w", err)
  }

  return steps, nil
}
