package cachalot

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yikakia/cachalot/core/multicache"
	"github.com/yikakia/cachalot/internal/mocks"
	"go.uber.org/mock/gomock"
)

func TestMultiBuilder_Build(t *testing.T) {
	ctrl := gomock.NewController(t)

	l1 := mocks.NewMockCache[string](ctrl)

	mc, err := NewMultiBuilder[string]("mc", l1).
		WithFetchPolicy(multicache.FetchPolicySequential[string]).Build()

	require.Nil(t, mc)
	require.Error(t, err)

	mc, err = NewMultiBuilder[string]("mc", l1).
		WithFetchPolicy(multicache.FetchPolicySequential[string]).
		WithRequiredLoader(false).Build()

	require.NotNil(t, mc)
	require.NoError(t, err)

}
