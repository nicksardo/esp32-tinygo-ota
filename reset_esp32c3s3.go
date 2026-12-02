//go:build tinygo && (esp32c3 || esp32s3)

package factoryota

import (
	"runtime/volatile"
	"unsafe"
)

// RTC_CNTL_OPTIONS0_REG (0x60008000), bit 31 = RTC_CNTL_SW_SYS_RST.
const (
	rtcCntlOptions0Reg uintptr = 0x60008000
	rtcCntlSwSysRst    uint32  = 1 << 31
)

func rebootToFactory() {
	flag := (*volatile.Register32)(unsafe.Pointer(RTCFlagAddr))
	flag.Set(RTCMagic)

	opt0 := (*volatile.Register32)(unsafe.Pointer(rtcCntlOptions0Reg))
	opt0.SetBits(rtcCntlSwSysRst)

	for {
	}
}
