// Package importer orchestrates the reconciliation workflow: parsing,
// normalization, validation, deduplication, paging, matching, review, audit and
// summary. It ties the other packages together without owning business rules.
package importer

import (
	"fmt"
	"time"

	"reconcileflow/internal/audit"
	"reconcileflow/internal/checkpoint"
	"reconcileflow/internal/clock"
	"reconcileflow/internal/dedup"
	"reconcileflow/internal/domain"
	"reconcileflow/internal/matcher"
	"reconcileflow/internal/normalizer"
	"reconcileflow/internal/paging"
	"reconcileflow/internal/parser"
	"reconcileflow/internal/quarantine"
	"reconcileflow/internal/review"
	"reconcileflow/internal/summary"
	"reconcileflow/internal/validator"
)

// OrderSource provides orders for matching by merchant.
type OrderSource interface {
	ByMerchant(domain.MerchantID) []domain.Order
}

// Dependencies are the collaborators the importer drives. Nil fields are
// replaced with sensible defaults by New.
type Dependencies struct {
	Normalizer *normalizer.Normalizer
	Validator  *validator.Validator
	Matcher    *matcher.Matcher
	Quarantine *quarantine.Store
	Dedup      *dedup.Store
	Checkpoint *checkpoint.Store
	Audit      *audit.Store
	Review     *review.Store
	Orders     OrderSource
	Clock      clock.Clock
	// PageSize limits how many records are committed per Import call. A zero
	// value commits all records in a single call. A positive value enables
	// resumable paging: successive calls resume from the saved checkpoint.
	PageSize int

	// quarantineSeen deduplicates quarantined rows across import attempts so
	// that the same malformed row is not recorded twice in the quarantine
	// store or audit trail. It is always initialized by New; callers should
	// leave it nil.
	quarantineSeen *stringSet
}

// Importer runs the reconciliation workflow for settlement batches.
type Importer struct {
	deps Dependencies
}

// New returns an Importer with default dependencies filling any nil fields.
func New(d Dependencies) *Importer {
	return &Importer{deps: ensureDependencies(&d)}
}

// Outcome captures the result of a single Import call.
type Outcome struct {
	Batch        domain.Batch
	Records      []domain.Record
	Quarantined  []quarantine.Entry
	Deduplicated int
	MatchResults []matcher.Result
	ReviewCases  []review.Case
	Summary      summary.Summary
	Audit        []audit.Entry
	// Done reports whether all records in the batch have been committed. With
	// paging enabled, callers repeat Import until Done is true.
	Done bool
}

