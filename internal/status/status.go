package status

import (
	"net"
	"time"
	"fmt"
)

func CheckStatus(addr string, timeout time.Duration) error {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return fmt.Errorf("connecting to %s: %w", addr, err)
	}
	conn.Close()
	return nil
}