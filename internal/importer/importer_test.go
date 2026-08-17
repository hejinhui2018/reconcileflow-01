package importer

import (
	"testing"
	"time"

	"reconcileflow/internal/audit"
	"reconcileflow/internal/clock"
	"reconcileflow/internal/domain"
	"reconcileflow/internal/parser"
	"reconcileflow/internal/store"
)

func fixedNow() time.Time {
	return time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
}

// ordersForAcme mirrors fixtures/orders.json for the m_acme merchant.
func ordersForAcme() *store.OrderStore {
	s := store.NewOrderStore()
	s.Add(
		domain.Order{ID: "ORD-1001", MerchantID: "m_acme", OrderRef: "REF-A1001", Amount: domain.Money{AmountMinor: 2500, Currency: "USD"}},
		domain.Order{ID: "ORD-1002", MerchantID: "m_acme", OrderRef: "REF-A1002", Amount: domain.Money{AmountMinor: 1999, Currency: "USD"}},
		domain.Order{ID: "ORD-1003", MerchantID: "m_acme", OrderRef: "REF-A1003", Amount: domain.Money{AmountMinor: 5000, Currency: "USD"}},
		domain.Order{ID: "ORD-1004", MerchantID: "m_acme", OrderRef: "REF-A1004", Amount: domain.Money{AmountMinor: 1200, Currency: "USD"}},
		domain.Order{ID: "ORD-1005", MerchantID: "m_acme", OrderRef: "REF-A1005", Amount: domain.Money{AmountMinor: 8800, Currency: "USD"}},
	)
	return s
}

// csvAcme mirrors fixtures/settlements.csv.
const csvAcme = `record_id,merchant_id,provider,order_ref,amount,currency,occurred_at
TXN-0001,m_acme,stripe,ref-a1001,25.00,USD,2026-07-01T11:00:00Z
TXN-0002,m_acme,stripe,ref-a1002,19.99,USD,2026-07-02T11:00:00Z
TXN-0003,m_acme,stripe,ref-a1003,50.00,USD,2026-07-03T11:00:00Z
TXN-0003,m_acme,stripe,ref-a1003,50.00,USD,2026-07-03T11:30:00Z
TXN-0004,m_acme,stripe,ref-a1004,12.50,USD,2026-07-04T11:00:00Z
TXN-0005,m_acme,stripe,ref-a1006,42.00,USD,2026-07-06T11:00:00Z
,m_acme,stripe,ref-a1007,99.00,USD,2026-07-07T11:00:00Z
TXN-0008,m_acme,stripe,ref-a1008,abc,USD,2026-07-08T11:00:00Z
`

