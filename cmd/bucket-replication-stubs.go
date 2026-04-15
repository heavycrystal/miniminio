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

// Bucket replication has been removed. This file contains stub types and
// no-op functions so that the rest of the codebase compiles without changes.

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio-go/v7/pkg/tags"
	"github.com/minio/minio/internal/bucket/replication"
	xhttp "github.com/minio/minio/internal/http"
	"github.com/minio/minio/internal/once"
	"github.com/tinylib/msgp/msgp"
)

// ---------- Constants ----------

const (
	// ReplicationReset has reset id and timestamp of last reset operation
	ReplicationReset = "replication-reset"
	// ReplicationStatus has internal replication status
	ReplicationStatus = "replication-status"
	// ReplicationTimestamp - the last time replication was initiated on this cluster for this object version
	ReplicationTimestamp = "replication-timestamp"
	// ReplicaStatus - this header is present if a replica was received by this cluster for this object version
	ReplicaStatus = "replica-status"
	// ReplicaTimestamp - the last time a replica was received by this cluster for this object version
	ReplicaTimestamp = "replica-timestamp"
	// TaggingTimestamp - the last time a tag metadata modification happened on this cluster for this object version
	TaggingTimestamp = "tagging-timestamp"
	// ObjectLockRetentionTimestamp - the last time a object lock metadata modification happened on this cluster for this object version
	ObjectLockRetentionTimestamp = "objectlock-retention-timestamp"
	// ObjectLockLegalHoldTimestamp - the last time a legal hold metadata modification happened on this cluster for this object version
	ObjectLockLegalHoldTimestamp = "objectlock-legalhold-timestamp"

	// ReplicationSsecChecksumHeader - the encrypted checksum of the SSE-C encrypted object.
	ReplicationSsecChecksumHeader = "X-Minio-Replication-Ssec-Crc"
)

// Replication specific APIName
const (
	ReplicateObjectAPI = "ReplicateObject"
	ReplicateDeleteAPI = "ReplicateDelete"
)

const (
	// ReplicateQueued - replication being queued trail
	ReplicateQueued = "replicate:queue"
	// ReplicateExisting - audit trail for existing objects replication
	ReplicateExisting = "replicate:existing"
	// ReplicateExistingDelete - audit trail for delete replication triggered for existing delete markers
	ReplicateExistingDelete = "replicate:existing:delete"
	// ReplicateMRF - audit trail for replication from Most Recent Failures (MRF) queue
	ReplicateMRF = "replicate:mrf"
	// ReplicateIncoming - audit trail of inline replication
	ReplicateIncoming = "replicate:incoming"
	// ReplicateIncomingDelete - audit trail of inline replication of deletes
	ReplicateIncomingDelete = "replicate:incoming:delete"
	// ReplicateHeal - audit trail for healing of failed/pending replications
	ReplicateHeal = "replicate:heal"
	// ReplicateHealDelete - audit trail of healing of failed/pending delete replications
	ReplicateHealDelete = "replicate:heal:delete"
)

const (
	// WorkerMaxLimit max number of workers per node for "fast" mode
	WorkerMaxLimit = 500
	// WorkerMinLimit min number of workers per node for "slow" mode
	WorkerMinLimit = 50
	// WorkerAutoDefault is default number of workers for "auto" mode
	WorkerAutoDefault = 100
	// MRFWorkerMaxLimit max number of mrf workers per node for "fast" mode
	MRFWorkerMaxLimit = 8
	// MRFWorkerMinLimit min number of mrf workers per node for "slow" mode
	MRFWorkerMinLimit = 2
	// MRFWorkerAutoDefault is default number of mrf workers for "auto" mode
	MRFWorkerAutoDefault = 4
	// LargeWorkerCount is default number of workers assigned to large uploads (>= 128MiB)
	LargeWorkerCount = 10

)

// ---------- Global variables ----------

var (
	globalReplicationPool  = once.NewSingleton[ReplicationPool]()
	globalReplicationStats atomic.Pointer[ReplicationStats]
)

// ---------- ReplicationPool stub ----------

// ReplicationPool describes replication pool (stub - no-op).
type ReplicationPool struct{}

// ReplicationWorkerOperation is a shared interface of replication operations.
type ReplicationWorkerOperation interface {
	ToMRFEntry() MRFReplicateEntry
}

// NewReplicationPool creates a pool of replication workers of specified size (stub).
func NewReplicationPool(_ context.Context, _ ObjectLayer, _ replicationPoolOpts, _ *ReplicationStats) *ReplicationPool {
	return &ReplicationPool{}
}

func (p *ReplicationPool) ActiveWorkers() int    { return 0 }
func (p *ReplicationPool) ActiveMRFWorkers() int { return 0 }
func (p *ReplicationPool) ActiveLrgWorkers() int { return 0 }

func (p *ReplicationPool) ResizeWorkerPriority(_ string, _, _ int)           {}
func (p *ReplicationPool) ResizeWorkers(_, _ int)                            {}
func (p *ReplicationPool) ResizeLrgWorkers(_, _ int)                         {}
func (p *ReplicationPool) ResizeFailedWorkers(_ int)                         {}
func (p *ReplicationPool) AddMRFWorker()                                     {}
func (p *ReplicationPool) AddWorker(_ <-chan ReplicationWorkerOperation, _ *int32)      {}
func (p *ReplicationPool) AddLargeWorker(_ <-chan ReplicationWorkerOperation, _ *int32) {}

func (p *ReplicationPool) initResync(_ context.Context, _ []string, _ ObjectLayer) error { return nil }
func (p *ReplicationPool) deleteResyncMetadata(_ context.Context, _ string) {}

func (p *ReplicationPool) getMRF(_ context.Context, _ string) (<-chan madmin.ReplicationMRF, error) {
	ch := make(chan madmin.ReplicationMRF)
	close(ch)
	return ch, nil
}

