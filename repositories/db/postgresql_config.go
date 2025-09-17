package db

import "fmt"

type PostgresConfig struct {
	Username    string
	Password    string
	Host        string
	Port        int
	Database    string
	EnableDebug bool
}

func (t *PostgresConfig) DriverName() string {
	return "postgres"
}

func (t *PostgresConfig) ConnectionString() string {
	return fmt.Sprintf(
		"host=%v port=%v user=%v password=%v dbname=%v sslmode=disable",
		t.Host,
		t.Port,
		t.Username,
		t.Password,
		t.Database,
	)
}

func (t *PostgresConfig) IsDebugMode() bool {
	return t.EnableDebug
}
