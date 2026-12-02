//go:build !(tinygo && (esp32 || esp32s2 || esp32s3 || esp32c3 || esp32c6))

package factoryota

// OnReboot is called by RebootToFactory on non-ESP32 hosts (e.g. during unit tests).
var OnReboot func()

func rebootToFactory() {
	if OnReboot != nil {
		OnReboot()
	}
}
