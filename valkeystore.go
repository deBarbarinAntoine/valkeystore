package valkeystore

import (
	"context"
	"time"

	"github.com/valkey-io/valkey-go"
)

// ValkeyStore represents the session store.
type ValkeyStore struct {
	client valkey.Client
	prefix string
}

// New returns a new ValkeyStore instance. The client parameter should be a
// valkey.Client interface.
func New(client valkey.Client) *ValkeyStore {
	return NewWithPrefix(client, "scs:session:")
}

// NewWithPrefix returns a new ValkeyStore instance. The client parameter should be a
// valkey.Client interface. The prefix parameter controls the Valkey key
// prefix, which can be used to avoid naming clashes if necessary.
func NewWithPrefix(client valkey.Client, prefix string) *ValkeyStore {
	return &ValkeyStore{
		client: client,
		prefix: prefix,
	}
}

// FindCtx returns the data for a given session token from the ValkeyStore instance.
// If the session token is not found or is expired, the returned exists flag
// will be set to false.
func (r *ValkeyStore) FindCtx(ctx context.Context, token string) (b []byte, exists bool, err error) {
	cmd := r.client.B().Get().Key(r.prefix + token).Build()
	str, err := r.client.Do(ctx, cmd).ToString()
	if err != nil {
		if valkey.IsValkeyNil(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return []byte(str), true, nil
}

// CommitCtx adds a session token and data to the ValkeyStore instance with the
// given expiry time. If the session token already exists then the data and
// expiry time are updated.
func (r *ValkeyStore) CommitCtx(ctx context.Context, token string, b []byte, expiry time.Time) error {
	// valkey.BinaryString prevents a memory allocation when casting []byte to string
	cmd := r.client.B().Set().Key(r.prefix + token).Value(valkey.BinaryString(b)).Pxat(expiry).Build()
	return r.client.Do(ctx, cmd).Error()
}

// DeleteCtx removes a session token and corresponding data from the ValkeyStore
// instance.
func (r *ValkeyStore) DeleteCtx(ctx context.Context, token string) error {
	cmd := r.client.B().Del().Key(r.prefix + token).Build()
	return r.client.Do(ctx, cmd).Error()
}

// AllCtx returns a map containing the token and data for all active (i.e.
// not expired) sessions in the ValkeyStore instance.
func (r *ValkeyStore) AllCtx(ctx context.Context) (map[string][]byte, error) {
	var cursor uint64 = 0
	sessions := make(map[string][]byte)

	for {
		cmd := r.client.B().Scan().Cursor(cursor).Match(r.prefix + "*").Build()
		entry, err := r.client.Do(ctx, cmd).AsScanEntry()
		if err != nil {
			if valkey.IsValkeyNil(err) {
				return nil, nil
			}
			return nil, err
		}

		for _, key := range entry.Elements {
			token := key[len(r.prefix):]
			data, exists, err := r.FindCtx(ctx, token)
			if err != nil {
				return nil, err
			}
			if exists {
				sessions[token] = data
			}
		}

		cursor = entry.Cursor
		if cursor == 0 {
			break
		}
	}
	return sessions, nil
}

//
// We have to add the plain Store methods here to be recognized a Store
// by the go compiler. Not using a separate type makes any errors caught
// only at runtime instead of compile time. Oh well.

func (r *ValkeyStore) Find(token string) ([]byte, bool, error) {
	panic("missing context arg")
}
func (r *ValkeyStore) Commit(token string, b []byte, expiry time.Time) error {
	panic("missing context arg")
}
func (r *ValkeyStore) Delete(token string) error {
	panic("missing context arg")
}
