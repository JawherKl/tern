package zerotern

import (
	"github.com/yyle88/tern/internal/utils"
)

// SetPV sets *p to b if *p is zero value
// SetPV 如果 *p 是零值则设置 *p 为 b
func SetPV[T comparable](p *T, b T) {
	if *p == utils.Zero[T]() {
		*p = b
	}
}

// SetPF sets *p to b() if *p is zero value
// SetPF 如果 *p 是零值则设置 *p 为 b()
func SetPF[T comparable](p *T, b func() T) {
	if *p == utils.Zero[T]() {
		*p = b()
	}
}