// ---------- ReplicationStats stub ----------

// ReplicationStats holds the global in-memory replication stats (stub).
type ReplicationStats struct {
	Cache    map[string]*BucketReplicationStats
	mrfStats ReplicationMRFStats
	// qCache is referenced by bucket-stats.go methods
	qCache queueCache
	sync.RWMutex
}

// NewReplicationStats creates a new ReplicationStats (stub).
func NewReplicationStats(_ context.Context, _ ObjectLayer) *ReplicationStats {
	return &ReplicationStats{
		Cache: make(map[string]*BucketReplicationStats),
	}
}

func (r *ReplicationStats) Delete(_ string) {}

func (r *ReplicationStats) UpdateReplicaStat(_ string, _ int64) {}

func (r *ReplicationStats) Update(_ string, _ replicatedTargetInfo, _, _ replication.StatusType) {}

func (r *ReplicationStats) GetAll() map[string]BucketReplicationStats {
	return make(map[string]BucketReplicationStats)
}

func (r *ReplicationStats) Get(_ string) BucketReplicationStats {
	return BucketReplicationStats{}
}

func (r *ReplicationStats) ActiveWorkers() ActiveWorkerStat { return ActiveWorkerStat{} }

func (r *ReplicationStats) getAllLatest(_ map[string]BucketUsageInfo) map[string]BucketStats {
	return make(map[string]BucketStats)
}

func (r *ReplicationStats) getLatestReplicationStats(_ string) BucketStats {
	return BucketStats{}
}

func (r *ReplicationStats) getSRMetricsForNode() SRMetricsSummary { return SRMetricsSummary{} }

func (r *ReplicationStats) incProxy(_ string, _ replProxyAPI, _ bool) {}
func (r *ReplicationStats) getProxyStats(_ string) ProxyMetric       { return ProxyMetric{} }

// ---------- Metrics types ----------

// ActiveWorkerStat is stat for active replication workers (stub).
type ActiveWorkerStat struct {
	Curr int     `json:"curr" msg:"c"`
	Avg  float32 `json:"avg" msg:"a"`
	Max  int     `json:"max" msg:"m"`
}

// DecodeMsg implements msgp.Decodable
func (z *ActiveWorkerStat) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		case "c":
			z.Curr, err = dc.ReadInt()
			if err != nil {
				return
			}
		case "a":
			z.Avg, err = dc.ReadFloat32()
			if err != nil {
				return
			}
		case "m":
			z.Max, err = dc.ReadInt()
			if err != nil {
				return
			}
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z ActiveWorkerStat) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(3)
	if err != nil {
		return
	}
	err = en.WriteString("c")
	if err != nil {
		return
	}
	err = en.WriteInt(z.Curr)
	if err != nil {
		return
	}
	err = en.WriteString("a")
	if err != nil {
		return
	}
	err = en.WriteFloat32(z.Avg)
	if err != nil {
		return
	}
	err = en.WriteString("m")
	if err != nil {
		return
	}
	err = en.WriteInt(z.Max)
	return
}

// MarshalMsg implements msgp.Marshaler
func (z ActiveWorkerStat) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 3)
	o = msgp.AppendString(o, "c")
	o = msgp.AppendInt(o, z.Curr)
	o = msgp.AppendString(o, "a")
	o = msgp.AppendFloat32(o, z.Avg)
	o = msgp.AppendString(o, "m")
	o = msgp.AppendInt(o, z.Max)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *ActiveWorkerStat) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	_ = field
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
		case "c":
			z.Curr, bts, err = msgp.ReadIntBytes(bts)
			if err != nil {
				return
			}
		case "a":
			z.Avg, bts, err = msgp.ReadFloat32Bytes(bts)
			if err != nil {
				return
			}
		case "m":
			z.Max, bts, err = msgp.ReadIntBytes(bts)
			if err != nil {
				return
			}
		default:
			bts, err = msgp.Skip(bts)
			if err != nil {
				return
			}
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z ActiveWorkerStat) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 1 + msgp.IntSize + msgp.StringPrefixSize + 1 + msgp.Float32Size + msgp.StringPrefixSize + 1 + msgp.IntSize
	return
}

// QStat holds queue stats for replication
type QStat struct {
	Count float64 `json:"count" msg:"c"`
	Bytes float64 `json:"bytes" msg:"b"`
}

// DecodeMsg implements msgp.Decodable
func (z *QStat) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		case "c":
			z.Count, err = dc.ReadFloat64()
			if err != nil {
				return
			}
		case "b":
			z.Bytes, err = dc.ReadFloat64()
			if err != nil {
				return
			}
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z QStat) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(2)
	if err != nil {
		return
	}
	err = en.WriteString("c")
	if err != nil {
		return
	}
	err = en.WriteFloat64(z.Count)
	if err != nil {
		return
	}
	err = en.WriteString("b")
	if err != nil {
		return
	}
	err = en.WriteFloat64(z.Bytes)
	return
}

// MarshalMsg implements msgp.Marshaler
func (z QStat) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 2)
	o = msgp.AppendString(o, "c")
	o = msgp.AppendFloat64(o, z.Count)
	o = msgp.AppendString(o, "b")
	o = msgp.AppendFloat64(o, z.Bytes)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *QStat) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	_ = field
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
		case "c":
			z.Count, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				return
			}
		case "b":
			z.Bytes, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				return
			}
		default:
			bts, err = msgp.Skip(bts)
			if err != nil {
				return
			}
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z QStat) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 1 + msgp.Float64Size + msgp.StringPrefixSize + 1 + msgp.Float64Size
	return
}

// InQueueMetric holds queue stats for replication
type InQueueMetric struct {
	Curr QStat `json:"curr" msg:"cq"`
	Avg  QStat `json:"avg" msg:"aq"`
	Max  QStat `json:"max" msg:"pq"`
}

