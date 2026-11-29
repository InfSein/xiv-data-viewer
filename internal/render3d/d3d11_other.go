//go:build !windows

package render3d

import "errors"

func newPlatformGPURenderer() (Renderer, error) {
	return nil, errors.New("当前平台使用软件渲染器")
}
