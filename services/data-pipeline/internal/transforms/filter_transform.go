package transforms

import (
	"strings"
	"sync"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/apache/beam/sdks/v2/go/pkg/beam"
)

const (
	maxErrorThreshold = 10
	maxBufferSize     = 1000
)

type FilterFn struct {
	log     logger.Logger
	lock    sync.RWMutex
	once    sync.Once
	errorCh chan error
	done    chan struct{}
}

// NewFilterFn creates a new FilterFn instance
func NewFilterFn(log logger.Logger) *FilterFn {
	return &FilterFn{
		log:     log,
		errorCh: make(chan error, maxErrorThreshold),
		done:    make(chan struct{}),
	}
}

// Apply filters out messages containing the word "password"
func (fn *FilterFn) Apply(scope beam.Scope, collection beam.PCollection) beam.PCollection {
	scope = scope.Scope("FilterFn")
	scope = scope.Scope("FilterPassword")

	fn.log.Debug("Applying Filter")

	select {
	case <-fn.done:
		fn.log.Info("Stopping FilterFn")
		return collection
	default:
		return beam.ParDo(scope, func(rec []byte, emit func([]byte)) {
			// Lock the filter function to prevent concurrent access
			fn.lock.Lock()

			// Unmarshal the message
			msgStr := strings.ToLower(string(rec))

			// Match Filter
			if strings.Contains(msgStr, "password") {
				fn.log.Debug("Filtered out sensitive message: %s", msgStr)
				return // Skip the message
			}

			// Emit the rec if it doesn't contain "password"
			emit(rec)

		}, collection)
	}
}

func (fn *FilterFn) Close() {
	fn.once.Do(func() {
		close(fn.done)
	})
}
