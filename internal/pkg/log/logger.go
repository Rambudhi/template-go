// Package log contains logging utility
package log

import (
	"io"
)

// log is the global logger
var log *Logger

type LogType string

const (
	// LogTypeText prints in these text format
	//
	// field1=value1 field2=value2
	//
	// Note that zerolog does not have this implementation, but slog does.
	// Setting LogTypeText when building with zerolog tag will have no effect and will
	// still outputs JSON format
	LogTypeText LogType = "text"

	// LogTypeJSON uses JSON format.
	LogTypeJSON LogType = "json"
)

// LogLevel determines minimum log level to log
type LogLevel string

const (
	LogLevelError LogLevel = "error"
	LogLevelWarn  LogLevel = "warn"
	LogLevelInfo  LogLevel = "info"
	LogLevelDebug LogLevel = "debug"
)

type Options struct {
	LogType  LogType
	Writer   io.Writer
	MinLevel LogLevel
	UseFile  *FileOptions
}

type FileOptions struct {
	Filename   string
	MaxSizeMB  int
	MaxAge     int
	MaxBackups int
}

type TrafficLogModel struct {
	AppName    string `json:"app"`
	AppVersion string `json:"ver"`
	ThreadID   string `json:"xid"`
	JourneyID  string `json:"jid"`
	ChainID    string `json:"cid"`

	Path         string `json:"path"`
	Method       string `json:"method"`
	IP           string `json:"ip"`
	Port         int    `json:"port"`
	SrcIP        string `json:"srcIP"`
	RespTime     int64  `json:"rt"`
	ResponseCode string `json:"rc"`

	Header   any    `json:"header"`
	Request  any    `json:"req"`
	Response any    `json:"resp"`
	Error    string `json:"error"`

	AdditionalData any `json:"addData"`
}

// InitGlobal initializes the logger and sets the global application logger
func InitGlobal(opts Options) *Logger {
	log = Init(opts)
	return log
}

func GlobalLogger() *Logger {
	return log
}
