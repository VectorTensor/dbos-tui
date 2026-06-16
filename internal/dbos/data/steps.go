package data

import (
	dbosClient "dbos-cli/internal/dbos"

	"log"
	"fmt"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

func GetSteps()[]dbos.StepInfo{
  cntx, err := dbosClient.Get()
  if err != nil {
    log.Fatal("Error while creating client ")
  }
  steps, err := dbos.GetWorkflowSteps(*cntx,"kafka-unique-id-anime-downstream-stg-0-dbos-worker-group-3")
  if err != nil{
    log.Fatal("Error while getting steps")
    fmt.Printf("error: %s", err.Error())

  }

  return steps
}
