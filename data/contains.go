package data

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

// likeEscape is the LIKE escape character. `!` rather than `\`, which MySQL
// reads as a string escape inside ESCAPE '\' (the PHP ContainsMatch choice).
const likeEscape = "!"

var likeEscaper = strings.NewReplacer(likeEscape, likeEscape+likeEscape, "%", likeEscape+"%", "_", likeEscape+"_")

// containsPattern is a LIKE pattern matching term as a literal substring.
func containsPattern(term string) string { return "%" + likeEscaper.Replace(term) + "%" }

// Contains matches column against term as a literal substring,
// case-insensitively, for a package's own search: `%` and `_` in the term are
// not wildcards (ESCAPE '!'), and column may be a JSON path (name->uk).
// column is a name the package's code chooses, quoted as an identifier; never
// pass one taken from the request.
//
//	q = data.Contains(db.Table("feluqa_entries").Limit(20), "title", term)
func Contains(q *db.Query, column, term string) *db.Query { return contains(q, column, term) }

// contains matches column against term as a literal substring, case-insensitively:
// `%` and `_` in the term are not wildcards. The SQL is built when the query runs,
// since the ESCAPE clause and the column's quoting depend on the dialect.
func contains(q *db.Query, column, term string) *db.Query {
	return q.WhereGroupOn(func(conn *db.DB, g *db.Query) *db.Query {
		return ContainsOn(conn, g, false, column, term)
	})
}

// ContainsOn adds the literal substring match to q, joined with OR when or is set.
// ContainsOn adds a literal substring match using an existing database connection.
func ContainsOn(conn *db.DB, q *db.Query, or bool, column, term string) *db.Query {
	sql := containsSQL(conn, column)
	if or {
		return q.OrWhereRaw(sql, containsPattern(term))
	}

	return q.WhereRaw(sql, containsPattern(term))
}

func containsSQL(conn *db.DB, column string) string {
	dialect := conn.Dialect()
	left := columnSQL(conn, column)
	escape := " escape '" + likeEscape + "'"
	switch dialect {
	case db.Postgres:
		return left + "::text ilike ?" + escape
	case db.MySQL, db.MariaDB:
		return "lower(" + left + ") like lower(?)" + escape
	}

	return left + " like ?" + escape
}

// columnSQL is the SQL that reads column on conn; a JSON path (title->en) is
// rendered by the query builder itself.
func columnSQL(conn *db.DB, column string) string {
	if !strings.Contains(column, "->") {
		return conn.Dialect().Quote(column)
	}
	sql, _, err := db.Table("t").Select(column).On(conn).ToSQL(context.Background())
	if err != nil {
		return conn.Dialect().Quote(column)
	}
	sql = strings.TrimPrefix(sql, "select ")
	if i := strings.LastIndex(sql, " from "); i >= 0 {
		sql = sql[:i]
	}

	return sql
}
