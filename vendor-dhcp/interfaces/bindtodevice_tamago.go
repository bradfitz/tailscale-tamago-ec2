// Copyright 2026 Tailscale Inc & contributors.
// Use of this source code is governed by a BSD-style license.

//go:build tamago

package interfaces

import "errors"

// BindToInterface fails on Tamago — there are no sockets to bind.
// insomniacslk/dhcp's packet-serialization code path doesn't actually
// call this, but the shim lets the package compile.
func BindToInterface(fd int, ifname string) error {
	return errors.New("not implemented on tamago")
}
