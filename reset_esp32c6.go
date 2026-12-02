//go:build tinygo && esp32c6

package factoryota

import (
	"runtime/volatile"
	"unsafe"
)

// LP_AON_SYS_CFG_REG (0x600B1034), bit 31 = LP_AON_HPSYS_SW_RESET.
// Resets the high-power system while preserving LP SRAM (0x50000000-0x50003FFF).
const (
	lpAonSysCfgReg    uintptr = 0x600B1034
	lpAonHpsysSwReset uint32  = 1 << 31
)

func rebootToFactory() {
	flag := (*volatile.Register32)(unsafe.Pointer(RTCFlagAddr))
	flag.Set(RTCMagic)

	sysCfg := (*volatile.Register32)(unsafe.Pointer(lpAonSysCfgReg))
	sysCfg.SetBits(lpAonHpsysSwReset)

	for {
	}
}