// TestImportEndToEnd drives the full workflow with the CSV fixture: parsing,
// normalization, validation, quarantine, dedup, paging, matching, review,
// checkpoint and summary. It asserts the concrete expected outcome.
func TestImportEndToEnd(t *testing.T) {
	imp := New(Dependencies{
		Orders: ordersForAcme(),
		Clock:  clock.NewFake(fixedNow()),
	})
	out, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if !out.Done {
		t.Fatal("single-call import (PageSize=0) should be done")
	}

	// 6 valid records, but the second TXN-0003 is a duplicate (same record id)
	// and is deduplicated, leaving 5 committed.
	if len(out.Records) != 5 {
		t.Errorf("imported = %d want 5", len(out.Records))
	}
	if out.Deduplicated != 1 {
		t.Errorf("deduplicated = %d want 1", out.Deduplicated)
	}
	// Two malformed rows: empty record_id and unparseable amount.
	if len(out.Quarantined) != 2 {
		t.Errorf("quarantined = %d want 2", len(out.Quarantined))
	}

	// Matching: 3 matched, 1 amount_mismatch, 1 unmatched, 1 missing order.
	if out.Summary.Matched != 3 {
		t.Errorf("matched = %d want 3", out.Summary.Matched)
	}
	if out.Summary.AmountMismatch != 1 {
		t.Errorf("amount_mismatch = %d want 1", out.Summary.AmountMismatch)
	}
	if out.Summary.Unmatched != 1 {
		t.Errorf("unmatched = %d want 1", out.Summary.Unmatched)
	}
	if out.Summary.Missing != 1 {
		t.Errorf("missing = %d want 1", out.Summary.Missing)
	}
	if out.Summary.Duplicated != 0 {
		t.Errorf("duplicated = %d want 0", out.Summary.Duplicated)
	}

	// Review cases: amount_mismatch + unmatched (missing orders are resolved).
	if len(out.ReviewCases) != 2 {
		t.Errorf("review cases = %d want 2", len(out.ReviewCases))
	}

	// Net amount is the sum of matched actuals: 2500 + 1999 + 5000 = 9499.
	if out.Summary.NetAmount.AmountMinor != 9499 || out.Summary.NetAmount.Currency != "USD" {
		t.Errorf("net = %+v want 9499 USD", out.Summary.NetAmount)
	}

	// Checkpoint persisted at the last committed record (TXN-0005).
	cp, ok := imp.deps.Checkpoint.Load("m_acme", "stripe")
	if !ok {
		t.Fatal("checkpoint not saved")
	}
	if cp.Cursor.RecordID != "TXN-0005" {
		t.Errorf("checkpoint cursor = %s want TXN-0005", cp.Cursor.RecordID)
	}
	if cp.Count != 5 {
		t.Errorf("checkpoint count = %d want 5", cp.Count)
	}

	// Audit trail is non-empty and strictly monotonic in sequence.
	if len(out.Audit) == 0 {
		t.Fatal("audit trail empty")
	}
	for i, e := range out.Audit {
		if e.Sequence != i+1 {
			t.Fatalf("audit[%d].Sequence = %d want %d", i, e.Sequence, i+1)
		}
	}
}

// TestPagingResume verifies that a positive PageSize commits records in
// successive calls, advancing the (occurred_at, record_id) checkpoint so that
// no record is lost or duplicated across pages.
func TestPagingResume(t *testing.T) {
	clk := clock.NewFake(fixedNow())
	imp := New(Dependencies{
		Orders:   ordersForAcme(),
		Clock:    clk,
		PageSize: 2,
	})

	// Page 1: TXN-0001, TXN-0002 (both new).
	out1, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if out1.Done {
		t.Fatal("page 1 should not be done")
	}
	if len(out1.Records) != 2 {
		t.Errorf("page 1 records = %d want 2", len(out1.Records))
	}
	// Malformed rows are quarantined on the first call only.
	if len(out1.Quarantined) != 2 {
		t.Errorf("page 1 quarantined = %d want 2", len(out1.Quarantined))
	}

	// Page 2: two TXN-0003 rows; first is new, second is deduplicated.
	clk.Advance(time.Second)
	out2, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if out2.Done {
		t.Fatal("page 2 should not be done")
	}
	if len(out2.Records) != 1 {
		t.Errorf("page 2 records = %d want 1", len(out2.Records))
	}
	if out2.Deduplicated != 1 {
		t.Errorf("page 2 dedup = %d want 1", out2.Deduplicated)
	}
	// Quarantine dedup: the same malformed rows must not reappear.
	if len(out2.Quarantined) != 0 {
		t.Errorf("page 2 quarantined = %d want 0 (deduped)", len(out2.Quarantined))
	}

	// Page 3: TXN-0004, TXN-0005 (both new).
	clk.Advance(time.Second)
	out3, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if out3.Done {
		t.Fatal("page 3 should not be done")
	}
	if len(out3.Records) != 2 {
		t.Errorf("page 3 records = %d want 2", len(out3.Records))
	}

	// Page 4: no records remaining.
	clk.Advance(time.Second)
	out4, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if !out4.Done {
		t.Fatal("page 4 should be done")
	}
	if len(out4.Records) != 0 {
		t.Errorf("page 4 records = %d want 0", len(out4.Records))
	}

	// Total committed across pages equals the single-call result.
	total := len(out1.Records) + len(out2.Records) + len(out3.Records) + len(out4.Records)
	if total != 5 {
		t.Errorf("total committed = %d want 5", total)
	}
}

