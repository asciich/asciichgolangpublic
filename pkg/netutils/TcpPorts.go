package netutils

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/datetime"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Check if a TCP port on the given hostnameOrIp with given portNumber is open.
// The evaluation is done by opening a TCP socket and close it again.
func IsTcpPortOpen(ctx context.Context, hostnameOrIp string, port int) (isOpen bool, err error) {
	hostnameOrIp = strings.TrimSpace(hostnameOrIp)
	if hostnameOrIp == "" {
		return false, tracederrors.TracedErrorEmptyString("hostnameOrIp")
	}

	if port <= 0 {
		return false, tracederrors.TracedErrorf("Invalid port number '%d'.", port)
	}

	portString := strconv.Itoa(port)

	timeout := time.Second * 1
	connection, err := net.DialTimeout(
		"tcp",
		net.JoinHostPort(hostnameOrIp, portString),
		timeout,
	)
	if err != nil {
		isOpen = false
	} else {
		if connection != nil {
			connection.Close()
			isOpen = true
		} else {
			isOpen = false
		}
	}

	if isOpen {
		logging.LogInfoByCtxf(ctx, "Port '%d' on host '%s' is open.", port, hostnameOrIp)
	} else {
		logging.LogInfoByCtxf(ctx, "Port '%d' on host '%s' is NOT open.", port, hostnameOrIp)
	}

	return isOpen, nil
}

func WaitTcpPortOpen(ctx context.Context, hostnameOrIp string, port int, maxWait time.Duration) error {
	if hostnameOrIp == "" {
		return tracederrors.TracedErrorEmptyString("hostnameOrIp")
	}

	if port <= 0 {
		return tracederrors.TracedErrorf("Invalid port number: %d", port)
	}

	logging.LogInfoByCtxf(ctx, "Wait for TCP port '%d' on '%s' open started.", port, hostnameOrIp)

	tStart := time.Now()

	var isOpen bool
	var err error
	var counter int
	for {
		isOpen, err = IsTcpPortOpen(ctx, hostnameOrIp, port)
		if err != nil {
			return err
		}

		if isOpen {
			break
		}

		if time.Since(tStart) > maxWait {
			break
		}

		const wait = 100 * time.Millisecond
		if counter%10 == 0 {
			logging.LogInfoByCtxf(ctx, "Wait another '%v' for TCP port '%d' open on '%s'.", wait, port, hostnameOrIp)

		}
		if err := datetime.WaitOrContextDone(ctx, wait); err != nil {
			return tracederrors.TracedErrorf("Wait for TCP port '%d' on '%s' open failed: %w", port, hostnameOrIp, err)
		}
		counter += 1
	}

	if !isOpen {
		return tracederrors.TracedErrorf("Wait for TCP port '%d' on '%s' open failed. Port is still not open.", port, hostnameOrIp)
	}

	logging.LogInfoByCtxf(ctx, "Wait for TCP port '%d' on '%s' open finished.", port, hostnameOrIp)

	return nil
}

func IsTcpPortAvailableForListening(ctx context.Context, port int) (bool, error) {
	if port <= 0 {
		return false, tracederrors.TracedErrorf("Invalid port number '%d", port)
	}

	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		if opErr, ok := err.(*net.OpError); ok && opErr.Op == "listen" {
			logging.LogInfoByCtxf(ctx, "Port %d is already in use.", port)
			return false, nil
		}
		fmt.Printf("Error checking port %d: %v\n", port, err)
		return false, tracederrors.TracedErrorf("Failed to check for port '%d' available: %w", port, err)
	}
	err = ln.Close()
	if err != nil {
		return false, tracederrors.TracedErrorf("Unable to close port '%d' opened for checking availability", port)
	}

	logging.LogInfoByCtxf(ctx, "Port '%d' is available for listening.", port)
	return true, nil
}

func WaitPortAvailableForListening(ctx context.Context, port int) error {
	if port <= 0 {
		return tracederrors.TracedErrorf("Invalid port number '%d", port)
	}

	logging.LogInfoByCtxf(ctx, "Wait for port '%d' available for listening started.", port)

	for {
		err := ctx.Err()
		if err != nil {
			return tracederrors.TracedErrorf("Wait for port %d available for listening failed: %w", port, err)
		}

		isAvailable, err := IsTcpPortAvailableForListening(contextutils.WithSilent(ctx), port)
		if err != nil {
			return err
		}

		if isAvailable {
			break
		}

		if err := datetime.WaitOrContextDone(ctx, time.Millisecond*50); err != nil {
			return tracederrors.TracedErrorf("Wait for port %d available for listening failed: %w", port, err)
		}
	}

	logging.LogInfoByCtxf(ctx, "Wait for port '%d' available for listening finished. The port is availabe for listening.", port)
	return nil
}

// GetNextFreePort finds the next free TCP port starting from startPort.
// It tries ports sequentially until it finds one that's available or reaches 65535.
func GetNextFreePort(ctx context.Context, startPort int) (int, error) {
	if startPort <= 0 || startPort > 65535 {
		return 0, tracederrors.TracedErrorf("Invalid start port '%d'. Port must be between 1 and 65535", startPort)
	}

	for port := startPort; port <= 65535; port++ {
		addr := fmt.Sprintf(":%d", port)
		listener, err := net.Listen("tcp", addr)
		if err != nil {
			continue // Port is in use, try next
		}
		listener.Close()
		logging.LogInfoByCtxf(ctx, "Next free port found with start port = %d is %d.", startPort, port)
		return port, nil
	}
	return 0, tracederrors.TracedErrorf("no free port found starting from %d", startPort)
}
