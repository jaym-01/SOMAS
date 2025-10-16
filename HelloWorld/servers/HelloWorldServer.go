package servers

import (
	"time"

	"github.com/MattSScott/basePlatformSOMAS/v2/pkg/server"

	"helloworld/agents"
)

func CreateHelloWorldServer(numAgents, iterations, turns int, maxDuration time.Duration, agentBandwidth int) *HelloWorldServer {
	serv := &HelloWorldServer{
		BaseServer: server.CreateBaseServer[agents.IHelloWorldAgent](iterations, turns, maxDuration, agentBandwidth),
	}

	for i := 0; i < numAgents; i++ {
		serv.AddAgent(agents.CreateHelloWorldAgent(serv))
	}

	serv.SetGameRunner(serv)
	return serv
}
