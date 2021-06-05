package sql

type Option func(m *Migrate) error

type Migrate struct {
	db     *DB
	tables []interface{}
}

func NewMigrate(opts ...Option) (*Migrate, error) {
	m := &Migrate{}
	for _, opt := range opts {
		err := opt(m)
		if err != nil {
			return nil, err
		}
	}
	return m, nil
}
func (m *Migrate) Run() error {
	for _, v := range m.tables {
		if err := m.db.AutoMigrate(v); err != nil {
			return err
		}
	}
	return nil
}

func WithDB(db *DB) Option {
	return func(m *Migrate) (err error) {
		m.db = db
		return
	}
}

func WithTables(tables ...interface{}) Option {
	return func(m *Migrate) (err error) {
		m.tables = tables
		return
	}
}
