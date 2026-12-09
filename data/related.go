package data

// RelatedColumn describes a column read from a related database record.
// The SQL driver loads values with a single where-in query and uses correlated
// subqueries for sorting and search.
type RelatedColumn struct {
	Relation   string
	Table      string
	Column     string
	ForeignKey string
	OwnerKey   string
	HasOne     bool
}
