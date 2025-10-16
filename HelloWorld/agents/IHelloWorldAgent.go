package agents

import (
	"fmt"

	"github.com/MattSScott/basePlatformSOMAS/v2/pkg/agent"
)

type IHelloWorldAgent interface {
	agent.IAgent[IHelloWorldAgent]
	CreateHelloMessage() *HelloMessage
	HandleHelloMessage(HelloMessage)
	CreateWorldMessage() *WorldMessage
	HandleWorldMessage(WorldMessage)
}

type HelloWorldAgent struct {
	*agent.BaseAgent[IHelloWorldAgent]
}

func (hwa *HelloWorldAgent) HandleHelloMessage(msg HelloMessage) {
	fmt.Printf("%s said: 'Hello'\n", hwa.GetID())
	response := WorldMessage{hwa.CreateBaseMessage()}
	hwa.SendMessage(&response, msg.Sender)
}

func (hwa *HelloWorldAgent) HandleWorldMessage(msg WorldMessage) {
	fmt.Printf("%s responded: 'World'\n", hwa.GetID())
	hwa.SignalMessagingComplete()
}

// inject methods from server into agent
func CreateHelloWorldAgent(server agent.IExposedServerFunctions[IHelloWorldAgent]) IHelloWorldAgent {
	return &HelloWorldAgent{
		BaseAgent: agent.CreateBaseAgent(server),
	}
}
