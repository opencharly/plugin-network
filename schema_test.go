package network

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestANetworkIsOnlyAName(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#NetworkType.key":     {`"backend"`: true, `"Back End"`: false},
		"#NetworkType.need":    {`{}`: true, `{"subnet":"10.0.0.0/8"}`: false, `{"exclusive":true}`: false},
		"#NetworkType.use":     {`{}`: true, `{"default":"backend"}`: false},
		"#NetworkType.provide": {`{}`: true, `{"driver":"bridge"}`: false},
	})
}