// DecodeMsg implements msgp.Decodable
func (z *InQueueMetric) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		case "cq":
			err = z.Curr.DecodeMsg(dc)
			if err != nil {
				return
			}
		case "aq":
			err = z.Avg.DecodeMsg(dc)
			if err != nil {
				return
			}
		case "pq":
			err = z.Max.DecodeMsg(dc)
			if err != nil {
				return
			}
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *InQueueMetric) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(3)
	if err != nil {
		return
	}
	err = en.WriteString("cq")
	if err != nil {
		return
	}
	err = z.Curr.EncodeMsg(en)
	if err != nil {
		return
	}
	err = en.WriteString("aq")
	if err != nil {
		return
	}
	err = z.Avg.EncodeMsg(en)
	if err != nil {
		return
	}
	err = en.WriteString("pq")
	if err != nil {
		return
	}
	err = z.Max.EncodeMsg(en)
	return
}

// MarshalMsg implements msgp.Marshaler
func (z *InQueueMetric) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 3)
	o = msgp.AppendString(o, "cq")
	o, err = z.Curr.MarshalMsg(o)
	if err != nil {
		return
	}
	o = msgp.AppendString(o, "aq")
	o, err = z.Avg.MarshalMsg(o)
	if err != nil {
		return
	}
	o = msgp.AppendString(o, "pq")
	o, err = z.Max.MarshalMsg(o)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *InQueueMetric) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	_ = field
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
		case "cq":
			bts, err = z.Curr.UnmarshalMsg(bts)
			if err != nil {
				return
			}
		case "aq":
			bts, err = z.Avg.UnmarshalMsg(bts)
			if err != nil {
				return
			}
		case "pq":
			bts, err = z.Max.UnmarshalMsg(bts)
			if err != nil {
				return
			}
		default:
			bts, err = msgp.Skip(bts)
			if err != nil {
				return
			}
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *InQueueMetric) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 2 + z.Curr.Msgsize() + msgp.StringPrefixSize + 2 + z.Avg.Msgsize() + msgp.StringPrefixSize + 2 + z.Max.Msgsize()
	return
}

// InQueueStats holds queue stats for replication (stub - minimal)
type InQueueStats struct {
	nowBytes  int64
	nowCount  int64
}

// ProxyMetric holds stats for replication proxying
type ProxyMetric struct {
	PutTagTotal       uint64 `json:"putTaggingProxyTotal" msg:"ptc"`
	GetTagTotal       uint64 `json:"getTaggingProxyTotal" msg:"gtc"`
	RmvTagTotal       uint64 `json:"removeTaggingProxyTotal" msg:"rtc"`
	GetTotal          uint64 `json:"getProxyTotal" msg:"gc"`
	HeadTotal         uint64 `json:"headProxyTotal" msg:"hc"`
	PutTagFailedTotal uint64 `json:"putTaggingProxyFailed" msg:"ptf"`
	GetTagFailedTotal uint64 `json:"getTaggingProxyFailed" msg:"gtf"`
	RmvTagFailedTotal uint64 `json:"removeTaggingProxyFailed" msg:"rtf"`
	GetFailedTotal    uint64 `json:"getProxyFailed" msg:"gf"`
	HeadFailedTotal   uint64 `json:"headProxyFailed" msg:"hf"`
}

// DecodeMsg implements msgp.Decodable
func (z *ProxyMetric) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *ProxyMetric) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// MarshalMsg implements msgp.Marshaler
func (z *ProxyMetric) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *ProxyMetric) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var zb0001 uint32
	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			return
		}
		bts, err = msgp.Skip(bts)
		if err != nil {
			return
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *ProxyMetric) Msgsize() (s int) {
	return msgp.MapHeaderSize
}

// ReplicationMRFStats holds stats of MRF backlog
type ReplicationMRFStats struct {
	LastFailedCount   uint64 `json:"failedCount_last5min" msg:"fc"`
	TotalDroppedCount uint64 `json:"droppedCount_since_uptime" msg:"dc"`
	TotalDroppedBytes uint64 `json:"droppedBytes_since_uptime" msg:"db"`
}

// DecodeMsg implements msgp.Decodable
func (z *ReplicationMRFStats) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		case "fc":
			z.LastFailedCount, err = dc.ReadUint64()
			if err != nil {
				return
			}
		case "dc":
			z.TotalDroppedCount, err = dc.ReadUint64()
			if err != nil {
				return
			}
		case "db":
			z.TotalDroppedBytes, err = dc.ReadUint64()
			if err != nil {
				return
			}
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z ReplicationMRFStats) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(3)
	if err != nil {
		return
	}
	err = en.WriteString("fc")
	if err != nil {
		return
	}
	err = en.WriteUint64(z.LastFailedCount)
	if err != nil {
		return
	}
	err = en.WriteString("dc")
	if err != nil {
		return
	}
	err = en.WriteUint64(z.TotalDroppedCount)
	if err != nil {
		return
	}
	err = en.WriteString("db")
	if err != nil {
		return
	}
	err = en.WriteUint64(z.TotalDroppedBytes)
	return
}

// MarshalMsg implements msgp.Marshaler
func (z ReplicationMRFStats) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 3)
	o = msgp.AppendString(o, "fc")
	o = msgp.AppendUint64(o, z.LastFailedCount)
	o = msgp.AppendString(o, "dc")
	o = msgp.AppendUint64(o, z.TotalDroppedCount)
	o = msgp.AppendString(o, "db")
	o = msgp.AppendUint64(o, z.TotalDroppedBytes)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *ReplicationMRFStats) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	_ = field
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
		case "fc":
			z.LastFailedCount, bts, err = msgp.ReadUint64Bytes(bts)
			if err != nil {
				return
			}
		case "dc":
			z.TotalDroppedCount, bts, err = msgp.ReadUint64Bytes(bts)
			if err != nil {
				return
			}
		case "db":
			z.TotalDroppedBytes, bts, err = msgp.ReadUint64Bytes(bts)
			if err != nil {
				return
			}
		default:
			bts, err = msgp.Skip(bts)
			if err != nil {
				return
			}
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z ReplicationMRFStats) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 2 + msgp.Uint64Size + msgp.StringPrefixSize + 2 + msgp.Uint64Size + msgp.StringPrefixSize + 2 + msgp.Uint64Size
	return
}

