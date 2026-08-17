package importer

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"reconcileflow/internal/audit"
	"reconcileflow/internal/checkpoint"
	"reconcileflow/internal/clock"
	"reconcileflow/internal/dedup"
	"reconcileflow/internal/domain"
	"reconcileflow/internal/matcher"
	"reconcileflow/internal/normalizer"
	"reconcileflow/internal/parser"
	"reconcileflow/internal/quarantine"
	"reconcileflow/internal/review"
	"reconcileflow/internal/store"
	"reconcileflow/internal/validator"
)

// asReason converts an error into a domain.Reason, preserving typed reasons.
func asReason(err error) domain.Reason {
	if r, ok := err.(domain.Reason); ok {
		return r
	}
	return domain.NewReason("error", err.Error())
}

// batchScope determines the (merchant, provider) scope of a batch from its raw
// records. The first record with both fields is authoritative; if none is found
// the batch is malformed at the scope level.
func batchScope(raw []parser.RawRecord) (domain.MerchantID, domain.Provider, error) {
	for _, r := range raw {
		if r.MerchantID != "" && r.Provider != "" {
			return domain.MerchantID(r.MerchantID), domain.Provider(r.Provider), nil
		}
	}
	return "", "", errors.New("importer: cannot determine batch merchant or provider")
}

// resumeFrom returns the cursor to resume from for the scope, if a checkpoint
// exists.
func resumeFrom(cp *checkpoint.Store, mid domain.MerchantID, p domain.Provider) pagingCursor {
	c, ok := cp.Load(mid, p)
	if !ok {
		return pagingCursor{}
	}
	return pagingCursor{c.Cursor}
}

// pagingCursor is a local alias to avoid an import cycle helper; it wraps the
// paging.Cursor used for resumption.
type pagingCursor struct {
	cursor
}

// cursor is re-exported here only to satisfy the alias without a direct import
// in this file; the real type lives in the paging package and is used via
// ensureDependencies and the importer.
type cursor = struct {
	OccurredAt time.Time
	RecordID   domain.RecordID
}

// stringSet is a small concurrency-safe set of strings used to deduplicate
// quarantined rows across import attempts.
type stringSet struct {
	mu sync.Mutex
	m  map[string]struct{}
}

func newStringSet() *stringSet { return &stringSet{m: make(map[string]struct{})} }

func (s *stringSet) Has(k string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.m[k]
	return ok
}

func (s *stringSet) Add(k string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = struct{}{}
}

// quarantineFingerprint builds a stable key for a raw record so that the same
// malformed row is not quarantined twice on retry. It prefers the record id and
// falls back to a sorted fingerprint of the raw fields.
func quarantineFingerprint(scope domain.Scope, raw parser.RawRecord) string {
	if id := strings.TrimSpace(raw.RecordID); id != "" {
		return fmt.Sprintf("%s|%s|%s", scope.MerchantID, scope.Provider, id)
	}
	keys := make([]string, 0, len(raw.Raw))
	for k := range raw.Raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|", scope.MerchantID, scope.Provider)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s;", k, raw.Raw[k])
	}
	return b.String()
}

// ensureDependencies fills in sensible defaults for nil dependencies so the
// importer is usable with zero configuration in tests and the CLI.
func ensureDependencies(d *Dependencies) Dependencies {
	out := *d
	if out.Normalizer == nil {
		out.Normalizer = normalizer.New()
	}
	if out.Validator == nil {
		out.Validator = validator.New(out.Clock)
	}
	if out.Matcher == nil {
		out.Matcher = matcher.New()
	}
	if out.Quarantine == nil {
		out.Quarantine = quarantine.NewStore()
	}
	if out.Dedup == nil {
		out.Dedup = dedup.NewStore()
	}
	if out.Checkpoint == nil {
		out.Checkpoint = checkpoint.NewStore()
	}
	if out.Audit == nil {
		out.Audit = audit.NewStore()
	}
	if out.Review == nil {
		out.Review = review.NewStore()
	}
	if out.Orders == nil {
		out.Orders = store.NewOrderStore()
	}
	if out.Clock == nil {
		out.Clock = clock.System{}
	}
	if out.quarantineSeen == nil {
		out.quarantineSeen = newStringSet()
	}
	return out
}
