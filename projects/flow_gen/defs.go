package flow_gen

import (
	_ "embed"
)

//go:embed _defs/db/schema.sql
var schema string

func GetSchema() string {
	return schema
}

//
////go:embed _defs/flow.yaml
//var FlowDef string
//func GetFlowDef() string {
//	return FlowDef
//}