// XferStats has transfer stats for replication
type XferStats struct {
	Curr float64 `json:"currRate" msg:"cr"`
	Avg  float64 `json:"avgRate" msg:"av"`
	Peak float64 `json:"peakRate" msg:"p"`
	N    int64   `json:"n" msg:"n"`
}

// Clone returns a copy of XferStats
func (rx *XferStats) Clone() *XferStats {
	if rx == nil {
		return &XferStats{}
	}
	return &XferStats{
		Curr: rx.Curr,
		Avg:  rx.Avg,
		Peak: rx.Peak,
		N:    rx.N,
	}
}

func newXferStats() *XferStats { return &XferStats{} }

func (rx *XferStats) String() string              { return "" }
func (rx *XferStats) curr() float64               { return rx.Curr }
func (rx *XferStats) merge(o XferStats) XferStats { return o }

// DecodeMsg implements msgp.Decodable
func (z *XferStats) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		case "cr":
			z.Curr, err = dc.ReadFloat64()
			if err != nil {
				return
			}
		case "av":
			z.Avg, err = dc.ReadFloat64()
			if err != nil {
				return
			}
		case "p":
			z.Peak, err = dc.ReadFloat64()
			if err != nil {
				return
			}
		case "n":
			z.N, err = dc.ReadInt64()
			if err != nil {
				return
			}
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *XferStats) EncodeMsg(en *msgp.Writer) (err error) {
	err = en.WriteMapHeader(4)
	if err != nil {
		return
	}
	err = en.WriteString("cr")
	if err != nil {
		return
	}
	err = en.WriteFloat64(z.Curr)
	if err != nil {
		return
	}
	err = en.WriteString("av")
	if err != nil {
		return
	}
	err = en.WriteFloat64(z.Avg)
	if err != nil {
		return
	}
	err = en.WriteString("p")
	if err != nil {
		return
	}
	err = en.WriteFloat64(z.Peak)
	if err != nil {
		return
	}
	err = en.WriteString("n")
	if err != nil {
		return
	}
	err = en.WriteInt64(z.N)
	return
}

// MarshalMsg implements msgp.Marshaler
func (z *XferStats) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 4)
	o = msgp.AppendString(o, "cr")
	o = msgp.AppendFloat64(o, z.Curr)
	o = msgp.AppendString(o, "av")
	o = msgp.AppendFloat64(o, z.Avg)
	o = msgp.AppendString(o, "p")
	o = msgp.AppendFloat64(o, z.Peak)
	o = msgp.AppendString(o, "n")
	o = msgp.AppendInt64(o, z.N)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *XferStats) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var field []byte
	_ = field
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
		case "cr":
			z.Curr, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				return
			}
		case "av":
			z.Avg, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				return
			}
		case "p":
			z.Peak, bts, err = msgp.ReadFloat64Bytes(bts)
			if err != nil {
				return
			}
		case "n":
			z.N, bts, err = msgp.ReadInt64Bytes(bts)
			if err != nil {
				return
			}
		default:
			bts, err = msgp.Skip(bts)
			if err != nil {
				return
			}
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *XferStats) Msgsize() (s int) {
	s = msgp.MapHeaderSize + msgp.StringPrefixSize + 2 + msgp.Float64Size + msgp.StringPrefixSize + 2 + msgp.Float64Size + msgp.StringPrefixSize + 1 + msgp.Float64Size + msgp.StringPrefixSize + 1 + msgp.Int64Size
	return
}

// replProxyAPI type (unexported, used by method signatures)
type replProxyAPI string

const (
	putObjectTaggingAPI    replProxyAPI = "PutObjectTagging"
	getObjectTaggingAPI    replProxyAPI = "GetObjectTagging"
	removeObjectTaggingAPI replProxyAPI = "RemoveObjectTagging"
	headObjectAPI          replProxyAPI = "HeadObject"
	getObjectAPI           replProxyAPI = "GetObject"
)

// queueCache stub for ReplicationStats.qCache field
type queueCache struct{}

func (q *queueCache) getBucketStats(_ string) InQueueMetric { return InQueueMetric{} }
func (q *queueCache) getSiteStats() InQueueMetric           { return InQueueMetric{} }

// ---------- VersionPurgeStatusType ----------

// VersionPurgeStatusType represents status of a versioned delete or permanent delete w.r.t bucket replication
type VersionPurgeStatusType = replication.VersionPurgeStatusType

// ---------- ReplicationState ----------

// ReplicationState represents internal replication state
type ReplicationState struct {
	ReplicaTimeStamp               time.Time
	ReplicaStatus                  replication.StatusType
	DeleteMarker                   bool
	ReplicationTimeStamp           time.Time
	ReplicationStatusInternal      string
	VersionPurgeStatusInternal     string
	ReplicateDecisionStr           string
	Targets                        map[string]replication.StatusType
	PurgeTargets                   map[string]VersionPurgeStatusType
	ResetStatusesMap               map[string]string
}

// Equal returns true if replication state is identical.
func (rs *ReplicationState) Equal(o ReplicationState) bool {
	return rs.ReplicaStatus == o.ReplicaStatus &&
		rs.ReplicationStatusInternal == o.ReplicationStatusInternal &&
		rs.VersionPurgeStatusInternal == o.VersionPurgeStatusInternal
}

