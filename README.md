# esp32-tinygo-ota

[![Go Reference](https://pkg.go.dev/badge/github.com/nicksardo/esp32-tinygo-ota.svg)](https://pkg.go.dev/github.com/nicksardo/esp32-tinygo-ota)

Minimal runtime support for a TinyGo (or Go) application running in an ESP32 OTA slot to reboot into a `factory` OTA updater partition via a lightweight HTTP/1.1 server or direct function call.

`factoryota` depends only on the Go standard library (plus TinyGo's `runtime/volatile` on ESP32 targets) and avoids `net/http` to keep binary size small on microcontrollers.

## Supported Targets

| Target | Build Tags | Reset Mechanism |
| :--- | :--- | :--- |
| ESP32 | `tinygo && esp32` | `RTC_CNTL_OPTIONS0_REG` (`0x3FF48000`) |
| ESP32-S2 | `tinygo && esp32s2` | `RTC_CNTL_OPTIONS0_REG` (`0x3F408000`) |
| ESP32-C3 / ESP32-S3 | `tinygo && (esp32c3 \|\| esp32s3)` | `RTC_CNTL_OPTIONS0_REG` (`0x60008000`) |
| ESP32-C6 | `tinygo && esp32c6` | `LP_AON_SYS_CFG_REG` (`0x600B1034`) |
| Host / tests | All other builds | Calls `factoryota.OnReboot` stub |

## Install

```sh
go get github.com/nicksardo/esp32-tinygo-ota
```

## Usage

### Start the default HTTP server

After initializing Wi-Fi / networking, serve the default `/factory` trigger endpoint:

```go
package main

import "github.com/nicksardo/esp32-tinygo-ota" // package factoryota

func main() {
	// ... bring up Wi-Fi / netdev first ...

	go func() {
		if err := factoryota.ListenAndServe(":80"); err != nil {
			println("factoryota:", err.Error())
		}
	}()

	select {}
}
```

### Custom server configuration

Use `Server` to customize the route, reboot delay, pre-reboot hook, or to pass a custom `net.Listener`:

```go
ln, err := net.Listen("tcp", ":8080")
if err != nil {
	panic(err)
}

srv := &factoryota.Server{
	Path:        "/factory",              // default: "/factory"
	RebootDelay: 250 * time.Millisecond,  // default: 250ms (allows HTTP 200 to flush)
	BeforeReboot: func() {
		// optional cleanup before software reset
	},
}
_ = srv.Serve(ln)
```

### Trigger directly without HTTP

```go
factoryota.RebootToFactory() // writes RTCMagic and resets; does not return on ESP32
```

## HTTP Endpoints

| Request | Response | Behavior |
| :--- | :--- | :--- |
| `GET /` | `200 OK` | Status message with instructions |
| `POST /factory` | `200 OK` | Waits `RebootDelay`, calls `BeforeReboot`, reboots to factory |
| Other method on `/factory` | `405 Method Not Allowed` | Includes `Allow: POST` |
| Other paths | `404 Not Found` | — |

Trigger from the command line:

```sh
curl -X POST http://<device-ip>/factory
```

## Bootloader Contract

`RebootToFactory` writes `RTCMagic` (`0x4F544131`, ASCII `"OTA1"`) to RTC/LP SRAM at `RTCFlagAddr` (`0x50001FF0`) and performs a software system reset. Your custom second-stage bootloader should check `0x50001FF0` on boot, clear the flag, and boot the `factory` partition when the magic value matches.

## Testing

On non-ESP32 builds, `RebootToFactory` invokes `factoryota.OnReboot` instead of touching hardware registers. Run unit tests with:

```sh
go test -v ./...
```

## License

MIT — see [LICENSE](LICENSE).
