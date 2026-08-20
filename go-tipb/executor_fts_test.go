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

func TestFTSExecutionSummaryPreservesOptionalDerivedFields(t *testing.T) {
	queryTokenCount := uint64(3)
	rowLookupCount := uint64(7)
	encoded, err := proto.Marshal(&ExecutorExecutionSummary{
		Fts: &FTSExecutionSummary{
			QueryTokenCount: &queryTokenCount,
			RowLookupCount:  &rowLookupCount,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	decoded := &ExecutorExecutionSummary{}
	if err := proto.Unmarshal(encoded, decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Fts == nil || decoded.Fts.QueryTokenCount == nil {
		t.Fatal("expected present FTS query token count")
	}
	if got := decoded.Fts.GetQueryTokenCount(); got != queryTokenCount {
		t.Fatalf("unexpected FTS query token count: got %d, want %d", got, queryTokenCount)
	}
	if decoded.Fts.RowLookupCount == nil {
		t.Fatal("expected present FTS row lookup count")
	}
	if got := decoded.Fts.GetRowLookupCount(); got != rowLookupCount {
		t.Fatalf("unexpected FTS row lookup count: got %d, want %d", got, rowLookupCount)
	}

	emptyEncoded, err := proto.Marshal(&ExecutorExecutionSummary{
		Fts: &FTSExecutionSummary{},
	})
	if err != nil {
		t.Fatal(err)
	}
	emptyDecoded := &ExecutorExecutionSummary{}
	if err := proto.Unmarshal(emptyEncoded, emptyDecoded); err != nil {
		t.Fatal(err)
	}
	if emptyDecoded.Fts == nil {
		t.Fatal("expected present zero-valued FTS summary")
	}
	if emptyDecoded.Fts.QueryTokenCount != nil {
		t.Fatalf("expected absent FTS query token count, got %d", emptyDecoded.Fts.GetQueryTokenCount())
	}
	if emptyDecoded.Fts.RowLookupCount != nil {
		t.Fatalf("expected absent FTS row lookup count, got %d", emptyDecoded.Fts.GetRowLookupCount())
	}
}
