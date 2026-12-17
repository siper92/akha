package site

import (
	"fmt"
	"path/filepath"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

func HandleFlowResult(result flow.FlowResult) error {
	if result.Err != nil {
		return fmt.Errorf("%w, continue with --flow %s", result.Err, result.RunID)
	}

	for _, record := range result.History {
		utils.Info("%s: %s in %s", record.Step, record.Result.Outcome, record.Duration)
	}

	config := utils.Get()
	utils.Info("site: %s", filepath.Join(config.OutputDir, result.RunID))

	return nil
}
