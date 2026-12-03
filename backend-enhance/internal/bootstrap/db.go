package bootstrap

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewGormDB(cfg *AppConfig) *gorm.DB {
	if cfg.Mysql.DbName == "" {
		panic(fmt.Errorf("mysql.DbName is empty"))
	}
	mysqlConfig := mysql.Config{
		DSN:                       cfg.Mysql.Dsn(),
		DefaultStringSize:         256,
		SkipInitializeWithVersion: false,
	}
	c := &gorm.Config{}
	if cfg.Mysql.ShowSql {
		c.Logger = logger.Default.LogMode(logger.Info)
	}
	if db, err := gorm.Open(mysql.New(mysqlConfig), c); err != nil {
		panic(fmt.Errorf("数据库连接异常: %v", err))
	} else {
		sqlDB, _ := db.DB()
		sqlDB.SetMaxIdleConns(cfg.Mysql.MaxIdleConns)
		sqlDB.SetMaxOpenConns(cfg.Mysql.MaxOpenConns)
		return db
	}
}