// CompositeReplicationStatus returns overall replication status.
func (rs *ReplicationState) CompositeReplicationStatus() replication.StatusType {
	if rs.ReplicationStatusInternal != "" {
		st := replication.StatusType(rs.ReplicationStatusInternal)
		switch st {
		case replication.Pending, replication.Completed, replication.Failed, replication.Replica:
			return st
		default:
			replStatus := getCompositeReplicationStatus(rs.Targets)
			if rs.ReplicaTimeStamp.Equal(timeSentinel) || rs.ReplicaTimeStamp.IsZero() {
				return replStatus
			}
			if replStatus == replication.Completed && rs.ReplicaTimeStamp.After(rs.ReplicationTimeStamp) {
				return rs.ReplicaStatus
			}
			return replStatus
		}
	}
	if !rs.ReplicaStatus.Empty() {
		return rs.ReplicaStatus
	}
	return ""
}

// CompositeVersionPurgeStatus returns overall replication purge status.
func (rs *ReplicationState) CompositeVersionPurgeStatus() VersionPurgeStatusType {
	switch VersionPurgeStatusType(rs.VersionPurgeStatusInternal) {
	case replication.VersionPurgePending, replication.VersionPurgeComplete, replication.VersionPurgeFailed:
		return VersionPurgeStatusType(rs.VersionPurgeStatusInternal)
	default:
		return getCompositeVersionPurgeStatus(rs.PurgeTargets)
	}
}

// MarshalMsg implements msgp.Marshaler
func (z *ReplicationState) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *ReplicationState) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var zb0001 uint32
	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			return
		}
		bts, err = msgp.Skip(bts)
		if err != nil {
			return
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *ReplicationState) Msgsize() (s int) {
	return msgp.MapHeaderSize
}

// DecodeMsg implements msgp.Decodable
func (z *ReplicationState) DecodeMsg(dc *msgp.Reader) (err error) {
	var zb0001 uint32
	zb0001, err = dc.ReadMapHeader()
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, err = dc.ReadMapKeyPtr()
		if err != nil {
			return
		}
		err = dc.Skip()
		if err != nil {
			return
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *ReplicationState) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// ---------- ReplicateDecision ----------

type replicateTargetDecision struct {
	Replicate   bool
	Synchronous bool
	Arn         string
	ID          string
}

func (t *replicateTargetDecision) String() string {
	return fmt.Sprintf("%t;%t;%s;%s", t.Replicate, t.Synchronous, t.Arn, t.ID)
}

// ReplicateDecision represents replication decision for each target
type ReplicateDecision struct {
	targetsMap map[string]replicateTargetDecision
}

// ReplicateAny returns true if at least one target qualifies for replication
func (d ReplicateDecision) ReplicateAny() bool { return false }

// Synchronous returns true if at least one target qualifies for synchronous replication
func (d ReplicateDecision) Synchronous() bool { return false }

func (d ReplicateDecision) String() string { return "" }

// Set updates ReplicateDecision with target's replication decision
func (d *ReplicateDecision) Set(_ replicateTargetDecision) {}

// PendingStatus returns a stringified representation of internal replication status with all targets marked as PENDING
func (d ReplicateDecision) PendingStatus() string { return "" }

// MarshalMsg implements msgp.Marshaler
func (z *ReplicateDecision) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *ReplicateDecision) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var zb0001 uint32
	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			return
		}
		bts, err = msgp.Skip(bts)
		if err != nil {
			return
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *ReplicateDecision) Msgsize() (s int) {
	return msgp.MapHeaderSize
}

// DecodeMsg implements msgp.Decodable
func (z *ReplicateDecision) DecodeMsg(dc *msgp.Reader) (err error) {
	var zb0001 uint32
	zb0001, err = dc.ReadMapHeader()
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, err = dc.ReadMapKeyPtr()
		if err != nil {
			return
		}
		err = dc.Skip()
		if err != nil {
			return
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *ReplicateDecision) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// ---------- ResyncDecision ----------

// ResyncDecision is a struct representing a map with target's individual resync decisions
type ResyncDecision struct {
	targets map[string]ResyncTargetDecision
}

func (r ResyncDecision) Empty() bool { return true }

// MarshalMsg implements msgp.Marshaler
func (z *ResyncDecision) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *ResyncDecision) UnmarshalMsg(bts []byte) (o []byte, err error) {
	var zb0001 uint32
	zb0001, bts, err = msgp.ReadMapHeaderBytes(bts)
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, bts, err = msgp.ReadMapKeyZC(bts)
		if err != nil {
			return
		}
		bts, err = msgp.Skip(bts)
		if err != nil {
			return
		}
	}
	o = bts
	return
}

// Msgsize returns an upper bound estimate of the number of bytes occupied by the serialized message
func (z *ResyncDecision) Msgsize() (s int) { return msgp.MapHeaderSize }

