package smartutilsgeneric

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Runs the 5 health checks on the given SMART data:
//
//  1. Overall health status
//  2. Bad or replaced media
//  3. Uncorrectable errors
//  4. Wear / remaining life
//  5. Temperature
//
// A check is skipped if the device does not report the corresponding value.
// If thresholds is nil or empty the defaults are used.
//
// Returns whether all checks passed and a description of every failed check.
func EvaluateHealth(ctx context.Context, data *SmartData, thresholds *smartutilsoptions.CheckThresholds) (bool, []string, error) {
	if data == nil {
		return false, nil, tracederrors.TracedErrorNil("data")
	}

	failedChecks := []string{}

	// Check 1: Overall health
	if !data.OverallHealthPassed {
		failedChecks = append(failedChecks, "overall health: the device reports a failing SMART health status")
	}

	// Check 2: Bad or replaced media
	if data.ReallocatedSectors != nil {
		maxSectors := thresholds.GetMaxReallocatedSectors()
		if *data.ReallocatedSectors > maxSectors {
			failedChecks = append(failedChecks, fmt.Sprintf("bad media: '%d' reallocated sectors / grown defects exceed the maximum of '%d'", *data.ReallocatedSectors, maxSectors))
		}
	}

	if data.AvailableSparePercent != nil {
		minSpare, isSet := thresholds.GetMinAvailableSparePercent()
		if !isSet && data.AvailableSpareThresholdPercent != nil {
			minSpare = *data.AvailableSpareThresholdPercent
			isSet = true
		}

		if isSet && *data.AvailableSparePercent < minSpare {
			failedChecks = append(failedChecks, fmt.Sprintf("bad media: available spare '%d%%' is below the minimum of '%d%%'", *data.AvailableSparePercent, minSpare))
		}
	}

	// Check 3: Uncorrectable errors
	if data.UncorrectableErrors != nil {
		maxErrors := thresholds.GetMaxUncorrectableErrors()
		if *data.UncorrectableErrors > maxErrors {
			failedChecks = append(failedChecks, fmt.Sprintf("uncorrectable errors: '%d' errors exceed the maximum of '%d'", *data.UncorrectableErrors, maxErrors))
		}
	}

	// Check 4: Wear
	if data.WearPercent != nil {
		maxWear := thresholds.GetMaxWearPercent()
		if *data.WearPercent > maxWear {
			failedChecks = append(failedChecks, fmt.Sprintf("wear: '%d%%' used exceeds the maximum of '%d%%'", *data.WearPercent, maxWear))
		}
	}

	// Check 5: Temperature
	if data.TemperatureCelsius != nil {
		maxTemperature := thresholds.GetMaxTemperatureCelsius()
		if *data.TemperatureCelsius > maxTemperature {
			failedChecks = append(failedChecks, fmt.Sprintf("temperature: '%d' C exceeds the maximum of '%d' C", *data.TemperatureCelsius, maxTemperature))
		}
	}

	passed := len(failedChecks) == 0

	logging.LogInfoByCtxf(ctx, "SMART evaluation of device '%s' finished. Passed='%t'. Failed checks: %v", data.Device, passed, failedChecks)

	return passed, failedChecks, nil
}
