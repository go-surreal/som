package field

// ViewTable is a read-only, pre-computed table view. It is structurally
// node-like (a set of projected columns), but has no write operations,
// no ID type and no features.
type ViewTable struct {
	columnTable
}

func NewViewTable(name string) *ViewTable {
	return &ViewTable{columnTable{Name: name}}
}

func (t *ViewTable) FileName() string {
	return t.fileName("view")
}
