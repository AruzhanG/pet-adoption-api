package retry

import (
	"time"
)

func Do(attempts int, baseDelay time.Duration, fn func() error) error {
	var err error

	delay := baseDelay
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		time.Sleep(delay)
		delay *= 2
	}

	return err
}
