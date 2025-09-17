package utils

import (
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/ory/viper"
	"github.com/sirupsen/logrus"
	"time"
)

type NRHook struct {
	app *newrelic.Application
}

func NewNRHook(app *newrelic.Application) *NRHook {
	return &NRHook{app: app}
}

func (hook *NRHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (hook *NRHook) Fire(entry *logrus.Entry) error {
	entry.Data["app"] = viper.GetString("NEWRELIC_APP_NAME")
	entry.Data["level"] = entry.Level.String()
	if entry.Data["latency"] != nil {
		entry.Data["latency"] = entry.Data["latency"].(time.Duration).Microseconds()
	}

	hook.app.RecordLog(newrelic.LogData{
		Timestamp:  time.Now().UnixMilli(),
		Severity:   "",
		Message:    entry.Message,
		Attributes: entry.Data,
	})

	return nil
}
