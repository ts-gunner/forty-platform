package bootstrap

import "fmt"

type AppConfig struct {
	Server ServerConfig `mapstructure:"server" json:"server" yaml:"server"` // 系统配置
	Wechat WechatConfig `mapstructure:"wechat" json:"wechat" yaml:"wechat"` // 微信相关配置
	Zap    ZapConfig    `mapstructure:"zap" json:"zap" yaml:"zap"`          // 日志相关配置
	Mysql  MysqlConfig  `mapstructure:"mysql" json:"mysql" yaml:"mysql"`    // mysql配置
}

type ServerConfig struct {
	Port        string `mapstructure:"port" json:"port" yaml:"port"`
	ContextPath string `mapstructure:"context-path" json:"context-path" yaml:"context-path"` // 路径前缀
}

type WechatConfig struct {
	Appid     string `mapstructure:"app-id" json:"app-id" yaml:"app-id"` // 微信小程序
	AppSecret string `mapstructure:"app-secret" json:"app-secret" yaml:"app-secret"`
}

type ZapConfig struct {
	Level  string `mapstructure:"level" json:"level" yaml:"level"`    // 日志级别
	Prefix string `mapstructure:"prefix" json:"prefix" yaml:"prefix"` // 日志前缀
	// 日志输出方式，可选值：console | json， json常用于通过第三方软件分析日志，console输出日志更直观
	Format       string `mapstructure:"format" json:"format" yaml:"format"`
	Director     string `mapstructure:"director" json:"director" yaml:"director"`                   // 日志文件夹
	EncodeLevel  string `mapstructure:"encode-level" json:"encode-level" yaml:"encode-level"`       // 编码级
	ShowLine     bool   `mapstructure:"show-line" json:"show-line" yaml:"show-line"`                // 日志显示调用者信息
	LogInConsole bool   `mapstructure:"log-in-console" json:"log-in-console" yaml:"log-in-console"` // 输出控制台
}

type MysqlConfig struct {
	Path         string `mapstructure:"path" json:"path" yaml:"path"`                               // 地址 | 路径
	Port         string `mapstructure:"port" json:"port" yaml:"port"`                               // 端口号
	DbName       string `mapstructure:"db-name" json:"db-name" yaml:"db-name"`                      // 数据库名
	Username     string `mapstructure:"username" json:"username" yaml:"username"`                   // 用户名
	Password     string `mapstructure:"password" json:"password" yaml:"password"`                   // 密码
	MaxIdleConns int    `mapstructure:"max-idle-conns" json:"max-idle-conns" yaml:"max-idle-conns"` // 空闲中最大的连接数
	MaxOpenConns int    `mapstructure:"max-open-conns" json:"max-open-conns" yaml:"max-open-conns"` // 打开数据库的最大连接数
	ShowSql      bool   `mapstructure:"show-sql" yaml:"show-sql"`
}

func (m *MysqlConfig) Dsn() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		m.Username, m.Password, m.Path, m.Port, m.DbName,
	)
}
