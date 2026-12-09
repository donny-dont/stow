package readonly

import "errors"

var (
	errMissingKind   = errors.New("missing wrapped kind")
	errMissingConfig = errors.New("missing config for wrapped")
	errUnsupported   = errors.New("unsupported")
	errReadonly      = errors.New("readonly")
)
