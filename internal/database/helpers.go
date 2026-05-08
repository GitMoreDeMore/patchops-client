package database

// Exec runs a raw SQL statement. Used for bulk operations like clearing demo data.
func (db *DB) Exec(query string, args ...interface{}) error {
	_, err := db.conn.Exec(query, args...)
	return err
}
