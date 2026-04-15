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

// Site replication has been removed. This file provides stub types and no-op
// method implementations so that the rest of the codebase compiles without
// modification.

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio/internal/grid"
	"github.com/minio/pkg/v3/policy"
	"github.com/tinylib/msgp/msgp"
)

// siteReplicatorSvcAcc is the name of the service account used for site replication.
const siteReplicatorSvcAcc = "site-replicator-0"

// SiteReplicationSys stub - site replication has been removed.
type SiteReplicationSys struct{}

func (c *SiteReplicationSys) Init(_ context.Context, _ ObjectLayer) error { return nil }
func (c *SiteReplicationSys) isEnabled() bool                             { return false }
func (c *SiteReplicationSys) GetClusterInfo(_ context.Context) (madmin.SiteReplicationInfo, error) {
	return madmin.SiteReplicationInfo{}, nil
}
func (c *SiteReplicationSys) MakeBucketHook(_ context.Context, _ string, _ MakeBucketOptions) error {
	return nil
}
func (c *SiteReplicationSys) DeleteBucketHook(_ context.Context, _ string, _ bool) error { return nil }
func (c *SiteReplicationSys) IAMChangeHook(_ context.Context, _ madmin.SRIAMItem) error  { return nil }
func (c *SiteReplicationSys) BucketMetaHook(_ context.Context, _ madmin.SRBucketMeta) error {
	return nil
}
func (c *SiteReplicationSys) PeerBucketVersioningHandler(_ context.Context, _ string, _ *string, _ time.Time) error {
	return nil
}
func (c *SiteReplicationSys) Netperf(_ context.Context, _ time.Duration) (madmin.SiteNetPerfResult, error) {
	return madmin.SiteNetPerfResult{}, nil
}

// srPeerInfo is a stub type for site replication peer info.
type srPeerInfo struct {
	madmin.PeerInfo
	EndpointURL *url.URL
}

func (c *SiteReplicationSys) getPeerForUpload(_ string) (srPeerInfo, bool) {
	return srPeerInfo{}, true
}
func (c *SiteReplicationSys) getAdminClient(_ context.Context, _ string) (*madmin.AdminClient, error) {
	return nil, fmt.Errorf("site replication is not enabled")
}

// SRError stub - site replication error type.
type SRError struct {
	Cause error
	Code  APIErrorCode
}

func (c SRError) Error() string {
	if c.Cause != nil {
		return c.Cause.Error()
	}
	return "<nil>"
}

func (c SRError) Unwrap() error {
	return c.Cause
}

// SRBucketDeleteOp - type of delete op
type SRBucketDeleteOp string

const (
	// MarkDelete - delete of bucket metadata
	MarkDelete SRBucketDeleteOp = "MarkDelete"
	// Purge - purge of bucket
	Purge SRBucketDeleteOp = "Purge"
)

func (s SRBucketDeleteOp) Empty() bool {
	return string(s) == ""
}

func getSRBucketDeleteOp(_ bool) SRBucketDeleteOp {
	return ""
}

// ---------- Metrics stubs ----------

// RStat stub
type RStat struct {
	Count int64
	Bytes int64
}

// MarshalMsg implements msgp.Marshaler
func (z RStat) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 2)
	o = msgp.AppendString(o, "Count")
	o = msgp.AppendInt64(o, z.Count)
	o = msgp.AppendString(o, "Bytes")
	o = msgp.AppendInt64(o, z.Bytes)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *RStat) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	var zb0001 uint32
	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		field, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			return
		}
		switch string(field) {
		case "Count":
			z.Count, bts, err = msgp.ReadInt64Bytes(bts)
		case "Bytes":
			z.Bytes, bts, err = msgp.ReadInt64Bytes(bts)
		default:
			bts, err = msgp.Skip(bts)
		}
		if err != nil {
			return
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z RStat) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 5 + msgp.Int64Size + msgp.StringPrefixSize + 5 + msgp.Int64Size
	return
}

