package filetype

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOnlyTheFirstLineOfFileOutputCounts(t *testing.T) {
	output := "application/x-mach-binary; charset=binary\n - (for architecture x86_64):\tapplication/x-mach-binary; charset=binary\n"
	require.Equal(t, FileType{MimeType: "application/x-mach-binary", IsText: false}, parseFileOutput(output))
}
