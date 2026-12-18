package site

import (
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

func HandleFlowResult(result flow.FlowResult) error {
	for _, record := range result.History {
		utils.Info("%s: %s in %s", record.Step, record.Result.Outcome, record.Duration)
	}

	return result.Err
}
