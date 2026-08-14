package reset

import (
	"testing"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/vars"
	"github.com/jyoliar-careerhub/careerhub-posting-service/test/tinit"
	"github.com/stretchr/testify/require"
)

func TestReset(t *testing.T) {
	tinit.InitDB(t)
	_, err := vars.Variables()
	require.NoError(t, err)

}
