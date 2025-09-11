// Package sametern: Match-based tern operation engine with flexible value matching
// Provides comprehensive tern operations based on matching comparisons
// Features each combination of value/function parameters to support first argument, match condition, and result
// Supports both constant and dynamic matching with efficient evaluation patterns
//
// sametern: 基于相等性的三元运算引擎，支持灵活的值匹配
// 提供基于相等比较的全面三元运算功能
// 包含第一参数、匹配条件和结果的所有值/函数参数组合
// 支持常量和动态匹配，具有高效的评估模式
package sametern

// VCV returns newValue if a equals match, otherwise returns a
// VCV 如果 a 等于 match 则返回 newValue，否则返回 a
func VCV[T comparable](a T, match T, newValue T) T {
	if a == match {
		return newValue
	}
	return a
}

// VCF returns newValue() if a equals match, otherwise returns a
// VCF 如果 a 等于 match 则返回 newValue()，否则返回 a
func VCF[T comparable](a T, match T, newValue func() T) T {
	if a == match {
		return newValue()
	}
	return a
}

// VMV returns newValue if a equals match(), otherwise returns a
// VMV 如果 a 等于 match() 则返回 newValue，否则返回 a
func VMV[T comparable](a T, match func() T, newValue T) T {
	if a == match() {
		return newValue
	}
	return a
}

// VMF returns newValue() if a equals match(), otherwise returns a
// VMF 如果 a 等于 match() 则返回 newValue()，否则返回 a
func VMF[T comparable](a T, match func() T, newValue func() T) T {
	if a == match() {
		return newValue()
	}
	return a
}

// FCV calls a(), returns newValue if result equals match, otherwise returns the result
// FCV 调用 a()，如果结果等于 match 则返回 newValue，否则返回结果
func FCV[T comparable](a func() T, match T, newValue T) T {
	value := a()
	if value == match {
		return newValue
	}
	return value
}

// FCF calls a(), returns newValue() if result equals match, otherwise returns the result
// FCF 调用 a()，如果结果等于 match 则返回 newValue()，否则返回结果
func FCF[T comparable](a func() T, match T, newValue func() T) T {
	value := a()
	if value == match {
		return newValue()
	}
	return value
}

// FMV calls a(), returns newValue if result equals match(), otherwise returns the result
// FMV 调用 a()，如果结果等于 match() 则返回 newValue，否则返回结果
func FMV[T comparable](a func() T, match func() T, newValue T) T {
	value := a()
	if value == match() {
		return newValue
	}
	return value
}

// FMF calls a(), returns newValue() if result equals match(), otherwise returns the result
// FMF 调用 a()，如果结果等于 match() 则返回 newValue()，否则返回结果
func FMF[T comparable](a func() T, match func() T, newValue func() T) T {
	value := a()
	if value == match() {
		return newValue()
	}
	return value
}
