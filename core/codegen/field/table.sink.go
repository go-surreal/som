package field

// SinkTable is a write-only ingestion table (DEFINE TABLE ... DROP). It is
// structurally node-like (a set of columns), but has no read operations,
// no ID type and no features: records are discarded immediately after
// write.
type SinkTable struct {
	columnTable
}

func NewSinkTable(name string) *SinkTable {
	return &SinkTable{columnTable{Name: name}}
}

func (t *SinkTable) FileName() string {
	return t.fileName("sink")
}
