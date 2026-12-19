package smartutilsgeneric

import "errors"

// Returned (wrapped) if the device does not provide SMART data.
// E.g. virtual disks or many USB sticks.
//
// Use errors.Is to check for it.
var ErrSmartNotSupported = errors.New("SMART data is not supported by the device")
