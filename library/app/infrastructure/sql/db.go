package sql

import (
	"fmt"
	"github.com/opentrx/mysql"
	"github.com/transaction-wg/seata-golang/pkg/client"
	"github.com/transaction-wg/seata-golang/pkg/client/config"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"store/library/app/infrastructure/sql/dialector"
	"time"
)

// DB is alias of gorm.DB .
type DB = gorm.DB

func NewDB(c Config) (*DB, error) {
	var dia gorm.Dialector
	var err error

	if c.EnableTX {
		// init tc
		if err = config.InitConf(c.TCConfigFile); err != nil {
			return nil, err
		}
		client.NewRpcClient()
		mysql.InitDataResourceManager()
		dsn := config.GetATConfig().DSN
		mysql.RegisterResource(dsn)
		dia = dialector.Open(dsn)
	} else {
		dsn := fmt.Sprintf(
			"%s:%s@(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
			c.Username,
			c.Password,
			c.Host,
			c.Port,
			c.Database)
		dia = dialector.Open(dsn)
	}
	var gc = &gorm.Config{
		Logger: logger.Default,
	}
	if c.SingularTable {
		gc.NamingStrategy = schema.NamingStrategy{
			SingularTable: c.SingularTable,
		}
	}

	if c.Verbose {
		gc.Logger.LogMode(logger.Info)
	}

	d, err := gorm.Open(dia, gc)
	if err != nil {
		return nil, err
	}

	db, err := d.DB()
	if err != nil {
		return nil, err
	}
	if c.Validate {
		err = db.Ping()
		if err != nil {
			return nil, err
		}
	}
	db.SetConnMaxLifetime(10 * time.Minute)
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	return d, err
}
