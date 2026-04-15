// Copyright (c) 2015-2024 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package cmd

// Decommission, rebalance, and pool management have been removed.
// This file provides minimal stubs for types and functions still
// referenced by the rest of the codebase.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"github.com/minio/mux"
	"github.com/minio/pkg/v3/policy"
)

// -- Error sentinels --

var (
	errDecommissionAlreadyRunning          = errors.New("decommission is already in progress")
	errDecommissionComplete                = errors.New("decommission is complete, please remove the servers from command-line")
	errRebalanceDecommissionAlreadyRunning = errors.New("Rebalance cannot be started, decommission is already in progress")
	errDecommissionRebalanceAlreadyRunning = errors.New("Decommission cannot be started, rebalance is already in progress")
)

// -- decomError type (used in admin-handler-utils.go) --

type decomError struct {
	Err string
}

func (d decomError) Error() string {
	return d.Err
}

// -- poolMeta type (used in erasure-server-pool.go) --

type PoolStatus struct {
	ID           int                  `json:"id"`
	CmdLine      string               `json:"cmdline"`
	LastUpdate   string               `json:"lastUpdate"`
	Decommission *PoolDecommissionInfo `json:"decommissionInfo,omitempty"`
}

type PoolDecommissionInfo struct {
	Complete bool `json:"complete"`
	Failed   bool `json:"failed"`
	Canceled bool `json:"canceled"`
}

type poolMeta struct {
	Version int          `json:"version"`
	Pools   []PoolStatus `json:"pools"`

	// dontSave is set when poolMeta is not ready to be saved.
	dontSave bool `json:"-"`
}

const (
	poolMetaName      = "pool.bin"
	poolMetaFormat    = 1
	poolMetaVersionV1 = 1
	poolMetaVersion   = poolMetaVersionV1
)

func newPoolMeta(z *erasureServerPools, prevMeta poolMeta) poolMeta {
	newMeta := poolMeta{}
	newMeta.Version = poolMetaVersion
	for idx := range z.serverPools {
		var existing PoolStatus
		if idx < len(prevMeta.Pools) {
			existing = prevMeta.Pools[idx]
		}
		existing.ID = idx
		newMeta.Pools = append(newMeta.Pools, existing)
	}
	return newMeta
}

