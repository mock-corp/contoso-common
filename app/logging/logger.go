package logging

import (
	"os"

	"github.com/rs/zerolog"
)

var log zerolog.Logger

func init() {
	// Map zerolog level field names to GCP Cloud Logging severity values
	zerolog.LevelFieldName = "severity"
	zerolog.LevelInfoValue = "INFO"
	zerolog.LevelWarnValue = "WARNING"
	zerolog.LevelErrorValue = "ERROR"
	zerolog.LevelFatalValue = "CRITICAL"
	zerolog.LevelDebugValue = "DEBUG"
	zerolog.LevelTraceValue = "DEBUG"

	log = zerolog.New(os.Stdout).With().
		Timestamp().
		Str("pod_name", os.Getenv("POD_NAME")).
		Str("namespace", os.Getenv("POD_NAMESPACE")).
		Logger()
}

// Init initializes the logger with the service name
func Init(serviceName string) {
	log = zerolog.New(os.Stdout).With().
		Timestamp().
		Str("service", serviceName).
		Str("pod_name", os.Getenv("POD_NAME")).
		Str("namespace", os.Getenv("POD_NAMESPACE")).
		Logger()
}

func Info(component, message string, details map[string]any) {
	event := log.Info().Str("component", component)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func InfoWithAddr(component, message, remoteAddr string, details map[string]any) {
	event := log.Info().Str("component", component).Str("remote_addr", remoteAddr)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func Warn(component, message string, details map[string]any) {
	event := log.Warn().Str("component", component)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func WarnWithDetails(component, message, errorDetails string, details map[string]any) {
	event := log.Warn().Str("component", component).Str("error", errorDetails)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func WarnWithAddr(component, message, remoteAddr string, details map[string]any) {
	event := log.Warn().Str("component", component).Str("remote_addr", remoteAddr)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func WarnWithAddrAndDetails(component, message, remoteAddr, errorDetails string, details map[string]any) {
	event := log.Warn().Str("component", component).Str("remote_addr", remoteAddr).Str("error", errorDetails)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func Error(component, message string, details map[string]any) {
	event := log.Error().Str("component", component)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func ErrorWithAddr(component, message, remoteAddr string, details map[string]any) {
	event := log.Error().Str("component", component).Str("remote_addr", remoteAddr)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func ErrorWithDetails(component, message, errorDetails string, details map[string]any) {
	event := log.Error().Str("component", component).Str("error", errorDetails)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func ErrorWithAddrAndDetails(component, message, remoteAddr, errorDetails string, details map[string]any) {
	event := log.Error().Str("component", component).Str("remote_addr", remoteAddr).Str("error", errorDetails)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}

func FatalWithDetails(component, message, errorDetails string, details map[string]any) {
	event := log.Fatal().Str("component", component).Str("error", errorDetails)
	for k, v := range details {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}