// DecodeMsg implements msgp.Decodable
func (z *RStat) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	var zb0001 uint32
	zb0001, err = dc.ReadMapHeader()
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		field, err = dc.ReadMapKeyPtr()
		if err != nil {
			return
		}
		switch string(field) {
		case "Count":
			z.Count, err = dc.ReadInt64()
		case "Bytes":
			z.Bytes, err = dc.ReadInt64()
		default:
			err = dc.Skip()
		}
		if err != nil {
			return
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z RStat) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(2)
	if err != nil {
		return
	}
	err = en.WriteString("Count")
	if err != nil {
		return
	}
	err = en.WriteInt64(z.Count)
	if err != nil {
		return
	}
	err = en.WriteString("Bytes")
	if err != nil {
		return
	}
	err = en.WriteInt64(z.Bytes)
	return
}

// RTimedMetrics has replication error stats for various time windows
type RTimedMetrics struct {
	LastHour    ReplicationLastHour   `json:"lastHour"`
	SinceUptime RStat                `json:"sinceUptime"`
	LastMinute  ReplicationLastMinute
	ErrCounts   map[string]int       `json:"errCounts"`
}


// MarshalMsg implements msgp.Marshaler
func (z *RTimedMetrics) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 2)
	o = msgp.AppendString(o, "SinceUptime")
	o, err = z.SinceUptime.MarshalMsg(o)
	if err != nil {
		return
	}
	o = msgp.AppendString(o, "ErrCounts")
	o = msgp.AppendMapHeader(o, uint32(len(z.ErrCounts)))
	for k, v := range z.ErrCounts {
		o = msgp.AppendString(o, k)
		o = msgp.AppendInt(o, v)
	}
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *RTimedMetrics) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	var zb0001 uint32
	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		field, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			return
		}
		switch string(field) {
		case "SinceUptime":
			bts, err = z.SinceUptime.UnmarshalMsg(bts)
		case "ErrCounts":
			var zb0002 uint32
			zb0002, bts, err = msgp.ReadMapHeaderBytes(bts)
			if err != nil {
				return
			}
			if z.ErrCounts == nil {
				z.ErrCounts = make(map[string]int, zb0002)
			}
			for zb0002 > 0 {
				zb0002--
				var k string
				var v int
				k, bts, err = msgp.ReadStringBytes(bts)
				if err != nil {
					return
				}
				v, bts, err = msgp.ReadIntBytes(bts)
				if err != nil {
					return
				}
				z.ErrCounts[k] = v
			}
		default:
			bts, err = msgp.Skip(bts)
		}
		if err != nil {
			return
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *RTimedMetrics) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 11 + z.SinceUptime.Msgsize()
	s += msgp.StringPrefixSize + 9 + msgp.MapHeaderSize
	for k, v := range z.ErrCounts {
		_ = v
		s += msgp.StringPrefixSize + len(k) + msgp.IntSize
	}
	return
}

// DecodeMsg implements msgp.Decodable
func (z *RTimedMetrics) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	var zb0001 uint32
	zb0001, err = dc.ReadMapHeader()
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		field, err = dc.ReadMapKeyPtr()
		if err != nil {
			return
		}
		switch string(field) {
		case "SinceUptime":
			err = z.SinceUptime.DecodeMsg(dc)
		case "ErrCounts":
			var zb0002 uint32
			zb0002, err = dc.ReadMapHeader()
			if err != nil {
				return
			}
			if z.ErrCounts == nil {
				z.ErrCounts = make(map[string]int, zb0002)
			}
			for zb0002 > 0 {
				zb0002--
				var k string
				var v int
				k, err = dc.ReadString()
				if err != nil {
					return
				}
				v, err = dc.ReadInt()
				if err != nil {
					return
				}
				z.ErrCounts[k] = v
			}
		default:
			err = dc.Skip()
		}
		if err != nil {
			return
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *RTimedMetrics) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(2)
	if err != nil {
		return
	}
	err = en.WriteString("SinceUptime")
	if err != nil {
		return
	}
	err = z.SinceUptime.EncodeMsg(en)
	if err != nil {
		return
	}
	err = en.WriteString("ErrCounts")
	if err != nil {
		return
	}
	err = en.WriteMapHeader(uint32(len(z.ErrCounts)))
	if err != nil {
		return
	}
	for k, v := range z.ErrCounts {
		err = en.WriteString(k)
		if err != nil {
			return
		}
		err = en.WriteInt(v)
		if err != nil {
			return
		}
	}
	return
}

