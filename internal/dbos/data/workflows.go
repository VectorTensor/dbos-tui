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
