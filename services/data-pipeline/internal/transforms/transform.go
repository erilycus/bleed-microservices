package transforms

import (
	"context"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
)

type TransformFn interface {
	Apply(scope beam.Scope, collection beam.PCollection) (beam.PCollection, func(context.Context) error)
}
