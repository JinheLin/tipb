// Copyright 2026 PingCAP, Inc.

package tipb

import (
	"testing"

	"github.com/gogo/protobuf/proto"
)

// legacyExecutorExecutionSummary models a consumer generated before the FTS
// execution summary field was added.
type legacyExecutorExecutionSummary struct {
	TimeProcessedNs *uint64 `protobuf:"varint,1,opt,name=time_processed_ns,json=timeProcessedNs" json:"time_processed_ns,omitempty"`
}

func (m *legacyExecutorExecutionSummary) Reset()         { *m = legacyExecutorExecutionSummary{} }
func (m *legacyExecutorExecutionSummary) String() string { return proto.CompactTextString(m) }
func (*legacyExecutorExecutionSummary) ProtoMessage()    {}

func TestLegacyReaderIgnoresFTSExecutionSummary(t *testing.T) {
	timeProcessedNs := uint64(42)
	shardCount := uint64(3)
	encoded, err := proto.Marshal(&ExecutorExecutionSummary{
		TimeProcessedNs: &timeProcessedNs,
		Fts: &FTSExecutionSummary{
			ShardCount: &shardCount,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	legacy := &legacyExecutorExecutionSummary{}
	if err := proto.Unmarshal(encoded, legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.TimeProcessedNs == nil || *legacy.TimeProcessedNs != timeProcessedNs {
		t.Fatalf("unexpected legacy time_processed_ns: %v", legacy.TimeProcessedNs)
	}
}

func TestNewReaderDistinguishesAbsentAndZeroFTSExecutionSummary(t *testing.T) {
	timeProcessedNs := uint64(42)
	oldEncoded, err := proto.Marshal(&legacyExecutorExecutionSummary{
		TimeProcessedNs: &timeProcessedNs,
	})
	if err != nil {
		t.Fatal(err)
	}

	fromOldWriter := &ExecutorExecutionSummary{}
	if err := proto.Unmarshal(oldEncoded, fromOldWriter); err != nil {
		t.Fatal(err)
	}
	if fromOldWriter.Fts != nil {
		t.Fatalf("expected absent FTS summary, got %v", fromOldWriter.Fts)
	}
	if fromOldWriter.TimeProcessedNs == nil || *fromOldWriter.TimeProcessedNs != timeProcessedNs {
		t.Fatalf("unexpected time_processed_ns: %v", fromOldWriter.TimeProcessedNs)
	}

	zeroEncoded, err := proto.Marshal(&ExecutorExecutionSummary{
		Fts: &FTSExecutionSummary{},
	})
	if err != nil {
		t.Fatal(err)
	}

	fromNewWriter := &ExecutorExecutionSummary{}
	if err := proto.Unmarshal(zeroEncoded, fromNewWriter); err != nil {
		t.Fatal(err)
	}
	if fromNewWriter.Fts == nil {
		t.Fatal("expected present zero-valued FTS summary")
	}
}
