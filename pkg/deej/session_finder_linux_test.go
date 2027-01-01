package deej

import (
	"testing"

	"github.com/jfreymuth/pulse/proto"
)

func TestSinkInputProcessName(t *testing.T) {
	props := func(keysAndValues ...string) proto.PropList {
		p := proto.PropList{}
		for i := 0; i < len(keysAndValues); i += 2 {
			p[keysAndValues[i]] = proto.PropListString(keysAndValues[i+1])
		}
		return p
	}

	tests := []struct {
		name           string
		stream, client proto.PropList
		want           string
		wantOK         bool
	}{
		{"on the stream", props("application.process.binary", "brave"), nil, "brave", true},
		{"stream wins over client", props("application.process.binary", "brave"),
			props("application.process.binary", "other"), "brave", true},
		{"only on the client", props("application.name", "Spotify"),
			props("application.process.binary", "spotify"), "spotify", true},
		{"on neither", props("application.name", "Spotify"), props("application.name", "Spotify"), "", false},
		{"no client", props("application.name", "Spotify"), nil, "", false},
		{"loopback or filter", props("node.link-group", "loopback-1"),
			props("application.process.binary", "pipewire"), "", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := sinkInputProcessName(test.stream, test.client)
			if got != test.want || ok != test.wantOK {
				t.Errorf("got %q, %v; want %q, %v", got, ok, test.want, test.wantOK)
			}
		})
	}
}
