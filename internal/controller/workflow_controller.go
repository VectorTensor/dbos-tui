package controller

import (
	"dbos-cli/internal/dbos/data"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

func GetWorkflows() []dbos.WorkflowStatus {
  return data.GetWorkflows()
}
