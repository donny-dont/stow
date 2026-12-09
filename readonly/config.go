package readonly

import (
	"net/url"

	"github.com/flyteorg/stow"
)

const (
	// ConfigWrappedKind is a key whose value is the type of backend being wrapped.
	ConfigWrappedKind = "wrapped_kind"
	// ConfigWrapped is the key whose value is the config for the backend being wrapped.
	ConfigWrapped = "wrapped"
)

// Kind is the kind of Location this package provides.
const Kind = "readonly"

func init() {
	validatefn := func(config stow.Config) error {
		wrappedKind, ok := config.Config(ConfigWrappedKind)
		if !ok || wrappedKind == "" {
			return errMissingKind
		}
		wrappedConfig, ok := config.NestedConfig(ConfigWrapped)
		if !ok {
			return errMissingConfig
		}
		return stow.Validate(wrappedKind, wrappedConfig)
	}
	makefn := func(config stow.Config) (stow.Location, error) {
		wrappedKind, ok := config.Config(ConfigWrappedKind)
		if !ok || wrappedKind == "" {
			return nil, errMissingKind
		}
		wrappedConfig, ok := config.NestedConfig(ConfigWrapped)
		if !ok {
			return nil, errMissingConfig
		}

		w, err := stow.Dial(wrappedKind, wrappedConfig)
		if err != nil {
			return nil, err
		}

		return &location{wrapped: w}, nil
	}
	kindfn := func(u *url.URL) bool {
		return u.Scheme == Kind
	}

	stow.Register(Kind, makefn, kindfn, validatefn)
}
