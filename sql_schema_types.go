package biopage

import "fmt"

func (s *SQLSchema) pkCol() string {
	switch s.dialect {
	case DialectMySQL, DialectMariaDB:
		return "BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY"
	case DialectPostgres:
		return "BIGSERIAL PRIMARY KEY"
	case DialectSQLServer:
		return "BIGINT IDENTITY(1,1) NOT NULL PRIMARY KEY"
	default:
		return "INTEGER PRIMARY KEY AUTOINCREMENT"
	}
}

func (s *SQLSchema) handleCol() string {
	if s.dialect == DialectMySQL || s.dialect == DialectMariaDB {
		return "VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin"
	}
	return s.varcharCol(64)
}

func (s *SQLSchema) varcharCol(n int) string {
	if s.dialect == DialectSQLServer {
		return fmt.Sprintf("NVARCHAR(%d)", n)
	}
	return fmt.Sprintf("VARCHAR(%d)", n)
}

func (s *SQLSchema) charCol(n int) string {
	if s.dialect == DialectSQLServer {
		return fmt.Sprintf("NCHAR(%d)", n)
	}
	return fmt.Sprintf("CHAR(%d)", n)
}

func (s *SQLSchema) textCol() string {
	if s.dialect == DialectSQLServer {
		return "NVARCHAR(MAX)"
	}
	return "TEXT"
}

func (s *SQLSchema) jsonCol() string {
	switch s.dialect {
	case DialectPostgres:
		return "JSONB"
	case DialectMySQL, DialectMariaDB:
		return "JSON"
	case DialectSQLServer:
		return "NVARCHAR(MAX)"
	default:
		return "TEXT"
	}
}

func (s *SQLSchema) bigIntCol() string {
	if s.dialect == DialectMySQL || s.dialect == DialectMariaDB {
		return "BIGINT UNSIGNED"
	}
	return "BIGINT"
}

func (s *SQLSchema) intCol() string {
	if s.dialect == DialectMySQL || s.dialect == DialectMariaDB {
		return "INT UNSIGNED"
	}
	return "INT"
}

func (s *SQLSchema) boolCol() string {
	if s.dialect == DialectSQLServer {
		return "BIT"
	}
	if s.dialect == DialectSQLite {
		return "INTEGER"
	}
	return "BOOLEAN"
}

func (s *SQLSchema) boolDefault(v bool) string {
	if s.dialect == DialectSQLite || s.dialect == DialectSQLServer {
		if v {
			return "1"
		}
		return "0"
	}
	if v {
		return "TRUE"
	}
	return "FALSE"
}

func (s *SQLSchema) timestampCol() string {
	switch s.dialect {
	case DialectPostgres:
		return "TIMESTAMPTZ"
	case DialectSQLServer:
		return "DATETIME2"
	case DialectMySQL, DialectMariaDB:
		return "DATETIME(6)"
	default:
		return "DATETIME"
	}
}