// DecodeMsg implements msgp.Decodable
func (z *ResyncDecision) DecodeMsg(dc *msgp.Reader) (err error) {
	var zb0001 uint32
	zb0001, err = dc.ReadMapHeader()
	if err != nil {
		return
	}
	for zb0001 > 0 {
		zb0001--
		_, err = dc.ReadMapKeyPtr()
		if err != nil {
			return
		}
		err = dc.Skip()
		if err != nil {
			return
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z *ResyncDecision) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// ResyncTargetDecision is struct that represents resync decision for this target
type ResyncTargetDecision struct {
	Replicate       bool
	ResetID         string
	ResetBeforeDate time.Time
}

// ---------- ResyncTargetsInfo, ResyncTarget ----------

// ResyncTargetsInfo holds a slice of targets with resync info per target
type ResyncTargetsInfo struct {
	Targets []ResyncTarget `json:"target,omitempty"`
}

// ResyncTarget is a struct representing the Target reset ID
type ResyncTarget struct {
	Arn             string    `json:"arn"`
	ResetID         string    `json:"resetid"`
	StartTime       time.Time `json:"startTime"`
	EndTime         time.Time `json:"endTime"`
	ResyncStatus    string    `json:"resyncStatus,omitempty"`
	ReplicatedSize  int64     `json:"completedReplicationSize"`
	FailedSize      int64     `json:"failedReplicationSize"`
	FailedCount     int64     `json:"failedReplicationCount"`
	ReplicatedCount int64     `json:"replicationCount"`
	Bucket          string    `json:"bucket,omitempty"`
	Object          string    `json:"object,omitempty"`
}

// ---------- ResyncStatusType ----------

// ResyncStatusType status of resync operation
type ResyncStatusType int

const (
	NoResync        ResyncStatusType = iota
	ResyncPending
	ResyncCanceled
	ResyncStarted
	ResyncCompleted
	ResyncFailed
)

func (rt ResyncStatusType) String() string {
	switch rt {
	case ResyncStarted:
		return "Ongoing"
	case ResyncCompleted:
		return "Completed"
	case ResyncFailed:
		return "Failed"
	case ResyncPending:
		return "Pending"
	case ResyncCanceled:
		return "Canceled"
	default:
		return ""
	}
}

// ---------- TargetReplicationResyncStatus, BucketReplicationResyncStatus ----------

// TargetReplicationResyncStatus status of resync of bucket for a specific target
type TargetReplicationResyncStatus struct {
	StartTime        time.Time        `json:"startTime" msg:"st"`
	LastUpdate       time.Time        `json:"lastUpdated" msg:"lst"`
	ResyncID         string           `json:"resyncID" msg:"id"`
	ResyncBeforeDate time.Time        `json:"resyncBeforeDate" msg:"rdt"`
	ResyncStatus     ResyncStatusType `json:"resyncStatus" msg:"rst"`
	FailedSize       int64            `json:"failedReplicationSize"  msg:"fs"`
	FailedCount      int64            `json:"failedReplicationCount"  msg:"frc"`
	ReplicatedSize   int64            `json:"completedReplicationSize"  msg:"rs"`
	ReplicatedCount  int64            `json:"replicationCount"  msg:"rrc"`
	Bucket           string           `json:"-" msg:"bkt"`
	Object           string           `json:"-" msg:"obj"`
	Error            error            `json:"-" msg:"-"`
}

// BucketReplicationResyncStatus captures current replication resync status
type BucketReplicationResyncStatus struct {
	Version    int                                      `json:"version" msg:"v"`
	TargetsMap map[string]TargetReplicationResyncStatus `json:"resyncMap,omitempty" msg:"brs"`
	ID         int                                      `json:"id" msg:"id"`
	LastUpdate time.Time                                `json:"lastUpdate" msg:"lu"`
}

// DecodeMsg implements msgp.Decodable for BucketReplicationResyncStatus
func (z *BucketReplicationResyncStatus) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable for BucketReplicationResyncStatus
func (z *BucketReplicationResyncStatus) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// MarshalMsg implements msgp.Marshaler for BucketReplicationResyncStatus
func (z *BucketReplicationResyncStatus) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler for BucketReplicationResyncStatus
func (z *BucketReplicationResyncStatus) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	o = bts
	return
}

// Msgsize returns an upper bound estimate
func (z *BucketReplicationResyncStatus) Msgsize() (s int) { return msgp.MapHeaderSize }

// ---------- MRFReplicateEntry, MRFReplicateEntries ----------

// MRFReplicateEntry mrf entry to save to disk
type MRFReplicateEntry struct {
	Bucket     string `json:"bucket" msg:"b"`
	Object     string `json:"object" msg:"o"`
	versionID  string
	RetryCount int `json:"retryCount" msg:"rc"`
	sz         int64
}

// DecodeMsg implements msgp.Decodable
func (z *MRFReplicateEntry) DecodeMsg(dc *msgp.Reader) (err error) {
	var field []byte
	_ = field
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
		default:
			err = dc.Skip()
			if err != nil {
				return
			}
		}
	}
	return
}

// EncodeMsg implements msgp.Encodable
func (z MRFReplicateEntry) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// MarshalMsg implements msgp.Marshaler
func (z MRFReplicateEntry) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *MRFReplicateEntry) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	o = bts
	return
}

// Msgsize returns size
func (z MRFReplicateEntry) Msgsize() (s int) { return msgp.MapHeaderSize }

// MRFReplicateEntries has the map of MRF entries to save to disk
type MRFReplicateEntries struct {
	Entries map[string]MRFReplicateEntry `json:"entries" msg:"e"`
	Version int                          `json:"version" msg:"v"`
}

// DecodeMsg implements msgp.Decodable
func (z *MRFReplicateEntries) DecodeMsg(dc *msgp.Reader) (err error) {
	_, err = dc.ReadMapHeader()
	return
}

// EncodeMsg implements msgp.Encodable
func (z *MRFReplicateEntries) EncodeMsg(en *msgp.Writer) (err error) {
	return en.WriteMapHeader(0)
}

// MarshalMsg implements msgp.Marshaler
func (z *MRFReplicateEntries) MarshalMsg(b []byte) (o []byte, err error) {
	o = msgp.Require(b, z.Msgsize())
	o = msgp.AppendMapHeader(o, 0)
	return
}

// UnmarshalMsg implements msgp.Unmarshaler
func (z *MRFReplicateEntries) UnmarshalMsg(bts []byte) (o []byte, err error) {
	_, bts, err = msgp.ReadMapHeaderBytes(bts)
	o = bts
	return
}

// Msgsize returns size
func (z *MRFReplicateEntries) Msgsize() (s int) { return msgp.MapHeaderSize }

// ---------- replicatedTargetInfo ----------

type replicationAction string

type replicatedTargetInfo struct {
	Arn                   string
	Size                  int64
	Duration              time.Duration
	ReplicationAction     replicationAction
	OpType                replication.Type
	ReplicationStatus     replication.StatusType
	PrevReplicationStatus replication.StatusType
	VersionPurgeStatus    VersionPurgeStatusType
	ResyncTimestamp       string
	ReplicationResynced   bool
	endpoint              string
	secure                bool
	Err                   error
}

