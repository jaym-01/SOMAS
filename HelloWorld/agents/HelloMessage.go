package agents

import "github.com/MattSScott/basePlatformSOMAS/v2/pkg/message"

type HelloMessage struct {
	message.BaseMessage
}

func (hwa *HelloWorldAgent) CreateHelloMessage() *HelloMessage {
	return &HelloMessage{
		// embed base message
		BaseMessage: hwa.CreateBaseMessage(),
	}
}

func (d *HelloMessage) InvokeMessageHandler(ag IHelloWorldAgent) {
	ag.HandleHelloMessage(*d)
}
