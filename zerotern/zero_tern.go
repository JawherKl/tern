// Package zerotern: Zero-value aware tern operation engine with type-safe evaluation
// Provides comprehensive tern operations based on zero-value comparisons to support comparable types
// Features each combination of value/function parameters with efficient zero-value detection
// Supports both direct value comparison and function-based value generation with deferred evaluation
//
// zerotern: 零值感知的三元运算引擎，具有类型安全评估
// 为可比较类型提供基于零值比较的全面三元运算功能
// 包含值/函数参数的所有组合，具有高效的零值检测
// 支持直接值比较和基于函数的值生成，具有惰性求值特性
package zerotern

import (
	"github.com/yyle88/tern/internal/utils"
)

// VV returns a if non-zero, otherwise returns b
// VV 如果 a 非零则返回 a，否则返回 b
func VV[T comparable](a T, b T) T {
	if a != utils.Zero[T]() {
		return a
	}
	return b
}

// VF returns a if non-zero, otherwise calls and returns b()
// VF 如果 a 非零则返回 a，否则调用并返回 b()
func VF[T comparable](a T, b func() T) T {
	if a != utils.Zero[T]() {
		return a
	}
	return b()
}

// FV calls a(), returns result if non-zero, otherwise returns b
// FV 调用 a()，如果结果非零则返回，否则返回 b
func FV[T comparable](a func() T, b T) T {
	if v := a(); v != utils.Zero[T]() {
		return v
	}
	return b
}

// FF calls a(), returns result if non-zero, otherwise calls and returns b()
// FF 调用 a()，如果结果非零则返回，否则调用并返回 b()
func FF[T comparable](a func() T, b func() T) T {
	if v := a(); v != utils.Zero[T]() {
		return v
	}
	return b()
}