func (rt replicatedTargetInfo) Empty() bool { return rt.Arn == "" }

// proxyResult stub
type proxyResult struct {
	Proxy bool
	Err   error
}

// ---------- replicationConfig ----------

type replicationConfig struct {
	Config  *replication.Config
	remotes *madmin.BucketTargets
}

func (c replicationConfig) Empty() bool { return c.Config == nil }

func (c replicationConfig) Replicate(_ replication.ObjectOpts) bool { return false }

func (c replicationConfig) Resync(_ context.Context, _ ObjectInfo, _ ReplicateDecision, _ map[string]replication.StatusType) ResyncDecision {
	return ResyncDecision{}
}

// ---------- replicationPoolOpts ----------

type replicationPoolOpts struct {
	Priority    string
	MaxWorkers  int
	MaxLWorkers int
}

// ---------- DeletedObjectReplicationInfo ----------

// DeletedObjectReplicationInfo has info on deleted object
type DeletedObjectReplicationInfo struct {
	DeletedObject
	Bucket    string
	EventType string
	OpType    replication.Type
	ResetID   string
	TargetArn string
}

// ToMRFEntry returns the relevant info needed by MRF
func (di DeletedObjectReplicationInfo) ToMRFEntry() MRFReplicateEntry {
	return MRFReplicateEntry{
		Bucket: di.Bucket,
		Object: di.ObjectName,
	}
}

// ToMRFEntry for ReplicateObjectInfo returns the relevant info needed by MRF
func (ri ReplicateObjectInfo) ToMRFEntry() MRFReplicateEntry {
	return MRFReplicateEntry{
		Bucket: ri.Bucket,
		Object: ri.Name,
	}
}

// ---------- mustReplicateOptions ----------

type mustReplicateOptions struct {
	status    replication.StatusType
	opType   replication.Type
	isMeta   bool
	ssec     bool
	userTags string
}

func (o mustReplicateOptions) ReplicationStatus() replication.StatusType { return o.status }

func (o ObjectInfo) getMustReplicateOptions(_ replication.Type, _ ObjectOptions) mustReplicateOptions {
	return mustReplicateOptions{}
}

func getMustReplicateOptions(_ map[string]string, _ string, _ replication.StatusType, _ replication.Type, _ ObjectOptions) mustReplicateOptions {
	return mustReplicateOptions{}
}

// ---------- No-op functions ----------

func getReplicationConfig(_ context.Context, _ string) (*replication.Config, error) {
	return nil, nil
}

func mustReplicate(_ context.Context, _, _ string, _ mustReplicateOptions) ReplicateDecision {
	return ReplicateDecision{}
}

func hasReplicationRules(_ context.Context, _ string, _ []ObjectToDelete) bool { return false }

func checkReplicateDelete(_ context.Context, _ string, _ ObjectToDelete, _ ObjectInfo, _ ObjectOptions, _ error) ReplicateDecision {
	return ReplicateDecision{}
}

func filterReplicationStatusMetadata(metadata map[string]string) map[string]string {
	return metadata
}

func scheduleReplication(_ context.Context, _ ObjectInfo, _ ObjectLayer, _ ReplicateDecision, _ replication.Type) {
}

func scheduleReplicationDelete(_ context.Context, _ DeletedObjectReplicationInfo, _ ObjectLayer) {}

func proxyGetToReplicationTarget(_ context.Context, _, _ string, _ *HTTPRangeSpec, _ http.Header, _ ObjectOptions, _ *madmin.BucketTargets) (*GetObjectReader, proxyResult, error) {
	return nil, proxyResult{}, nil
}

func getProxyTargets(_ context.Context, _, _ string, _ ObjectOptions) *madmin.BucketTargets {
	return nil
}

func proxyHeadToReplicationTarget(_ context.Context, _, _ string, _ *HTTPRangeSpec, _ ObjectOptions, _ *madmin.BucketTargets) (ObjectInfo, proxyResult) {
	return ObjectInfo{}, proxyResult{}
}

func proxyTaggingToRepTarget(_ context.Context, _, _ string, _ *tags.Tags, _ ObjectOptions, _ *madmin.BucketTargets) proxyResult {
	return proxyResult{}
}

func proxyGetTaggingToRepTarget(_ context.Context, _, _ string, _ ObjectOptions, _ *madmin.BucketTargets) (*tags.Tags, proxyResult) {
	return nil, proxyResult{}
}

func QueueReplicationHeal(_ context.Context, _ string, _ ObjectInfo, _ int) {}

func queueReplicationHeal(_ context.Context, _ string, _ ObjectInfo, _ replicationConfig, _ int) ReplicateObjectInfo {
	return ReplicateObjectInfo{}
}

func initBackgroundReplication(_ context.Context, _ ObjectLayer) {
	globalReplicationPool.Set(&ReplicationPool{})
	globalReplicationStats.Store(NewReplicationStats(context.TODO(), nil))
}

func getReplicationDiff(_ context.Context, _ ObjectLayer, _ string, _ madmin.ReplDiffOpts) (chan madmin.DiffInfo, error) {
	ch := make(chan madmin.DiffInfo)
	close(ch)
	return ch, nil
}

func extractReplicateDiffOpts(_ url.Values) madmin.ReplDiffOpts {
	return madmin.ReplDiffOpts{}
}

// equals matches k1 with all keys, returns true if one of them matches (case-insensitive)
func equals(k1 string, keys ...string) bool {
	for _, k2 := range keys {
		if strings.EqualFold(k1, k2) {
			return true
		}
	}
	return false
}

// ---------- Helper functions for ReplicationState ----------

func replicationStatusesMap(s string) map[string]replication.StatusType {
	if s == "" {
		return nil
	}
	targets := make(map[string]replication.StatusType)
	for _, segment := range strings.Split(s, ";") {
		if segment == "" {
			continue
		}
		parts := strings.SplitN(segment, "=", 2)
		if len(parts) == 2 {
			targets[parts[0]] = replication.StatusType(parts[1])
		}
	}
	return targets
}

