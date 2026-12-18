package service

import (
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/knowledge"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

const (
	AIName        = "ai"
	OutputName    = "fs"
	CacheName     = "cache"
	DBName        = "db"
	MetricsName   = "metrics"
	VersionsName  = "versions"
	KnowledgeName = "knowledge"
	SourceMapName = "sourcemap"
)

var _ flow.ServiceProvider = (*FlowService)(nil)

type FlowService struct {
	ai        ai.Client
	output    vfs.FSService
	cache     vfs.FSService
	db        db.Store
	metrics   metrics.Service
	versions  version.Service
	knowledge knowledge.Service
	sourceMap sourcemap.Service
}

type Params struct {
	AI        ai.Client
	Output    vfs.FSService
	Cache     vfs.FSService
	DB        db.Store
	Metrics   metrics.Service
	Versions  version.Service
	Knowledge knowledge.Service
	SourceMap sourcemap.Service
}

func NewFlowService(p Params) *FlowService {
	return &FlowService{
		ai:        p.AI,
		output:    p.Output,
		cache:     p.Cache,
		db:        p.DB,
		metrics:   p.Metrics,
		versions:  p.Versions,
		knowledge: p.Knowledge,
		sourceMap: p.SourceMap,
	}
}

func (f FlowService) Service(name string) (any, bool) {
	switch name {
	case AIName:
		return f.ai, f.ai != nil
	case OutputName:
		return f.output, f.output != nil
	case CacheName:
		return f.cache, f.cache != nil
	case DBName:
		return f.db, f.db != nil
	case MetricsName:
		return f.metrics, f.metrics != nil
	case VersionsName:
		return f.versions, f.versions != nil
	case KnowledgeName:
		return f.knowledge, f.knowledge != nil
	case SourceMapName:
		return f.sourceMap, f.sourceMap != nil
	default:
		return nil, false
	}
}

func (f FlowService) AI() ai.Client { return f.ai }

func (f FlowService) Output() vfs.FSService { return f.output }

func (f FlowService) Cache() vfs.FSService { return f.cache }

func (f FlowService) DB() db.Store { return f.db }

func (f FlowService) Metrics() metrics.Service { return f.metrics }

func (f FlowService) Versions() version.Service { return f.versions }

func (f FlowService) Knowledge() knowledge.Service { return f.knowledge }

func (f FlowService) SourceMap() sourcemap.Service { return f.sourceMap }
