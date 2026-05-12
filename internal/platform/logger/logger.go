package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Init initialise le logger global de l'application.
func Init(service, level, format string) {
	// Configurer le format de temps Unix
	zerolog.TimeFieldFormat = time.RFC3339Nano

	// Configurer le niveau de log
	zerologLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		zerologLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(zerologLevel)

	// Configurer la sortie
	var output zerolog.ConsoleWriter
	if format == "pretty" {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
		log.Logger = zerolog.New(output).
			With().
			Timestamp().
			Str("service", service).
			Logger()
	} else {
		log.Logger = zerolog.New(os.Stdout).
			With().
			Timestamp().
			Str("service", service).
			Logger()
	}

	log.Info().
		Str("level", zerologLevel.String()).
		Str("format", format).
		Msg("Logger initialisé")
}
