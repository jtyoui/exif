package settings

import "errors"

var (
	ErrMissingSource  = errors.New("请先选择源文件夹")
	ErrMissingTargets = errors.New("请至少选择一个恢复目标")
)
