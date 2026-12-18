package wifi_test

import (
	"testing"

	"github.com/alekseev-ii/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("testNew", func(t *testing.T) {
		wifi.New(NewWiFiHandle(t))
	})
}
