package main

import (
	"time"

	"helloworld/servers"
)

func main() {
	serv := servers.CreateHelloWorldServer(4, 1, 1, time.Millisecond, 100)
	// toggle message diagnostics
	serv.ReportMessagingDiagnostics()
	// begin simulation
	serv.Start()
}
