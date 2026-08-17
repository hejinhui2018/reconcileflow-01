package domain

// Batch is a collection of settlement records scoped to a single merchant and
// provider. Batches are the unit of import for the pipeline.
type Batch struct {
	MerchantID MerchantID
	Provider   Provider
	Records    []Record
}

// Scope returns the (merchant, provider) scope of the batch.
func (b Batch) Scope() Scope {
	return Scope{MerchantID: b.MerchantID, Provider: b.Provider}
}

// Empty reports whether the batch contains no records.
func (b Batch) Empty() bool { return len(b.Records) == 0 }
