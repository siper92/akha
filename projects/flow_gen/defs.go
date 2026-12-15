package flow_gen

import (
	_ "embed"
)

//go:embed _defs/db/schema.sql
var Schema string

//
////go:embed _defs/flow.yaml
//var FlowDef string
