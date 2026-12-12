package cmd

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDownloadOutputOpenError(t *testing.T) {
	err := download(".")
	var pathErr *os.PathError
	require.ErrorAs(t, err, &pathErr)
	require.Equal(t, ".", pathErr.Path)
}
