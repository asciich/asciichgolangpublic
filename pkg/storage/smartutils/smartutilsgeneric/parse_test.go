package smartutilsgeneric_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
)

const ataSsdJson = `{
  "smartctl": {"exit_status": 0},
  "device": {"name": "/dev/sda", "protocol": "ATA"},
  "model_name": "Test SSD",
  "serial_number": "X1",
  "firmware_version": "FW1",
  "rotation_rate": 0,
  "smart_status": {"passed": true},
  "temperature": {"current": 35},
  "power_on_time": {"hours": 1234},
  "ata_smart_attributes": {"table": [
    {"id": 5, "value": 100, "raw": {"value": 2}},
    {"id": 177, "value": 98, "raw": {"value": 10}},
    {"id": 197, "value": 100, "raw": {"value": 1}},
    {"id": 198, "value": 100, "raw": {"value": 3}}
  ]}
}`

const ataHddJson = `{
  "smartctl": {"exit_status": 64},
  "device": {"name": "/dev/sdb", "protocol": "ATA"},
  "model_name": "Test HDD",
  "rotation_rate": 7200,
  "smart_status": {"passed": false},
  "temperature": {"current": 41},
  "power_on_time": {"hours": 99},
  "ata_smart_attributes": {"table": [
    {"id": 5, "value": 90, "raw": {"value": 200}},
    {"id": 233, "value": 50, "raw": {"value": 0}}
  ]}
}`

const nvmeJson = `{
  "smartctl": {"exit_status": 0},
  "device": {"name": "/dev/nvme0", "protocol": "NVMe"},
  "model_name": "Test NVMe",
  "smart_status": {"passed": true},
  "temperature": {"current": 40},
  "nvme_smart_health_information_log": {
    "critical_warning": 0,
    "temperature": 40,
    "available_spare": 100,
    "available_spare_threshold": 10,
    "percentage_used": 3,
    "media_errors": 0,
    "power_on_hours": 500
  }
}`

const nvmeCriticalWarningJson = `{
  "device": {"name": "/dev/nvme0", "protocol": "NVMe"},
  "nvme_smart_health_information_log": {"critical_warning": 4, "temperature": 40, "media_errors": 0}
}`

const scsiJson = `{
  "smartctl": {"exit_status": 0},
  "device": {"name": "/dev/sdc", "protocol": "SCSI"},
  "model_name": "Test SAS",
  "smart_status": {"passed": true},
  "scsi_grown_defect_list": 0,
  "scsi_percentage_used_endurance_indicator": 7,
  "scsi_error_counter_log": {
    "read": {"total_uncorrected_errors": 1},
    "write": {"total_uncorrected_errors": 2},
    "verify": {"total_uncorrected_errors": 0}
  },
  "temperature": {"current": 30},
  "power_on_time": {"hours": 9}
}`

const unsupportedJson = `{
  "smartctl": {"exit_status": 4, "messages": [{"string": "Unable to detect device type", "severity": "error"}]},
  "device": {"name": "/dev/vda"}
}`

const permissionDeniedJson = `{
  "smartctl": {"exit_status": 2, "messages": [{"string": "Smartctl open device: /dev/sda failed: Permission denied", "severity": "error"}]},
  "device": {"name": "/dev/sda"}
}`

const noSuchDeviceJson = `{
  "smartctl": {"exit_status": 2, "messages": [{"string": "Smartctl open device: /dev/doesnotexist failed: No such device", "severity": "error"}]},
  "device": {"name": "/dev/doesnotexist"}
}`

func Test_ParseSmartctlJson_Ata(t *testing.T) {
	t.Run("ssd", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/sda", ataSsdJson)
		require.NoError(t, err)

		require.EqualValues(t, smartutilsgeneric.ProtocolATA, data.Protocol)
		require.EqualValues(t, "/dev/sda", data.Device)
		require.EqualValues(t, "Test SSD", data.ModelName)
		require.EqualValues(t, "X1", data.SerialNumber)
		require.EqualValues(t, "FW1", data.FirmwareVersion)
		require.True(t, data.OverallHealthPassed)

		require.NotNil(t, data.TemperatureCelsius)
		require.EqualValues(t, 35, *data.TemperatureCelsius)

		require.NotNil(t, data.PowerOnHours)
		require.EqualValues(t, 1234, *data.PowerOnHours)

		require.NotNil(t, data.ReallocatedSectors)
		require.EqualValues(t, 2, *data.ReallocatedSectors)

		require.NotNil(t, data.UncorrectableErrors)
		require.EqualValues(t, 4, *data.UncorrectableErrors, "pending (1) + offline uncorrectable (3)")

		require.NotNil(t, data.WearPercent)
		require.EqualValues(t, 2, *data.WearPercent, "100 - normalized value 98")
	})

	t.Run("hdd has no wear and a failing health status is parsed despite the exit code", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/sdb", ataHddJson)
		require.NoError(t, err)

		require.False(t, data.OverallHealthPassed)
		require.Nil(t, data.WearPercent)
		require.NotNil(t, data.ReallocatedSectors)
		require.EqualValues(t, 200, *data.ReallocatedSectors)
		require.Nil(t, data.UncorrectableErrors, "attributes 197 and 198 are not reported")
	})
}