// Import parses a batch payload, normalizes and validates its records, commits a
// page of records (deduplicating against prior imports), matches the committed
// records against orders, and records audit, review and summary output. With a
// positive PageSize the call resumes from the last saved checkpoint.
func (im *Importer) Import(format parser.Format, data []byte) (*Outcome, error) {
	p, err := parser.Select(format)
	if err != nil {
		return nil, err
	}
	raw, err := p.Parse(data)
	if err != nil {
		return nil, err
	}
	mid, prov, err := batchScope(raw)
	if err != nil {
		return nil, err
	}
	scope := domain.Scope{MerchantID: mid, Provider: prov}
	now := im.deps.Clock.Now()

	out := &Outcome{
		Batch: domain.Batch{MerchantID: mid, Provider: prov},
	}

	// Normalize and validate every record. Malformed rows are quarantined.
	valid := make([]domain.Record, 0, len(raw))
	for i, r := range raw {
		rec, err := im.deps.Normalizer.Normalize(r)
		if err != nil {
			reason := asReason(err)
			if im.addQuarantine(scope, i, r, reason, now) {
				out.Quarantined = append(out.Quarantined, quarantine.Entry{Index: i, Raw: r, Reason: reason})
			}
			continue
		}
		if err := im.deps.Validator.Validate(rec); err != nil {
			reason := asReason(err)
			if im.addQuarantine(scope, i, r, reason, now) {
				out.Quarantined = append(out.Quarantined, quarantine.Entry{Index: i, Raw: r, Reason: reason})
			}
			continue
		}
		valid = append(valid, rec)
	}

	// Stable ordering and resumable paging.
	paging.Sort(valid)
	cursor := resumeFrom(im.deps.Checkpoint, mid, prov)
	page := paging.Page(valid, cursor, im.deps.PageSize)

	// Commit the page: dedup against prior imports, marking only newly
	// committed records.
	for _, r := range page {
		key := dedup.KeyFor(r)
		if !im.deps.Dedup.Mark(key) {
			out.Deduplicated++
			auditRecord(im.deps.Audit, scope, r, audit.ActionDeduplicated, now, "duplicate import skipped")
			continue
		}
		out.Records = append(out.Records, r)
		out.Batch.Records = append(out.Batch.Records, r)
		auditRecord(im.deps.Audit, scope, r, audit.ActionImported, now, "record imported")
	}

	// Match the newly committed records against orders.
	orders := im.deps.Orders.ByMerchant(mid)
	results := im.deps.Matcher.Match(out.Records, orders)
	out.MatchResults = results
	recordByID := make(map[domain.RecordID]domain.Record, len(out.Records))
	for _, r := range out.Records {
		recordByID[r.ID] = r
	}
	for _, r := range results {
		// Use the settlement record's own occurred_at so the audit trail
		// reflects the event time of the underlying record, not the import
		// time. Missing orders have no record and keep a zero time.
		var occ time.Time
		if rec, ok := recordByID[r.RecordID]; ok {
			occ = rec.OccurredAt
		}
		auditRecord(im.deps.Audit, scope, domain.Record{ID: r.RecordID, OccurredAt: occ},
			audit.ActionMatched, now, fmt.Sprintf("%s ref=%s", r.Class, r.OrderRef))
	}

	// Review cases for unresolved differences among committed records.
	cases := review.FromResults(results, now)
	im.deps.Review.Add(cases...)
	out.ReviewCases = cases
	for _, c := range cases {
		auditRecord(im.deps.Audit, scope, domain.Record{ID: c.RecordID, OccurredAt: c.CreatedAt},
			audit.ActionReviewed, now, fmt.Sprintf("%s %s", c.Class, c.ID))
	}

	// Persist the checkpoint so interrupted imports can resume without loss or
	// duplication. The cursor advances to the last record of the committed
	// page, even if some were deduped, so progress is monotonic.
	if last, ok := paging.LastCursor(page); ok {
		im.deps.Checkpoint.Save(checkpoint.Checkpoint{
			MerchantID: mid,
			Provider:   prov,
			Cursor:     last,
			Count:      im.deps.Dedup.Len(),
			SavedAt:    now,
		})
		auditEntry(im.deps.Audit, scope, audit.ActionCheckpointed, now,
			fmt.Sprintf("checkpoint at %s", formatCursor(last)))
	}

	// Build the per-call summary.
	out.Summary = summary.From(results, mid, prov,
		len(out.Records), len(out.Quarantined), out.Deduplicated, len(cases))
	auditEntry(im.deps.Audit, scope, audit.ActionSummarized, now, "summary rendered")
	out.Audit = im.deps.Audit.All()
	out.Done = im.deps.PageSize == 0 || len(page) < im.deps.PageSize
	return out, nil
}

// addQuarantine appends a quarantined entry, deduplicating retries so that the
// same malformed row is not recorded twice across import attempts. It returns
// true when the entry was newly recorded and false when it was already seen.
func (im *Importer) addQuarantine(scope domain.Scope, index int, raw parser.RawRecord, reason domain.Reason, now time.Time) bool {
	key := quarantineFingerprint(scope, raw)
	if im.deps.quarantineSeen.Has(key) {
		return false
	}
	im.deps.quarantineSeen.Add(key)
	e := quarantine.Entry{Index: index, Raw: raw, Reason: reason}
	im.deps.Quarantine.Add(e)
	auditEntry(im.deps.Audit, scope, audit.ActionQuarantined, now, reason.Error())
	return true
}

// auditEntry writes a scope-level (non-record) audit entry.
func auditEntry(a *audit.Store, scope domain.Scope, action audit.Action, now time.Time, detail string) {
	a.Append(audit.Entry{
		Action:     action,
		Scope:      scope,
		RecordedAt: now,
		Detail:     detail,
	})
}

// auditRecord appends an audit entry tied to a specific record.
func auditRecord(a *audit.Store, scope domain.Scope, r domain.Record, action audit.Action, now time.Time, detail string) audit.Entry {
	return a.Append(audit.Entry{
		Action:     action,
		Scope:      scope,
		RecordID:   r.ID,
		OccurredAt: r.OccurredAt,
		RecordedAt: now,
		Detail:     detail,
	})
}

// formatCursor renders a cursor for audit detail.
func formatCursor(c paging.Cursor) string {
	return fmt.Sprintf("%s/%s", c.OccurredAt.Format(time.RFC3339), c.RecordID)
}
