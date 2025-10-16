package servers

import (
	"fmt"

	"github.com/MattSScott/basePlatformSOMAS/v2/pkg/server"

	"helloworld/agents"
)

type IHelloWorldServer interface {
	server.IServer[agents.IHelloWorldAgent]
}

// access methods from the server package
type HelloWorldServer struct {
	*server.BaseServer[agents.IHelloWorldAgent]
}

// have all agents’ kick-off the conversation
func (s *HelloWorldServer) RunTurn(i, j int) {
	fmt.Printf("Running iteration %v, turn %v\n", i+1, j+1)
	for _, ag := range s.GetAgentMap() {
		// compose base message
		msg := agents.HelloMessage{BaseMessage: ag.CreateBaseMessage()}
		ag.BroadcastMessage(&msg)
	}
}

// implement GameRunner
func (s *HelloWorldServer) RunStartOfIteration(iteration int) {
	fmt.Printf("Starting iteration %v\n", iteration+1)
	fmt.Println()
}

// implement GameRunner
func (s *HelloWorldServer) RunEndOfIteration(iteration int) {
	fmt.Println()
	fmt.Printf("Ending iteration %v\n", iteration+1)
}
