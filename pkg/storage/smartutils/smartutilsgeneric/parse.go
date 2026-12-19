package smartutilsgeneric

import (
	"encoding/json"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type smartctlMessage struct {
	String   string `json:"string"`
	Severity string `json:"severity"`
}

type smartctlInfo struct {
	ExitStatus int               `json:"exit_status"`
	Messages   []smartctlMessage `json:"messages"`
}

type smartctlDevice struct {
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
}

type smartctlSmartStatus struct {
	Passed bool `json:"passed"`
}

type smartctlTemperature struct {
	Current *int `json:"current"`
}

type smartctlPowerOnTime struct {
	Hours *int64 `json:"hours"`
}

type ataRawValue struct {
	Value int64 `json:"value"`
}

type ataAttribute struct {
	ID    int         `json:"id"`
	Value int         `json:"value"`
	Raw   ataRawValue `json:"raw"`
}

type ataSmartAttributes struct {
	Table []ataAttribute `json:"table"`
}

type nvmeHealthLog struct {
	CriticalWarning         *int64 `json:"critical_warning"`
	Temperature             *int   `json:"temperature"`
	AvailableSpare          *int   `json:"available_spare"`
	AvailableSpareThreshold *int   `json:"available_spare_threshold"`
	PercentageUsed          *int   `json:"percentage_used"`
	MediaErrors             *int64 `json:"media_errors"`
	PowerOnHours            *int64 `json:"power_on_hours"`
}

type scsiErrorCounter struct {
	TotalUncorrectedErrors *int64 `json:"total_uncorrected_errors"`
}

type scsiErrorCounterLog struct {
	Read   *scsiErrorCounter `json:"read"`
	Write  *scsiErrorCounter `json:"write"`
	Verify *scsiErrorCounter `json:"verify"`
}

type smartctlOutput struct {
	Smartctl        smartctlInfo         `json:"smartctl"`
	Device          smartctlDevice       `json:"device"`
	ModelName       string               `json:"model_name"`
	SerialNumber    string               `json:"serial_number"`
	FirmwareVersion string               `json:"firmware_version"`
	RotationRate    *int                 `json:"rotation_rate"`
	SmartStatus     *smartctlSmartStatus `json:"smart_status"`
	Temperature     *smartctlTemperature `json:"temperature"`
	PowerOnTime     *smartctlPowerOnTime `json:"power_on_time"`

	AtaSmartAttributes *ataSmartAttributes `json:"ata_smart_attributes"`

	NvmeHealthLog *nvmeHealthLog `json:"nvme_smart_health_information_log"`

	ScsiGrownDefectList *int64               `json:"scsi_grown_defect_list"`
	ScsiErrorCounterLog *scsiErrorCounterLog `json:"scsi_error_counter_log"`
	ScsiPercentageUsed  *int                 `json:"scsi_percentage_used_endurance_indicator"`
}

// ATA attribute IDs used to detect SSD wear (normalized value 100 = new, 0 = worn out).
var ataWearAttributeIds = []int{177, 231, 233}

// Parses the output of 'smartctl --json' of the given device.
//
// smartctl returns a non-zero exit code if a disk has problems. The JSON output is parsed anyway.
//
// Returned errors:
//   - ErrSmartNotSupported (wrapped) if the device does not provide SMART data.
//   - Any other error if the output is empty or invalid or smartctl could not access the device.
func ParseSmartctlJson(device string, output string) (*SmartData, error) {
	if device == "" {
		return nil, tracederrors.TracedErrorEmptyString("device")
	}

	if strings.TrimSpace(output) == "" {
		return nil, tracederrors.TracedErrorf("smartctl returned no output for device '%s'. Is smartctl (smartmontools) installed?", device)
	}

	var parsed smartctlOutput
	err := json.Unmarshal([]byte(output), &parsed)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to parse the smartctl JSON output of device '%s': %w", device, err)
	}

	errorMessages := []string{}
	for _, message := range parsed.Smartctl.Messages {
		if strings.EqualFold(message.Severity, "error") {
			errorMessages = append(errorMessages, message.String)
		}
	}
	joinedMessages := strings.Join(errorMessages, "; ")
	lowerMessages := strings.ToLower(joinedMessages)

	if strings.Contains(lowerMessages, "permission denied") || strings.Contains(lowerMessages, "operation not permitted") {
		return nil, tracederrors.TracedErrorf("No permission to read the SMART data of device '%s'. Usually root privileges are required: %s", device, joinedMessages)
	}

	if strings.Contains(lowerMessages, "no such device") || strings.Contains(lowerMessages, "no such file") {
		return nil, tracederrors.TracedErrorf("Device '%s' does not exist: %s", device, joinedMessages)
	}

	var ret *SmartData
	switch {
	case strings.EqualFold(parsed.Device.Protocol, string(ProtocolATA)):
		ret, err = parseAta(&parsed, device)
	case strings.EqualFold(parsed.Device.Protocol, string(ProtocolNVMe)):
		ret, err = parseNvme(&parsed, device)
	case strings.EqualFold(parsed.Device.Protocol, string(ProtocolSCSI)):
		ret, err = parseScsi(&parsed, device)
	default:
		return nil, tracederrors.TracedErrorf("Device '%s' does not provide SMART data (protocol '%s', smartctl messages: '%s'): %w", device, parsed.Device.Protocol, joinedMessages, ErrSmartNotSupported)
	}
	if err != nil {
		return nil, err
	}

	ret.Device = device
	ret.ModelName = parsed.ModelName
	ret.SerialNumber = parsed.SerialNumber
	ret.FirmwareVersion = parsed.FirmwareVersion

	if parsed.Temperature != nil && parsed.Temperature.Current != nil {
		ret.TemperatureCelsius = parsed.Temperature.Current
	} else if parsed.NvmeHealthLog != nil {
		ret.TemperatureCelsius = parsed.NvmeHealthLog.Temperature
	}

	if parsed.PowerOnTime != nil && parsed.PowerOnTime.Hours != nil {
		ret.PowerOnHours = parsed.PowerOnTime.Hours
	} else if parsed.NvmeHealthLog != nil {
		ret.PowerOnHours = parsed.NvmeHealthLog.PowerOnHours
	}

	return ret, nil
}

