package readonly

import (
	"context"
	"io"

	"github.com/flyteorg/stow"
)

type container struct {
	wrapped stow.Container
}

// ID gets a unique string describing this Container.
func (c *container) ID() string {
	return c.wrapped.ID()
}

// Name gets a human-readable name describing this Container.
func (c *container) Name() string {
	return c.wrapped.Name()
}

// Item gets an item by its ID.
func (c *container) Item(id string) (stow.Item, error) {
	it, err := c.wrapped.Item(id)
	if err != nil {
		return nil, err
	}

	return &item{wrapped: it}, nil
}

// Items gets a page of items with the specified
// prefix for this Container.
// The specified cursor is a pointer to the start of
// the items to get. It it obtained from a previous
// call to this method, or should be CursorStart for the
// first page.
// count is the number of items to return per page.
// The returned cursor can be checked with IsCursorEnd to
// decide if there are any more items or not.
func (c *container) Items(prefix, cursor string, count int) ([]stow.Item, string, error) {
	its, startAfter, err := c.wrapped.Items(prefix, cursor, count)
	if err != nil {
		return nil, "", err
	}

	wrapped := make([]stow.Item, len(its))
	for i, val := range its {
		wrapped[i] = &item{wrapped: val}
	}

	return wrapped, startAfter, nil
}

// RemoveItem removes the Item with the specified ID.
func (c *container) RemoveItem(_ string) error {
	return errReadonly
}

// Put creates a new Item with the specified name, and contents
// read from the reader.
func (c *container) Put(_ string, _ io.Reader, _ int64, _ map[string]any) (stow.Item, error) {
	return nil, errReadonly
}

// PreSignRequest generates a pre-signed url for the given id (key after
// bucket/container) and a given clientMethod.
func (c *container) PreSignRequest(_ context.Context, _ stow.ClientMethod, _ string,
	_ stow.PresignRequestParams,
) (stow.PresignResponse, error) {
	return stow.PresignResponse{}, errUnsupported
}