// TestIdempotentRetry verifies that re-importing a batch after a checkpoint
// loss deduplicates all previously committed records without double-counting.
func TestIdempotentRetry(t *testing.T) {
	clk := clock.NewFake(fixedNow())
	imp := New(Dependencies{
		Orders: ordersForAcme(),
		Clock:  clk,
	})
	out1, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if len(out1.Records) != 5 {
		t.Fatalf("first import records = %d want 5", len(out1.Records))
	}

	// Simulate checkpoint loss (e.g. process restart lost the in-memory
	// checkpoint but retained the dedup store). Re-importing must deduplicate
	// every previously committed record.
	imp.deps.Checkpoint.Clear("m_acme", "stripe")
	clk.Advance(time.Minute)
	out2, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if len(out2.Records) != 0 {
		t.Errorf("retry records = %d want 0", len(out2.Records))
	}
	// The batch has 6 valid rows (including the duplicate TXN-0003); all are
	// already in the dedup store, so all 6 are deduplicated.
	if out2.Deduplicated != 6 {
		t.Errorf("retry dedup = %d want 6", out2.Deduplicated)
	}
	// Quarantine dedup: no new quarantined entries on retry.
	if len(out2.Quarantined) != 0 {
		t.Errorf("retry quarantined = %d want 0", len(out2.Quarantined))
	}
}

// TestQuarantineDedup verifies that the quarantine store, audit trail and
// outcome slice all agree: a malformed row is recorded exactly once even when
// the batch is re-imported.
func TestQuarantineDedup(t *testing.T) {
	clk := clock.NewFake(fixedNow())
	imp := New(Dependencies{
		Orders: ordersForAcme(),
		Clock:  clk,
	})
	out1, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if len(out1.Quarantined) != 2 {
		t.Fatalf("first import quarantined = %d want 2", len(out1.Quarantined))
	}

	imp.deps.Checkpoint.Clear("m_acme", "stripe")
	clk.Advance(time.Minute)
	out2, err := imp.Import(parser.FormatCSV, []byte(csvAcme))
	if err != nil {
		t.Fatal(err)
	}
	if len(out2.Quarantined) != 0 {
		t.Errorf("retry quarantined = %d want 0", len(out2.Quarantined))
	}
	if imp.deps.Quarantine.Len() != 2 {
		t.Errorf("quarantine store len = %d want 2", imp.deps.Quarantine.Len())
	}
	quarantinedAudit := imp.deps.Audit.ByAction(audit.ActionQuarantined)
	if len(quarantinedAudit) != 2 {
		t.Errorf("quarantined audit entries = %d want 2", len(quarantinedAudit))
	}
}

// TestMerchantProviderIsolation verifies that the same record id in different
// (merchant, provider) scopes is committed independently: dedup, checkpoint
// and quarantine never cross scope boundaries.
func TestMerchantProviderIsolation(t *testing.T) {
	orders := store.NewOrderStore()
	orders.Add(
		domain.Order{ID: "O1", MerchantID: "m1", OrderRef: "REF-X", Amount: domain.Money{AmountMinor: 100, Currency: "USD"}},
		domain.Order{ID: "O2", MerchantID: "m2", OrderRef: "REF-X", Amount: domain.Money{AmountMinor: 200, Currency: "USD"}},
	)
	imp := New(Dependencies{
		Orders: orders,
		Clock:  clock.NewFake(fixedNow()),
	})

	batch1 := []byte("record_id,merchant_id,provider,order_ref,amount,currency,occurred_at\n" +
		"R1,m1,stripe,ref-x,1.00,USD,2026-07-01T00:00:00Z\n")
	batch2 := []byte("record_id,merchant_id,provider,order_ref,amount,currency,occurred_at\n" +
		"R1,m2,adyen,ref-x,2.00,USD,2026-07-01T00:00:00Z\n")

	out1, err := imp.Import(parser.FormatCSV, batch1)
	if err != nil {
		t.Fatal(err)
	}
	if len(out1.Records) != 1 {
		t.Fatalf("batch1 records = %d want 1", len(out1.Records))
	}
	out2, err := imp.Import(parser.FormatCSV, batch2)
	if err != nil {
		t.Fatal(err)
	}
	if len(out2.Records) != 1 {
		t.Fatalf("batch2 records = %d want 1 (same id, different scope)", len(out2.Records))
	}

	// Checkpoints are scoped independently.
	cp1, ok1 := imp.deps.Checkpoint.Load("m1", "stripe")
	if !ok1 || cp1.Cursor.RecordID != "R1" {
		t.Errorf("m1/stripe checkpoint = %+v ok=%v", cp1, ok1)
	}
	cp2, ok2 := imp.deps.Checkpoint.Load("m2", "adyen")
	if !ok2 || cp2.Cursor.RecordID != "R1" {
		t.Errorf("m2/adyen checkpoint = %+v ok=%v", cp2, ok2)
	}

	// Dedup store holds both records (different scopes).
	if imp.deps.Dedup.Len() != 2 {
		t.Errorf("dedup len = %d want 2", imp.deps.Dedup.Len())
	}
}

