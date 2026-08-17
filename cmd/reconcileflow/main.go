// Command reconcileflow imports settlement batches from CSV or JSON files and
// reconciles them against merchant orders, printing a deterministic summary and
// writing an append-only audit trail.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"reconcileflow/internal/audit"
	"reconcileflow/internal/clock"
	"reconcileflow/internal/domain"
	"reconcileflow/internal/importer"
	"reconcileflow/internal/parser"
	"reconcileflow/internal/store"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "reconcileflow:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("reconcileflow", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "csv", "input format: csv or json")
	input := fs.String("input", "", "path to settlement batch file")
	orders := fs.String("orders", "", "path to merchant orders JSON file")
	auditPath := fs.String("audit", "", "path to write the audit trail (optional)")
	fixedTime := fs.String("time", "", "fixed import time RFC3339 (optional, for determinism)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *input == "" {
		return errors.New("--input is required")
	}

	data, err := os.ReadFile(*input)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	orderStore := store.NewOrderStore()
	if *orders != "" {
		if err := loadOrders(*orders, orderStore); err != nil {
			return fmt.Errorf("load orders: %w", err)
		}
	}

	clk := clock.Clock(clock.System{})
	if *fixedTime != "" {
		t, err := time.Parse(time.RFC3339, *fixedTime)
		if err != nil {
			return fmt.Errorf("parse --time: %w", err)
		}
		clk = clock.NewFake(t)
	}

	imp := importer.New(importer.Dependencies{
		Orders: orderStore,
		Clock:  clk,
	})

	out, err := imp.Import(parser.Format(*format), data)
	if err != nil {
		return fmt.Errorf("import: %w", err)
	}

	if err := out.Summary.Render(stdout); err != nil {
		return err
	}
	if len(out.Quarantined) > 0 {
		fmt.Fprintln(stdout, "quarantine:")
		for _, q := range out.Quarantined {
			fmt.Fprintf(stdout, "  row %d: %s\n", q.Index, q.Reason.Error())
		}
	}
	if len(out.ReviewCases) > 0 {
		fmt.Fprintln(stdout, "review cases:")
		for _, c := range out.ReviewCases {
			fmt.Fprintf(stdout, "  %s %s ref=%s\n", c.ID, c.Class, c.OrderRef)
		}
	}

	if *auditPath != "" {
		if err := writeAudit(*auditPath, out.Audit); err != nil {
			return fmt.Errorf("write audit: %w", err)
		}
	}
	return nil
}

// loadOrders decodes a JSON array of order objects into the store.
func loadOrders(path string, s *store.OrderStore) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var raws []map[string]interface{}
	if err := json.Unmarshal(data, &raws); err != nil {
		return err
	}
	for _, r := range raws {
		o := domain.Order{
			ID:         domain.OrderID(asString(r["id"])),
			MerchantID: domain.MerchantID(asString(r["merchant_id"])),
			OrderRef:   strings.ToUpper(asString(r["order_ref"])),
			Amount: domain.Money{
				AmountMinor: asInt64(r["amount_minor"]),
				Currency:    strings.ToUpper(asString(r["currency"])),
			},
			CreatedAt: parseJSONTime(r["created_at"]),
		}
		s.Add(o)
	}
	return nil
}

func asString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asInt64(v interface{}) int64 {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return 0
}

func parseJSONTime(v interface{}) time.Time {
	if s, ok := v.(string); ok {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func writeAudit(path string, entries []audit.Entry) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, e := range entries {
		fmt.Fprintf(f, "%d\t%s\t%s/%s\t%s\t%s\t%s\n",
			e.Sequence, e.Action, e.Scope.MerchantID, e.Scope.Provider,
			e.RecordedAt.Format(time.RFC3339), e.RecordID, e.Detail)
	}
	return nil
}