func versionPurgeStatusesMap(s string) map[string]VersionPurgeStatusType {
	if s == "" {
		return nil
	}
	targets := make(map[string]VersionPurgeStatusType)
	for _, segment := range strings.Split(s, ";") {
		if segment == "" {
			continue
		}
		parts := strings.SplitN(segment, "=", 2)
		if len(parts) == 2 {
			targets[parts[0]] = VersionPurgeStatusType(parts[1])
		}
	}
	return targets
}

func getCompositeReplicationStatus(m map[string]replication.StatusType) replication.StatusType {
	if len(m) == 0 {
		return replication.StatusType("")
	}
	completed := 0
	for _, v := range m {
		switch v {
		case replication.Failed:
			return replication.Failed
		case replication.Completed, replication.CompletedLegacy:
			completed++
		}
	}
	if completed == len(m) {
		return replication.Completed
	}
	return replication.Pending
}

func getCompositeVersionPurgeStatus(m map[string]VersionPurgeStatusType) VersionPurgeStatusType {
	if len(m) == 0 {
		return VersionPurgeStatusType("")
	}
	completed := 0
	for _, v := range m {
		switch v {
		case replication.VersionPurgeFailed:
			return replication.VersionPurgeFailed
		case replication.VersionPurgeComplete:
			completed++
		}
	}
	if completed == len(m) {
		return replication.VersionPurgeComplete
	}
	return replication.VersionPurgePending
}

// ObjectInfo.ReplicationState returns ReplicationState using other internal replication metadata in ObjectInfo
func (o ObjectInfo) ReplicationState() ReplicationState {
	rs := ReplicationState{
		ReplicationStatusInternal:  o.ReplicationStatusInternal,
		VersionPurgeStatusInternal: o.VersionPurgeStatusInternal,
		ReplicateDecisionStr:       o.replicationDecision,
		Targets:                    make(map[string]replication.StatusType),
		PurgeTargets:               make(map[string]VersionPurgeStatusType),
		ResetStatusesMap:           make(map[string]string),
	}
	rs.Targets = replicationStatusesMap(o.ReplicationStatusInternal)
	rs.PurgeTargets = versionPurgeStatusesMap(o.VersionPurgeStatusInternal)
	for k, v := range o.UserDefined {
		if strings.HasPrefix(k, ReservedMetadataPrefixLower+ReplicationReset) {
			arn := strings.TrimPrefix(k, fmt.Sprintf("%s-", ReservedMetadataPrefixLower+ReplicationReset))
			rs.ResetStatusesMap[arn] = v
		}
	}
	return rs
}

// ObjectToDelete.ReplicationState returns ReplicationState
func (o ObjectToDelete) ReplicationState() ReplicationState {
	r := ReplicationState{
		ReplicationStatusInternal:  o.DeleteMarkerReplicationStatus,
		VersionPurgeStatusInternal: o.VersionPurgeStatuses,
		ReplicateDecisionStr:       o.ReplicateDecisionStr,
	}
	r.Targets = replicationStatusesMap(o.DeleteMarkerReplicationStatus)
	r.PurgeTargets = versionPurgeStatusesMap(o.VersionPurgeStatuses)
	return r
}

// VersionPurgeStatus returns a composite version purge status across targets
func (d *DeletedObject) VersionPurgeStatus() VersionPurgeStatusType {
	return d.ReplicationState.CompositeVersionPurgeStatus()
}

// DeleteMarkerReplicationStatus return composite replication status of delete marker across targets
func (d *DeletedObject) DeleteMarkerReplicationStatus() replication.StatusType {
	return d.ReplicationState.CompositeReplicationStatus()
}

// TargetReplicationStatus returns replication status for a specific ARN from ReplicateObjectInfo
func (ri ReplicateObjectInfo) TargetReplicationStatus(_ string) replication.StatusType {
	return ""
}

// TargetReplicationStatus returns replication status for a specific ARN from ObjectInfo
func (o ObjectInfo) TargetReplicationStatus(_ string) replication.StatusType {
	return ""
}

// ---------- Handler stubs ----------

// PutBucketReplicationConfigHandler - PUT /bucket?replication
func (api objectAPIHandlers) PutBucketReplicationConfigHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// GetBucketReplicationConfigHandler - GET /bucket?replication
func (api objectAPIHandlers) GetBucketReplicationConfigHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// DeleteBucketReplicationConfigHandler - DELETE /bucket?replication
func (api objectAPIHandlers) DeleteBucketReplicationConfigHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// GetBucketReplicationMetricsHandler - GET /bucket?replication-metrics
func (api objectAPIHandlers) GetBucketReplicationMetricsHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// GetBucketReplicationMetricsV2Handler - GET /bucket?replication-metrics=2
func (api objectAPIHandlers) GetBucketReplicationMetricsV2Handler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// ResetBucketReplicationStartHandler - PUT /bucket?replication-reset
func (api objectAPIHandlers) ResetBucketReplicationStartHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// ResetBucketReplicationStatusHandler - GET /bucket?replication-reset-status
func (api objectAPIHandlers) ResetBucketReplicationStatusHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}

// ValidateBucketReplicationCredsHandler - GET /bucket?replication-check
func (api objectAPIHandlers) ValidateBucketReplicationCredsHandler(w http.ResponseWriter, r *http.Request) {
	writeErrorResponse(r.Context(), w, errorCodes.ToAPIErr(ErrNotImplemented), r.URL)
}


func (b *BucketReplicationStats) hasReplicationUsage() bool {
	for _, s := range b.Stats {
		if s.hasReplicationUsage() {
			return true
		}
	}
	return false
}

// Ensure xhttp import is used
var _ = xhttp.AmzBucketReplicationStatus
