package loggylog

import (
	"strings"

	"github.com/onlineproducthouse/alchemypdf.api.httputils/httperrorutil"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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

func (logger LoggyLog) Panic(msg string) {
	if logger.level >= getLogLevelMap()[PANIC] {
		log.Panic().Msg(msg)
	}
}

func (logger LoggyLog) Fatal(msg string) {
	if logger.level >= getLogLevelMap()[FATAL] {
		log.Fatal().Msg(msg)
	}
}

func (logger LoggyLog) Error(err error) {
	if logger.level >= getLogLevelMap()[ERROR] {
		log.Err(err)
	}
}

func (logger LoggyLog) Debug(msg string) {
	if logger.level >= getLogLevelMap()[DEBUG] {
		log.Debug().Msg(msg)
	}
}

func (logger LoggyLog) Warn(msg string) {
	if logger.level >= getLogLevelMap()[WARN] {
		log.Warn().Msg(msg)
	}
}

func (logger LoggyLog) Info(msg string) {
	if logger.level >= getLogLevelMap()[INFO] {
		log.Info().Msg(msg)
	}
}

func (logger LoggyLog) AppError(err httperrorutil.IAppError) {
	if logger.level >= getLogLevelMap()[ERROR] && logger.httpstatuscode <= err.StatusCode() {
		log.Error().
			Str("kind", err.Kind()).
			Int("httpStatusCode", err.StatusCode()).
			// Str("innerMessage", err.Trace().InnerMessage).
			Str("trace", strings.Join(err.Trace().Ops, ", ")).
			Msg(err.Error())
	}
}

func (logger LoggyLog) HTTPRequest(method, url, requestID string) {
	if logger.level >= getLogLevelMap()[INFO] {
		log.Info().
			Str("method", method).
			Str("url", url).
			Str("requestId", requestID).
			Msg("starting API request")
	}
}

func (logger LoggyLog) HTTPResponse(status int, method, url, requestID string) {
	if logger.level >= getLogLevelMap()[INFO] {
		log.Info().
			Int("status", status).
			Str("method", method).
			Str("url", url).
			Str("requestId", requestID).
			Msg("completed API request")
	}
}