// SRMetric stub
type SRMetric struct {
	ReplicatedSize int64       `json:"replicatedSize"`
	ReplicatedCount int64      `json:"replicatedCount"`
	DeploymentID   string      `json:"deploymentID"`
	Endpoint       string      `json:"endpoint"`
	Failed         RStat       `json:"failed"`
	XferRateLrg    float64     `json:"xferRateLrg"`
	XferRateAvg    float64     `json:"xferRateAvg"`
}

// MarshalMsg implements msgp.Marshaler
func (z *SRMetric) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *SRMetric) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *SRMetric) Msgsize() (s int) {
	return msgp.MapHeaderSize
}

// DecodeMsg implements msgp.Decodable
func (z *SRMetric) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable
func (z *SRMetric) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// SRMetricsSummary stub
type SRMetricsSummary struct {
	Uptime        int64                   `json:"uptime"`
	ActiveWorkers ActiveWorkerStat        `json:"activeWorkers"`
	Queued        InQueueMetric           `json:"queued"`
	Proxied       ProxyMetric             `json:"proxied"`
	ReplicaSize   int64                   `json:"replicaSize"`
	ReplicaCount  int64                   `json:"replicaCount"`
	Metrics       map[string]SRMetric     `json:"metrics"`
}

// MarshalMsg implements msgp.Marshaler
func (z *SRMetricsSummary) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *SRMetricsSummary) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *SRMetricsSummary) Msgsize() (s int) {
	return msgp.MapHeaderSize
}

// DecodeMsg implements msgp.Decodable
func (z *SRMetricsSummary) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable
func (z *SRMetricsSummary) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// SRStats stub
type SRStats struct {
	ReplicaSize  int64
	ReplicaCount int64
}


// MarshalMsg implements msgp.Marshaler
func (z *SRStats) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *SRStats) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *SRStats) Msgsize() (s int) { return msgp.MapHeaderSize }

// DecodeMsg implements msgp.Decodable
func (z *SRStats) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable
func (z *SRStats) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// SRStatus stub
type SRStatus struct{}

// MarshalMsg implements msgp.Marshaler
func (z *SRStatus) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *SRStatus) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *SRStatus) Msgsize() (s int) { return msgp.MapHeaderSize }

// DecodeMsg implements msgp.Decodable
func (z *SRStatus) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable
func (z *SRStatus) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// ---------- Site resync metrics stubs ----------

// SiteResyncStatus stub
type SiteResyncStatus struct {
	Status     string
	BucketStatuses map[string]ResyncStatusType
	TotDownloaded  int64
	TotFailed      int64
	DeplID         string
	ResyncID       string
}

// MarshalMsg implements msgp.Marshaler
func (z *SiteResyncStatus) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *SiteResyncStatus) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *SiteResyncStatus) Msgsize() (s int) { return msgp.MapHeaderSize }

// DecodeMsg implements msgp.Decodable
func (z *SiteResyncStatus) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable
func (z *SiteResyncStatus) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// siteResyncMetrics stub
type siteResyncMetrics struct{}

func newSiteResyncMetrics(_ context.Context) *siteResyncMetrics { return &siteResyncMetrics{} }

func (sm *siteResyncMetrics) report(_ string) *madmin.SiteResyncMetrics { return nil }

// siteReplicatorCred stub
type siteReplicatorCred struct {
	sync.RWMutex
	secretKey string
}

func (s *siteReplicatorCred) IsValid() bool {
	s.RLock()
	defer s.RUnlock()
	return s.secretKey != ""
}

func (s *siteReplicatorCred) Get(_ context.Context) (string, error) {
	s.RLock()
	defer s.RUnlock()
	return s.secretKey, nil
}

func (s *siteReplicatorCred) Set(secretKey string) {
	s.Lock()
	defer s.Unlock()
	s.secretKey = secretKey
}

// Ensure the grid handler type is registered.
var _ grid.MSS
var _ = policy.BucketPolicy{}
