package cache

import "errors"

var (
	errMissingOverlayKind   = errors.New("missing type for overlay")
	errMissingOverlayConfig = errors.New("missing config for overlay")
	errMissingBaseKind      = errors.New("missing type for base")
	errMissingBaseConfig    = errors.New("missing config for base")
	errUnsupported          = errors.New("unsupported")
	errReadonly             = errors.New("readonly")
)
