package version

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

var ErrNotFound = errors.New("version: not found")

type VersionInfo interface {
	GetVersion() string
	GetCreateTime() time.Time
}

type Saved struct {
	Path     string
	Version  int
	Key      versionkey.Key
	Meta     versionkey.Key
	Checksum string
	Snapshot string
	Created  time.Time
}

var _ VersionInfo = Saved{}

func (s Saved) GetVersion() string {
	return strconv.Itoa(s.Version)
}

func (s Saved) GetCreateTime() time.Time {
	return s.Created
}

type SaveParams struct {
	Path      string
	Content   string
	Step      string
	Kind      string
	Role      string
	FlowRunID int64
	Meta      versionkey.Key
}

type Params struct {
	Root         vfs.FSService
	Store        db.VersionStore
	RunContextID int64
	Context      string
	Kind         string
}

type Service interface {
	Save(p SaveParams) (Saved, error)
	Head(path string) (Saved, error)
	Versions(path string) ([]Saved, error)
	Read(path string, version int) (string, error)
	GetVersionInfo(key versionkey.Key) (VersionInfo, error)
	SaveVersionInfo(key versionkey.Key, info VersionInfo) error
	Meta() (runctx.Meta, error)
	Reconcile() error
}

type service struct {
	mu sync.Mutex
	p  Params
}

var _ Service = (*service)(nil)

func New(p Params) (Service, error) {
	if p.Root == nil {
		return nil, fmt.Errorf("version: root is required")
	}

	return &service{p: p}, nil
}
