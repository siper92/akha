package flow

import (
	"fmt"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/parse"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

func DefaultTaskSchema() map[string]any {
	text := map[string]any{"type": "string"}
	return ToObject(map[string]any{
		"stories": map[string]any{
			"type": "array",
			"items": ToObject(map[string]any{
				"story_name":       text,
				"story_definition": text,
				"story_aim":        text,
				"tasks": map[string]any{
					"type": "array",
					"items": ToObject(map[string]any{
						"task_name":       text,
						"task_definition": text,
					}, "task_name", "task_definition")},
			}, "story_name", "story_definition", "story_aim", "tasks")},
	}, "stories")
}

func TestFormatExtractFromMD(t *testing.T) {
	schemaDef := DefaultTaskSchema()
	mdDef, err := parse.Parse(fmt.Sprintf(`
# @id: test1
# @answers
## @format
%sjson
{
  "stories": [
    {
      "story_name": "",
      "story_definition": "",
      "story_aim": "",
      "tasks": [
        {
          "task_name": "",
          "task_definition": ""
        }
      ]
    }
  ]
}
%s`, "```", "```"))
	taskFormat, err := ExtractSchemaFromDefinition(mdDef, nil)
	if err != nil {
		t.Fatalf("failed to parse markdown: %v", err)
	}

	if !utils.DeepCompareObjects(schemaDef, taskFormat) {
		t.Fatalf("task schema does not match expected format")
	}

	mdDef, err = parse.Parse(fmt.Sprintf(`
	# @id: test1
	# @answers
	## @format
	%sjson
	%s`, "```", "```"))
	taskFormat, err = ExtractSchemaFromDefinition(mdDef, nil)
	if err != nil || taskFormat != nil {
		t.Fatalf("failed to parse markdown format should be empty")
	}

	mdDef, err = parse.Parse(fmt.Sprintf(`
# @id: test1
# @answers
## @format
%s
{
  "stories": [
    {
    }
  ]
}
%s`, "```", "```"))
	taskFormat, err = ExtractSchemaFromDefinition(mdDef, nil)
	if err != nil || taskFormat != nil {
		t.Fatalf("failed to parse markdown format should be empty")
	}

}
