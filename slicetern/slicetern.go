// Package slicetern provides safe accessors for slice elements.
//
// slicetern: 提供安全的切片元素访问函数。
package slicetern

import "github.com/yyle88/tern/internal/utils"

// V0 returns the first element of a slice, or the zero value if the slice is empty.
// V0 如果切片不为空，则返回第一个元素；否则返回零值。
func V0[T any](a []T) T {
	if len(a) > 0 {
		return a[0]
	}
	return utils.Zero[T]()
}

// VX returns the element at a given index of a slice, or the zero value if the index is out of bounds.
// VX 返回切片在指定索引的元素；如果索引越界，则返回零值。
func VX[T any](a []T, index int) T {
	if index >= 0 && index < len(a) {
		return a[index]
	}
	return utils.Zero[T]()
}