func parseAta(parsed *smartctlOutput, device string) (*SmartData, error) {
	if parsed.SmartStatus == nil {
		return nil, tracederrors.TracedErrorf("ATA device '%s' does not report a SMART health status. SMART may be disabled: %w", device, ErrSmartNotSupported)
	}

	attributes := map[int]ataAttribute{}
	if parsed.AtaSmartAttributes != nil {
		for _, attribute := range parsed.AtaSmartAttributes.Table {
			attributes[attribute.ID] = attribute
		}
	}

	ret := &SmartData{
		Protocol:            ProtocolATA,
		OverallHealthPassed: parsed.SmartStatus.Passed,
		ReallocatedSectors:  ataRawValueOf(attributes, 5),
		UncorrectableErrors: sumOptional(ataRawValueOf(attributes, 197), ataRawValueOf(attributes, 198)),
	}

	// Wear indicators are only meaningful for SSDs.
	isRotational := parsed.RotationRate != nil && *parsed.RotationRate > 0
	if !isRotational {
		ret.WearPercent = ataWearPercent(attributes)
	}

	return ret, nil
}

func parseNvme(parsed *smartctlOutput, device string) (*SmartData, error) {
	healthLog := parsed.NvmeHealthLog
	if healthLog == nil || healthLog.CriticalWarning == nil {
		return nil, tracederrors.TracedErrorf("NVMe device '%s' does not report the SMART health information log: %w", device, ErrSmartNotSupported)
	}

	ret := &SmartData{
		Protocol:                       ProtocolNVMe,
		OverallHealthPassed:            *healthLog.CriticalWarning == 0,
		AvailableSparePercent:          healthLog.AvailableSpare,
		AvailableSpareThresholdPercent: healthLog.AvailableSpareThreshold,
		UncorrectableErrors:            healthLog.MediaErrors,
		WearPercent:                    healthLog.PercentageUsed,
	}

	return ret, nil
}

func parseScsi(parsed *smartctlOutput, device string) (*SmartData, error) {
	if parsed.SmartStatus == nil {
		return nil, tracederrors.TracedErrorf("SCSI device '%s' does not report a SMART health status. SMART may be disabled: %w", device, ErrSmartNotSupported)
	}

	ret := &SmartData{
		Protocol:            ProtocolSCSI,
		OverallHealthPassed: parsed.SmartStatus.Passed,
		ReallocatedSectors:  parsed.ScsiGrownDefectList,
		WearPercent:         parsed.ScsiPercentageUsed,
	}

	if parsed.ScsiErrorCounterLog != nil {
		counters := []*scsiErrorCounter{
			parsed.ScsiErrorCounterLog.Read,
			parsed.ScsiErrorCounterLog.Write,
			parsed.ScsiErrorCounterLog.Verify,
		}

		values := []*int64{}
		for _, counter := range counters {
			if counter != nil {
				values = append(values, counter.TotalUncorrectedErrors)
			}
		}

		ret.UncorrectableErrors = sumOptional(values...)
	}

	return ret, nil
}

func ataRawValueOf(attributes map[int]ataAttribute, id int) *int64 {
	attribute, ok := attributes[id]
	if !ok {
		return nil
	}

	ret := attribute.Raw.Value
	return &ret
}

func ataWearPercent(attributes map[int]ataAttribute) *int {
	for _, id := range ataWearAttributeIds {
		attribute, ok := attributes[id]
		if !ok {
			continue
		}

		ret := min(max(100-attribute.Value, 0), 100)
		return &ret
	}

	return nil
}

// Sums up all values which are not nil. Returns nil if there is no value at all.
func sumOptional(values ...*int64) *int64 {
	var ret *int64

	for _, value := range values {
		if value == nil {
			continue
		}

		if ret == nil {
			sum := int64(0)
			ret = &sum
		}

		*ret += *value
	}

	return ret
}
