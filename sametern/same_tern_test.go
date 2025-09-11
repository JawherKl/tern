package sametern_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yyle88/tern/sametern"
)

func TestVCV(t *testing.T) {
	require.Equal(t, "new", sametern.VCV("old", "old", "new"))
	require.Equal(t, "old", sametern.VCV("old", "xxx", "new"))
}

func TestVCF(t *testing.T) {
	require.Equal(t, "new", sametern.VCF("old", "old", func() string {
		return "new"
	}))
	require.Equal(t, "old", sametern.VCF("old", "xxx", func() string {
		return "new"
	}))
}

func TestVMV(t *testing.T) {
	require.Equal(t, "new", sametern.VMV("old", func() string {
		return "old"
	}, "new"))
	require.Equal(t, "old", sametern.VMV("old", func() string {
		return "xxx"
	}, "new"))
}

func TestVMF(t *testing.T) {
	require.Equal(t, "new", sametern.VMF("old", func() string {
		return "old"
	}, func() string {
		return "new"
	}))
	require.Equal(t, "old", sametern.VMF("old", func() string {
		return "xxx"
	}, func() string {
		return "new"
	}))
}

func TestFCV(t *testing.T) {
	require.Equal(t, "new", sametern.FCV(func() string {
		return "old"
	}, "old", "new"))
	require.Equal(t, "old", sametern.FCV(func() string {
		return "old"
	}, "xxx", "new"))
}

func TestFCF(t *testing.T) {
	require.Equal(t, "new", sametern.FCF(func() string {
		return "old"
	}, "old", func() string {
		return "new"
	}))
	require.Equal(t, "old", sametern.FCF(func() string {
		return "old"
	}, "xxx", func() string {
		return "new"
	}))
}

func TestFMV(t *testing.T) {
	require.Equal(t, "new", sametern.FMV(func() string {
		return "old"
	}, func() string {
		return "old"
	}, "new"))
	require.Equal(t, "old", sametern.FMV(func() string {
		return "old"
	}, func() string {
		return "xxx"
	}, "new"))
}

func TestFMF(t *testing.T) {
	require.Equal(t, "new", sametern.FMF(func() string {
		return "old"
	}, func() string {
		return "old"
	}, func() string {
		return "new"
	}))
	require.Equal(t, "old", sametern.FMF(func() string {
		return "old"
	}, func() string {
		return "xxx"
	}, func() string {
		return "new"
	}))
}
