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

// Tiering / Cloud Backends (ILM transition) has been removed.
// This file contains stub types and functions to satisfy references
// from remaining code. ILM expiration is still fully functional.

import (
	"context"
	"errors"

	"github.com/minio/madmin-go/v3"
	"github.com/tinylib/msgp/msgp"
)


// TierConfigMgr is a stub; tiering has been removed.
type TierConfigMgr struct{}

// NewTierConfigMgr returns a stub TierConfigMgr.
func NewTierConfigMgr() *TierConfigMgr {
	return &TierConfigMgr{}
}

// Init is a no-op; tiering has been removed.
func (config *TierConfigMgr) Init(_ context.Context, _ ObjectLayer) error {
	return nil
}

// Reload is a no-op; tiering has been removed.
func (config *TierConfigMgr) Reload(_ context.Context, _ ObjectLayer) error {
	return nil
}

// Empty always returns true; tiering has been removed.
func (config *TierConfigMgr) Empty() bool {
	return true
}

// IsTierValid always returns false; tiering has been removed.
func (config *TierConfigMgr) IsTierValid(_ string) bool {
	return false
}

// ListTiers always returns nil; tiering has been removed.
func (config *TierConfigMgr) ListTiers() []madmin.TierConfig {
	return nil
}

// TierType always returns empty string; tiering has been removed.
func (config *TierConfigMgr) TierType(_ string) string {
	return ""
}


// lastDayTierStats is a stub; tiering has been removed.
type lastDayTierStats struct{}

// DailyAllTierStats is a stub; tiering has been removed.
type DailyAllTierStats map[string]lastDayTierStats

// Msgp interface implementations for DailyAllTierStats (required by grid RPC)
func (z *DailyAllTierStats) DecodeMsg(_ *msgp.Reader) error { return nil }
func (z DailyAllTierStats) EncodeMsg(_ *msgp.Writer) error  { return nil }
func (z DailyAllTierStats) MarshalMsg(b []byte) ([]byte, error) {
	return msgp.AppendMapHeader(b, 0), nil
}
func (z *DailyAllTierStats) UnmarshalMsg(bts []byte) ([]byte, error) {
	_, bts, err := msgp.ReadMapHeaderBytes(bts)
	return bts, err
}
func (z DailyAllTierStats) Msgsize() int { return msgp.MapHeaderSize }

// objSweeper is a stub; tiering has been removed.
type objSweeper struct {
	Object    string
	Bucket    string
	VersionID string
	Versioned bool
	Suspended bool
}

func newObjSweeper(bucket, object string) *objSweeper {
	return &objSweeper{
		Object: object,
		Bucket: bucket,
	}
}

func (os *objSweeper) WithVersion(vid string) *objSweeper {
	os.VersionID = vid
	return os
}

func (os *objSweeper) WithVersioning(versioned, suspended bool) *objSweeper {
	os.Versioned = versioned
	os.Suspended = suspended
	return os
}

func (os *objSweeper) GetOpts() ObjectOptions {
	opts := ObjectOptions{
		VersionID:        os.VersionID,
		Versioned:        os.Versioned,
		VersionSuspended: os.Suspended,
	}
	if os.Suspended && os.VersionID == "" {
		opts.VersionID = nullVersionID
	}
	return opts
}

func (os *objSweeper) SetTransitionState(_ TransitionedObject) {}
func (os *objSweeper) Sweep()                                  {}

// jentry is a stub; tiering has been removed.
type jentry struct {
	ObjName   string
	VersionID string
	TierName  string
}

// getTransitionedObjectReader is a stub; tiering has been removed.
func getTransitionedObjectReader(_ context.Context, _, _ string, _ *HTTPRangeSpec, _ any, _ ObjectInfo, _ ObjectOptions) (*GetObjectReader, error) {
	return nil, errors.New("tiering is not supported")
}
