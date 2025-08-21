package main

import (
	"matrix-hospitable-bridge/pkg/connector"
	
	"maunium.net/go/mautrix/bridgev2/matrix/mxmain"
)

var (
	// These will be filled by the build system
	Tag       = "unknown"
	Commit    = "unknown"
	BuildTime = "unknown"
)

func main() {
	m := mxmain.BridgeMain{
		Name:        "mautrix-hospitable",
		Description: "A Matrix bridge for Hospitable property management system",
		URL:         "https://github.com/keithah/matrix-hospitable-bridge",
		Version:     "0.1.0",
		Connector:   &connector.HospitableConnector{},
	}
	m.InitVersion(Tag, Commit, BuildTime)
	m.Run()
}