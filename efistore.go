// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build tamago && amd64

package main

import (
	"errors"
	"strings"

	"github.com/usbarmory/go-boot/uefi"
	"github.com/usbarmory/go-boot/uefi/x64"
	"tailscale.com/ipn"
)

// Tailscale vendor GUID for UEFI NVRAM state variables.
var tsVendorGUID = uefi.MustParseGUID("a1b2c3d4-e5f6-4789-abcd-0123456789ab")

// efiStore implements ipn.StateStore backed by UEFI non-volatile
// variables. Each StateKey maps to a UEFI variable named "ts-<key>"
// under tsVendorGUID. Variables persist across reboots and EC2
// stop/start cycles.
type efiStore struct{}

var _ ipn.StateStore = (*efiStore)(nil)

func (s *efiStore) ReadState(id ipn.StateKey) ([]byte, error) {
	name := "ts-" + string(id)
	_, data, err := x64.UEFI.Runtime.GetVariable(name, tsVendorGUID, true)
	if err != nil {
		if errors.Is(err, uefi.ErrEfiNotFound) || strings.Contains(err.Error(), "14") {
			return nil, ipn.ErrStateNotExist
		}
		return nil, err
	}
	return data, nil
}

func (s *efiStore) WriteState(id ipn.StateKey, bs []byte) error {
	name := "ts-" + string(id)
	return setEFIVariable(name, tsVendorGUID,
		efiVarNonVolatile|efiVarBootServiceAccess|efiVarRuntimeAccess, bs)
}
