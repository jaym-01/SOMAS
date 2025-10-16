package agents

import "github.com/MattSScott/basePlatformSOMAS/v2/pkg/message"

type WorldMessage struct {
	message.BaseMessage
}

func (hwa *HelloWorldAgent) CreateWorldMessage() *WorldMessage {
	return &WorldMessage{
		// embed base message
		BaseMessage: hwa.CreateBaseMessage(),
	}
}

func (d *WorldMessage) InvokeMessageHandler(ag IHelloWorldAgent) {
	ag.HandleWorldMessage(*d)
}
