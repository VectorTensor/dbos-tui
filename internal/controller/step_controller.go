package controller



import (
	"dbos-cli/internal/dbos/data"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

func GetSteps(workflowID string) ([]dbos.StepInfo, error) {
  return data.GetSteps(workflowID)
}