func (p *poolMeta) load(ctx context.Context, pool *erasureSets, pools []*erasureSets) error {
	data, err := readConfig(ctx, pool, poolMetaName)
	if err != nil {
		if errors.Is(err, errConfigNotFound) || isErrObjectNotFound(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	if len(data) <= 4 {
		return fmt.Errorf("poolMeta: no data")
	}
	switch binary.LittleEndian.Uint16(data[0:2]) {
	case poolMetaFormat:
	default:
		return fmt.Errorf("poolMeta: unknown format: %d", binary.LittleEndian.Uint16(data[0:2]))
	}
	switch binary.LittleEndian.Uint16(data[2:4]) {
	case poolMetaVersion:
	default:
		return fmt.Errorf("poolMeta: unknown version: %d", binary.LittleEndian.Uint16(data[2:4]))
	}
	// Skip the header and unmarshal the rest (msgp encoded).
	// Since decom is removed, just ignore the content and use defaults.
	return nil
}

func (p *poolMeta) validate(pools []*erasureSets) (bool, error) {
	return len(p.Pools) != len(pools), nil
}

func (p poolMeta) IsSuspended(idx int) bool {
	return false
}

func (z *erasureServerPools) Init(ctx context.Context) error {
	meta := poolMeta{}
	if err := meta.load(ctx, z.serverPools[0], z.serverPools); err != nil {
		return err
	}
	update, err := meta.validate(z.serverPools)
	if err != nil {
		return err
	}
	if update {
		newMeta := newPoolMeta(z, meta)
		z.poolMetaMutex.Lock()
		z.poolMeta = newMeta
		z.poolMetaMutex.Unlock()
	} else {
		z.poolMetaMutex.Lock()
		z.poolMeta = meta
		z.poolMetaMutex.Unlock()
	}
	z.poolMeta.dontSave = false
	return nil
}

// IsSuspended always returns false - decommission has been removed.
func (z *erasureServerPools) IsSuspended(idx int) bool {
	return false
}

// IsPoolRebalancing always returns false - rebalance has been removed.
func (z *erasureServerPools) IsPoolRebalancing(idx int) bool {
	return false
}

// IsDecommissionRunning always returns false - decommission has been removed.
func (z *erasureServerPools) IsDecommissionRunning() bool {
	return false
}

// IsRebalanceStarted always returns false - rebalance has been removed.
func (z *erasureServerPools) IsRebalanceStarted(_ context.Context) bool {
	return false
}

// Decommission is a no-op stub.
func (z *erasureServerPools) Decommission(ctx context.Context, indices ...int) error {
	return errors.New("decommission has been removed")
}

// DecommissionCancel is a no-op stub.
func (z *erasureServerPools) DecommissionCancel(ctx context.Context, idx int) error {
	return errors.New("decommission has been removed")
}

// Status returns stub pool status.
func (z *erasureServerPools) Status(ctx context.Context, idx int) (PoolStatus, error) {
	if idx < 0 || idx >= len(z.serverPools) {
		return PoolStatus{}, errInvalidArgument
	}
	z.poolMetaMutex.RLock()
	defer z.poolMetaMutex.RUnlock()
	if idx < len(z.poolMeta.Pools) {
		return z.poolMeta.Pools[idx], nil
	}
	return PoolStatus{ID: idx}, nil
}

// StartRebalance is a no-op stub.
func (z *erasureServerPools) StartRebalance() {}

// StopRebalance is a no-op stub.
func (z *erasureServerPools) StopRebalance() {}

// -- rebalanceMeta type (field in erasureServerPools) --

type rebalanceMeta struct {
	ID              string              `json:"id" msg:"id"`
	PoolStats       []*rebalanceStats   `json:"poolStats" msg:"pStats"`
	PercentFreeGoal float64             `json:"percentFreeGoal" msg:"pf"`
	StoppedAt       any                 `json:"stoppedAt" msg:"sAt"` // time.Time
}

type rebalanceStats struct {
	NumObjects uint64 `json:"numObjects" msg:"no"`
	NumVersions uint64 `json:"numVersions" msg:"nv"`
	Bytes      uint64 `json:"bytes" msg:"bs"`
	Participating bool `json:"participating" msg:"par"`
	Info rebalanceInfo `json:"info" msg:"inf"`
	InitFreeSpace uint64 `json:"initFreeSpace" msg:"ifs"`
	InitCapacity  uint64 `json:"initCapacity" msg:"ic"`
}

type rebalStatus uint8

const (
	rebalNone rebalStatus = iota
	rebalStarted
	rebalCompleted
	rebalStopped
	rebalFailed
)

func (i rebalStatus) String() string {
	names := [...]string{"None", "Started", "Completed", "Stopped", "Failed"}
	if int(i) < len(names) {
		return names[i]
	}
	return "rebalStatus(" + strconv.FormatInt(int64(i), 10) + ")"
}

type rebalanceInfo struct {
	Status rebalStatus
}

// -- decomMetric and rebalanceMetric types (for generated stringer files) --

type decomMetric uint8

const (
	decomMetricDecommissionBucket decomMetric = iota
	decomMetricDecommissionObject
	decomMetricDecommissionRemoveObject
)

func (i decomMetric) String() string {
	names := [...]string{"DecommissionBucket", "DecommissionObject", "DecommissionRemoveObject"}
	if int(i) < len(names) {
		return names[i]
	}
	return "decomMetric(" + strconv.FormatInt(int64(i), 10) + ")"
}

type rebalanceMetric uint8

const (
	rebalanceMetricRebalanceBuckets rebalanceMetric = iota
	rebalanceMetricRebalanceBucket
	rebalanceMetricRebalanceObject
	rebalanceMetricRebalanceRemoveObject
	rebalanceMetricSaveMetadata
)

func (i rebalanceMetric) String() string {
	names := [...]string{"RebalanceBuckets", "RebalanceBucket", "RebalanceObject", "RebalanceRemoveObject", "SaveMetadata"}
	if int(i) < len(names) {
		return names[i]
	}
	return "rebalanceMetric(" + strconv.FormatInt(int64(i), 10) + ")"
}

// -- decomBucketInfo type --

type decomBucketInfo struct {
	Name   string
	Prefix string
}

func (d decomBucketInfo) String() string {
	if d.Prefix != "" {
		return d.Name + "/" + d.Prefix
	}
	return d.Name
}

// -- Admin API handler stubs --

func (a adminAPIHandlers) StartDecommission(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	objectAPI, _ := validateAdminReq(ctx, w, r, policy.DecommissionAdminAction)
	if objectAPI == nil {
		return
	}
	writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

func (a adminAPIHandlers) CancelDecommission(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	objectAPI, _ := validateAdminReq(ctx, w, r, policy.DecommissionAdminAction)
	if objectAPI == nil {
		return
	}
	writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

func (a adminAPIHandlers) StatusPool(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	objectAPI, _ := validateAdminReq(ctx, w, r, policy.ServerInfoAdminAction, policy.DecommissionAdminAction)
	if objectAPI == nil {
		return
	}

	if globalEndpoints.Legacy() {
		writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
		return
	}

	pools, ok := objectAPI.(*erasureServerPools)
	if !ok {
		writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
		return
	}

	vars := mux.Vars(r)
	v := vars["pool"]
	byID := vars["by-id"] == "true"
	idx := -1

	if byID {
		if i, err := strconv.Atoi(v); err == nil && i >= 0 && i < len(globalEndpoints) {
			idx = i
		}
	} else {
		idx = globalEndpoints.GetPoolIdx(v)
	}

	if idx == -1 {
		apiErr := toAdminAPIErr(ctx, errInvalidArgument)
		apiErr.Description = fmt.Sprintf("specified pool '%s' not found, please specify a valid pool", v)
		writeErrorResponseJSON(ctx, w, apiErr, r.URL)
		return
	}

	status, err := pools.Status(r.Context(), idx)
	if err != nil {
		writeErrorResponseJSON(ctx, w, toAdminAPIErr(ctx, err), r.URL)
		return
	}

	adminLogIf(r.Context(), json.NewEncoder(w).Encode(&status))
}

func (a adminAPIHandlers) ListPools(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	objectAPI, _ := validateAdminReq(ctx, w, r, policy.ServerInfoAdminAction, policy.DecommissionAdminAction)
	if objectAPI == nil {
		return
	}

	if globalEndpoints.Legacy() {
		writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
		return
	}

	pools, ok := objectAPI.(*erasureServerPools)
	if !ok {
		writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
		return
	}

	poolsStatus := make([]PoolStatus, len(globalEndpoints))
	for idx := range globalEndpoints {
		status, err := pools.Status(r.Context(), idx)
		if err != nil {
			writeErrorResponseJSON(ctx, w, toAdminAPIErr(ctx, err), r.URL)
			return
		}
		poolsStatus[idx] = status
	}

	adminLogIf(r.Context(), json.NewEncoder(w).Encode(poolsStatus))
}

func (a adminAPIHandlers) RebalanceStart(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, _ = validateAdminReq(ctx, w, r, policy.RebalanceAdminAction)
	writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

func (a adminAPIHandlers) RebalanceStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, _ = validateAdminReq(ctx, w, r, policy.RebalanceAdminAction)
	writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrAdminRebalanceNotStarted), r.URL)
}

func (a adminAPIHandlers) RebalanceStop(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, _ = validateAdminReq(ctx, w, r, policy.RebalanceAdminAction)
	writeErrorResponseJSON(ctx, w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

var errDataMovementSrcDstPoolSame = errors.New("source and destination pool are the same")

// versionsSorter sorts FileInfo slices by version.
type versionsSorter []FileInfo

func (v versionsSorter) reverse() {
	sort.Slice(v, func(i, j int) bool {
		return v[i].ModTime.Before(v[j].ModTime)
	})
}

// ReloadPoolMeta is a no-op stub.
func (z *erasureServerPools) ReloadPoolMeta(ctx context.Context) error {
	return nil
}

// loadRebalanceMeta is a no-op stub.
func (z *erasureServerPools) loadRebalanceMeta(ctx context.Context) error {
	return nil
}

