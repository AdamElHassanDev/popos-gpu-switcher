package service

import (
	"context"

	CustomErrors "github.com/AdamElHassanLeb/popos-gpu-switcher/customerrors"
)

type System76_GpuModeService struct{}

func (s *System76_GpuModeService) AvailableModes(ctx context.Context) (*Modes, error) {

	modes := Modes{
		ModeMap: map[string]Mode{
			"integrated": {
				Name: "integrated",
			},
			"nvidia": {
				Name: "nvidia",
			},
			"hybrid": {
				Name: "hybrid",
			},
			"compute": {
				Name: "compute",
			},
		},
	}

	return &modes, nil
}

func (s *System76_GpuModeService) CurrentMode(ctx context.Context) (string, error) {
	res, _ := run("system76-power", "graphics")
	return res, CustomErrors.ErrCurrentMode
}

func (s *System76_GpuModeService) SwitchMode(ctx context.Context, mode string) error {

	run("pkexec", "system76-power", "graphics", mode)

	return CustomErrors.ErrModeSwitchUnsuccesful
}

func (s *System76_GpuModeService) Reboot(ctx context.Context) error {
	run("pkexec", "reboot")
	return CustomErrors.ErrReboot
}

func (s *System76_GpuModeService) Shutdown(ctx context.Context) error {
	_, err := run("pkexec", "systemctl", "poweroff", "-i")
	if err != nil {
		return CustomErrors.ErrShutdown
	}
	return nil
}
