package network

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestABindingOfANetworkCarriesOnlyItsName(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	got, refusal := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{
		Need:    spec.BindNeed{Type: "network", Name: "backend", Config: spec.Opaque{}},
		Provide: &spec.BindProvide{Node: "database", Config: spec.Opaque{}}, Deployment: "web",
	})
	want := spec.Binding{"network": map[string]any{}, "name": "backend"}
	if refusal != "" || !reflect.DeepEqual(got, want) {
		t.Errorf("the binding is %v, %q; want %v", got, refusal, want)
	}
}
