package smartutilsoptions

// Default values used if a threshold is not set.
const (
	DefaultMaxReallocatedSectors  int64 = 10
	DefaultMaxUncorrectableErrors int64 = 0
	DefaultMaxWearPercent         int   = 95
	DefaultMaxTemperatureCelsius  int   = 70
)

// Thresholds used to decide if a device passes the SMART checks.
//
// All fields are pointers: nil means "not set, use the default".
// An explicit 0 is a valid value.
// A nil *CheckThresholds behaves like an empty one.
type CheckThresholds struct {
	// ATA reallocated sectors / SCSI grown defects. The check fails if the value is greater.
	MaxReallocatedSectors *int64

	// ATA pending + offline uncorrectable / NVMe media errors / SCSI uncorrected errors. The check fails if the value is greater.
	MaxUncorrectableErrors *int64

	// NVMe available spare. The check fails if the value is lower.
	// Default: the threshold reported by the device.
	MinAvailableSparePercent *int

	// NVMe percentage used / SSD wear. The check fails if the value is greater.
	MaxWearPercent *int

	// The check fails if the current temperature is greater.
	MaxTemperatureCelsius *int
}

func (c *CheckThresholds) GetMaxReallocatedSectors() int64 {
	if c == nil || c.MaxReallocatedSectors == nil {
		return DefaultMaxReallocatedSectors
	}

	return *c.MaxReallocatedSectors
}

func (c *CheckThresholds) GetMaxUncorrectableErrors() int64 {
	if c == nil || c.MaxUncorrectableErrors == nil {
		return DefaultMaxUncorrectableErrors
	}

	return *c.MaxUncorrectableErrors
}

// Returns the configured minimum available spare.
// The second return value is false if it is not set. In this case the threshold reported by the device is used.
func (c *CheckThresholds) GetMinAvailableSparePercent() (int, bool) {
	if c == nil || c.MinAvailableSparePercent == nil {
		return 0, false
	}

	return *c.MinAvailableSparePercent, true
}

func (c *CheckThresholds) GetMaxWearPercent() int {
	if c == nil || c.MaxWearPercent == nil {
		return DefaultMaxWearPercent
	}

	return *c.MaxWearPercent
}

func (c *CheckThresholds) GetMaxTemperatureCelsius() int {
	if c == nil || c.MaxTemperatureCelsius == nil {
		return DefaultMaxTemperatureCelsius
	}

	return *c.MaxTemperatureCelsius
}
