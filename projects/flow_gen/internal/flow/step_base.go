package flow

const (
	ErrorStepID StepID = "error"
	FinalStepID StepID = "final"
)

func GetNextStepID(
	currentStep StepID,
	outcome Outcome,
	stepGraph StepGraph,
) StepID {
	if stepGraph != nil {
		if t, ok := stepGraph[currentStep][outcome]; !ok {
			return ErrorStepID
		} else {
			return t.Next
		}
	}

	return ErrorStepID
}
