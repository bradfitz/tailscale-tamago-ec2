// Copyright 2026 Tailscale Inc & contributors.
// Use of this source code is governed by a BSD-style license.

//go:build tamago

// This file provides a default ReadContext for GOOS=tamago, which has
// no /dev/urandom or syscall-based random. Tamago ships a
// crypto/rand backed by the runtime's CPU-random; forward to it.

package rand

import (
	"context"
	"crypto/rand"
)

var defaultContextReader = &cryptoRandReader{}

type cryptoRandReader struct{}

func (r *cryptoRandReader) ReadContext(ctx context.Context, b []byte) (n int, err error) {
	// Tamago's crypto/rand is synchronous and cheap; no need for a
	// goroutine-based cancellation wrapper.
	return rand.Reader.Read(b)
}
