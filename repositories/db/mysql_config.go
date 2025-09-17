package db

import "fmt"

type MySQLConfig struct {
	Username    string
	Password    string
	Host        string
	Port        int64
	Database    string
	MaxOpen     int
	MaxIdle     int
	MaxLifetime int
	EnableDebug bool
}

func (t *MySQLConfig) DriverName() string {
	return "mysql"
}

func (t *MySQLConfig) ConnectionString() string {
	return fmt.Sprintf(
		"%v:%v@tcp(%v:%v)/%v?parseTime=true&charset=utf8mb4",
		t.Username,
		t.Password,
		t.Host,
		t.Port,
		t.Database,
	)
}

func (t *MySQLConfig) MaxOpenConnections() int {
	return t.MaxOpen
}

func (t *MySQLConfig) MaxIdleConnections() int {
	return t.MaxIdle
}

func (t *MySQLConfig) MaxLifeTime() int {
	return t.MaxLifetime
}

func (t *MySQLConfig) IsDebugMode() bool {
	return t.EnableDebug
}
