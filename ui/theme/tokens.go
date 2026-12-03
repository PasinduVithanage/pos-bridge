package theme

import "github.com/terracode/pos-device-bridge/internal/config"

const (
	PrimaryGreen uint32 = 0x218B09
	DeepGreen    uint32 = 0x176D03
	MidGreen     uint32 = 0x258D0D
	BrightGreen  uint32 = 0x4CB834
)

type Tokens struct {
	Background, Surface, Elevated, Text, Muted, Border, Primary, Focus uint32
	Sidebar, SidebarHover, SidebarText, Success, Danger                uint32
}

func For(v config.Theme, systemDark bool) Tokens {
	dark := v == config.ThemeDark || (v == config.ThemeSystem && systemDark)
	if dark {
		return Tokens{0x000000, 0x0A0A0A, 0x111111, 0xFFFFFF, 0xC8C8C8, 0x333333, PrimaryGreen, BrightGreen, 0x123B06, 0x1A5710, 0xFFFFFF, 0x51A13D, 0x4242D6}
	}
	return Tokens{0xF7FAF7, 0xFFFFFF, 0xEEF6EF, 0x171717, 0x555555, 0xD9E2D9, PrimaryGreen, DeepGreen, 0x123B06, 0x1A5710, 0xFFFFFF, 0x51A13D, 0x4242D6}
}
