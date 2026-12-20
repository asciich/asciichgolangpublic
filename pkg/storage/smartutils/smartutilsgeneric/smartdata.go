package smartutilsgeneric

// The protocol of a device as detected by smartctl.
type Protocol string

const (
	ProtocolATA  Protocol = "ATA"
	ProtocolNVMe Protocol = "NVMe"
	ProtocolSCSI Protocol = "SCSI"
)

// Protocol independent SMART data of a device.
//
// Optional values are nil if the device does not report them.
type SmartData struct {
	// Full path of the device, e.g. '/dev/sda'.
	Device string

	Protocol Protocol

	ModelName       string
	SerialNumber    string
	FirmwareVersion string

	// Check 1: ATA 'smart_status.passed', NVMe 'critical_warning == 0', SCSI SMART Health Status 'OK'.
	OverallHealthPassed bool

	// Check 5: Current temperature.
	TemperatureCelsius *int

	PowerOnHours *int64

	// Check 2: ATA reallocated sector count (ID 5) / SCSI grown defect list. Not set for NVMe.
	ReallocatedSectors *int64

	// Check 2 (NVMe only): Available spare and the threshold reported by the device.
	AvailableSparePercent          *int
	AvailableSpareThresholdPercent *int

	// Check 3: ATA pending (ID 197) + offline uncorrectable (ID 198) / NVMe media errors / SCSI total uncorrected errors.
	UncorrectableErrors *int64

	// Check 4: NVMe percentage used / SCSI percentage used endurance indicator / ATA SSD wear. Not set for HDDs.
	WearPercent *int
}
