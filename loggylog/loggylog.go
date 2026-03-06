package loggylog

import (
	"github.com/onlineproducthouse/alchemypdf.api.httputils/httperrorutil"
	"github.com/rs/zerolog"
)

const NONE string = "None"
const PANIC string = "Panic"
const FATAL string = "Fatal"
const ERROR string = "Error"
const DEBUG string = "Debug"
const WARN string = "Warn"
const INFO string = "Info"

type LoggyLog struct {
	level          int
	httpstatuscode int
}

type ILoggyLog interface {
	Panic(msg string)
	Fatal(msg string)
	Error(err error)
	Debug(msg string)
	Warn(msg string)
	Info(msg string)

	AppError(err httperrorutil.IAppError)

	HTTPRequest(method, url, requestID string)
	HTTPResponse(status int, method, url, requestID string)
}

func getLogLevelMap() map[string]int {
	m := make(map[string]int, 7)

	m[NONE] = 0
	m[PANIC] = 1
	m[FATAL] = 2
	m[ERROR] = 3
	m[DEBUG] = 4
	m[WARN] = 5
	m[INFO] = 6

	return m
}

// log level can be one of: Panic, Fatal, Error, Debug, Warn, Info
func New(level string, httpstatuscode int) LoggyLog {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	return LoggyLog{
		level:          getLogLevelMap()[level],
		httpstatuscode: httpstatuscode,
	}
}