func Test_ParseSmartctlJson_Nvme(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/nvme0", nvmeJson)
		require.NoError(t, err)

		require.EqualValues(t, smartutilsgeneric.ProtocolNVMe, data.Protocol)
		require.True(t, data.OverallHealthPassed)
		require.Nil(t, data.ReallocatedSectors)

		require.NotNil(t, data.AvailableSparePercent)
		require.EqualValues(t, 100, *data.AvailableSparePercent)
		require.NotNil(t, data.AvailableSpareThresholdPercent)
		require.EqualValues(t, 10, *data.AvailableSpareThresholdPercent)

		require.NotNil(t, data.WearPercent)
		require.EqualValues(t, 3, *data.WearPercent)

		require.NotNil(t, data.UncorrectableErrors)
		require.EqualValues(t, 0, *data.UncorrectableErrors)

		require.NotNil(t, data.TemperatureCelsius)
		require.EqualValues(t, 40, *data.TemperatureCelsius)

		require.NotNil(t, data.PowerOnHours)
		require.EqualValues(t, 500, *data.PowerOnHours)
	})

	t.Run("critical warning fails the overall health", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/nvme0", nvmeCriticalWarningJson)
		require.NoError(t, err)
		require.False(t, data.OverallHealthPassed)
	})
}

func Test_ParseSmartctlJson_Scsi(t *testing.T) {
	data, err := smartutilsgeneric.ParseSmartctlJson("/dev/sdc", scsiJson)
	require.NoError(t, err)

	require.EqualValues(t, smartutilsgeneric.ProtocolSCSI, data.Protocol)
	require.True(t, data.OverallHealthPassed)

	require.NotNil(t, data.ReallocatedSectors)
	require.EqualValues(t, 0, *data.ReallocatedSectors)

	require.NotNil(t, data.UncorrectableErrors)
	require.EqualValues(t, 3, *data.UncorrectableErrors, "read (1) + write (2) + verify (0)")

	require.NotNil(t, data.WearPercent)
	require.EqualValues(t, 7, *data.WearPercent)

	require.NotNil(t, data.TemperatureCelsius)
	require.EqualValues(t, 30, *data.TemperatureCelsius)
}

func Test_ParseSmartctlJson_Errors(t *testing.T) {
	t.Run("empty device", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("", ataSsdJson)
		require.Error(t, err)
		require.Nil(t, data)
	})

	t.Run("empty output", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/sda", "  ")
		require.Error(t, err)
		require.Nil(t, data)
		require.False(t, errors.Is(err, smartutilsgeneric.ErrSmartNotSupported))
	})

	t.Run("invalid json", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/sda", "this is not json")
		require.Error(t, err)
		require.Nil(t, data)
		require.False(t, errors.Is(err, smartutilsgeneric.ErrSmartNotSupported))
	})

	t.Run("unsupported device", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/vda", unsupportedJson)
		require.Error(t, err)
		require.Nil(t, data)
		require.ErrorIs(t, err, smartutilsgeneric.ErrSmartNotSupported)
	})

	t.Run("permission denied is not reported as unsupported", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/sda", permissionDeniedJson)
		require.Error(t, err)
		require.Nil(t, data)
		require.False(t, errors.Is(err, smartutilsgeneric.ErrSmartNotSupported))
	})

	t.Run("not existing device is not reported as unsupported", func(t *testing.T) {
		data, err := smartutilsgeneric.ParseSmartctlJson("/dev/doesnotexist", noSuchDeviceJson)
		require.Error(t, err)
		require.Nil(t, data)
		require.False(t, errors.Is(err, smartutilsgeneric.ErrSmartNotSupported))
	})
}
