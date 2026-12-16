package biopage

import (
	"fmt"
	"strings"
	"time"
)

func sqlBindTime(d SQLDialect, t time.Time) any {
	if d == DialectSQLite {
		return t.UTC().Format("2006-01-02 15:04:05.999999999")
	}
	return t.UTC()
}

func sqlBindNullTime(d SQLDialect, t *time.Time) any {
	if t == nil {
		return nil
	}
	return sqlBindTime(d, *t)
}

func sqlBindBool(d SQLDialect, b bool) any {
	if d == DialectSQLite {
		if b {
			return 1
		}
		return 0
	}
	return b
}

func sqlTrueLiteral(d SQLDialect) string {
	if d == DialectSQLite || d == DialectSQLServer {
		return "1"
	}
	return "TRUE"
}

func sqlCoalesceEmpty(expr, fallback string) string {
	return fmt.Sprintf("COALESCE(NULLIF(%s, ''), '%s')", expr, fallback)
}

func mapSQLUniqueErr(err, dupErr error) error {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") || strings.Contains(msg, "23505") || strings.Contains(msg, "1062") {
		return fmt.Errorf("%w: %v", dupErr, err)
	}
	return err
}