// TestAuditMatchedUsesSettlementTime verifies that "matched" audit entries
// record the settlement's occurred_at, not the import time, so the audit trail
// faithfully reflects the event time of the underlying record.
func TestAuditMatchedUsesSettlementTime(t *testing.T) {
	now := fixedNow()
	imp := New(Dependencies{
		Orders: ordersForAcme(),
		Clock:  clock.NewFake(now),
	})
	if _, err := imp.Import(parser.FormatCSV, []byte(csvAcme)); err != nil {
		t.Fatal(err)
	}

	matched := imp.deps.Audit.ByAction(audit.ActionMatched)
	// 5 committed records + 1 missing order = 6 matcher results.
	if len(matched) != 6 {
		t.Fatalf("matched audit = %d want 6", len(matched))
	}
	for _, e := range matched {
		if e.RecordID == "" {
			// Missing order has no settlement record; zero time is expected.
			continue
		}
		if e.OccurredAt.Equal(now) {
			t.Errorf("audit %s: OccurredAt = import time, want settlement time", e.RecordID)
		}
		if e.OccurredAt.IsZero() {
			t.Errorf("audit %s: OccurredAt is zero, want settlement time", e.RecordID)
		}
	}
}

// TestJSONImport verifies the JSON parser path and a different provider scope.
func TestJSONImport(t *testing.T) {
	imp := New(Dependencies{
		Orders: ordersForAcme(),
		Clock:  clock.NewFake(fixedNow()),
	})
	data := []byte(`{"records": [
	  {"record_id": "TXN-2001", "merchant_id": "m_acme", "provider": "adyen", "order_ref": "REF-A1001", "amount": "25.00", "currency": "USD", "occurred_at": "2026-07-01T11:00:00Z"},
	  {"record_id": "TXN-2002", "merchant_id": "m_acme", "provider": "adyen", "order_ref": "REF-A1004", "amount": "12.00", "currency": "USD", "occurred_at": "2026-07-04T11:00:00Z"},
	  {"record_id": "TXN-2003", "merchant_id": "m_acme", "provider": "adyen", "order_ref": "REF-A2002", "amount": "7.50", "currency": "USD", "occurred_at": "2026-07-09T11:00:00Z"}
	]}`)
	out, err := imp.Import(parser.FormatJSON, data)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Records) != 3 {
		t.Fatalf("imported = %d want 3", len(out.Records))
	}
	// TXN-2001 matches ORD-1001, TXN-2002 matches ORD-1004, TXN-2003 is unmatched.
	if out.Summary.Matched != 2 {
		t.Errorf("matched = %d want 2", out.Summary.Matched)
	}
	if out.Summary.Unmatched != 1 {
		t.Errorf("unmatched = %d want 1", out.Summary.Unmatched)
	}
	// The adyen checkpoint is independent of the stripe checkpoint.
	if _, ok := imp.deps.Checkpoint.Load("m_acme", "adyen"); !ok {
		t.Fatal("adyen checkpoint not saved")
	}
}
