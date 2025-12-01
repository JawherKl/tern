package slicetern_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yyle88/tern/slicetern"
)

func TestV0(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, 3, slicetern.V0([]int{3, 4, 5}))
		require.Equal(t, 0, slicetern.V0([]int{}))
	})

	t.Run("case-2", func(t *testing.T) {
		require.Equal(t, "a", slicetern.V0([]string{"a", "b", "c"}))
		require.Equal(t, "", slicetern.V0([]string{}))
	})

	t.Run("case-3", func(t *testing.T) {
		type T struct{ V string }
		a := []*T{{V: "a"}, {V: "b"}, {V: "c"}}
		v0 := slicetern.V0(a)
		require.NotNil(t, v0)
		require.Equal(t, "a", v0.V)
	})

	t.Run("case-4", func(t *testing.T) {
		type T struct{ V string }
		require.Nil(t, slicetern.V0([]*T{}))
		require.Nil(t, slicetern.V0[*T](nil))
	})
}

func TestVX(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		a := []int{0, 1, 2}
		require.Equal(t, 0, slicetern.VX(a, 0))
		require.Equal(t, 1, slicetern.VX(a, 1))
		require.Equal(t, 2, slicetern.VX(a, 2))
		require.Equal(t, 0, slicetern.VX(a, 3))
		require.Equal(t, 0, slicetern.VX([]int{}, 0))
	})

	t.Run("case-2", func(t *testing.T) {
		a := []string{"a", "b", "c"}
		require.Equal(t, "a", slicetern.VX(a, 0))
		require.Equal(t, "b", slicetern.VX(a, 1))
		require.Equal(t, "", slicetern.VX(a, 3))
	})

	t.Run("case-3", func(t *testing.T) {
		type T struct{ V string }
		a := []*T{{V: "a"}, {V: "b"}}
		v0 := slicetern.VX(a, 0)
		require.NotNil(t, v0)
		require.Equal(t, "a", v0.V)
		v1 := slicetern.VX(a, 1)
		require.NotNil(t, v1)
		require.Equal(t, "b", v1.V)
		v2 := slicetern.VX(a, 2)
		require.Nil(t, v2)
	})

	t.Run("case-4", func(t *testing.T) {
		type T struct{ V string }
		require.Nil(t, slicetern.VX([]*T{}, 0))
		require.Nil(t, slicetern.VX[*T](nil, 0))
	})
}
