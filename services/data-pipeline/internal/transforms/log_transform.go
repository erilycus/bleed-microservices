package transforms

import (
	"context"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/apache/beam/sdks/v2/go/pkg/beam"
)

type logTransform struct {
	log logger.Logger
}

func NewLogTransform(log logger.Logger) TransformFn {
	return &logTransform{
		log: log,
	}
}

func (lt *logTransform) Apply(scope beam.Scope, col beam.PCollection) (beam.PCollection, func(context.Context) error) {
	// Scope naming helps in the Beam graph
	scope = scope.Scope("LogTransform")

	col = beam.ParDo(scope, func(msg string) {
		// Debug log the incoming data
		// You can change the log level based on your needs
		lt.log.Debug("Incoming Data: %s", msg)
	}, col)

	// Return a cleanup function
	return col, func(ctx context.Context) error {
		return nil
	}
}
