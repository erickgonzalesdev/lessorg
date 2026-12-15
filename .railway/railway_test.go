package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestProjectKeepsTheOutlineOnAVolume(t *testing.T) {
	raw, err := json.Marshal(Railway().Graph())
	if err != nil {
		t.Fatal(err)
	}
	graph := string(raw)
	for _, piece := range []string{
		`"name":"lessorg"`,
		`"repo":"erickgonzalesdev/lessorg"`,
		`"branch":"main"`,
		`"healthcheckPath":"/up"`,
		`"mountPath":"/data"`,
		`"sizeMB":1024`,
		`"numReplicas":1`,
	} {
		if !strings.Contains(graph, piece) {
			t.Fatalf("missing %s\n%s", piece, graph)
		}
	}
}
