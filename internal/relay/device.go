package relay

const DefaultSendBuffer = 256

type Device struct {
	ID       string
	Name     string
	SendChan chan []byte
}

func NewDevice(id string) *Device {
	return &Device{
		ID:       id,
		SendChan: make(chan []byte, 255),
	}
}
