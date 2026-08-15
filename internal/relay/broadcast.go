package relay

func DeliverBroadcast(devices map[string]*Device, from string, data []byte) {
	for _, device := range devices {
		if device.ID == from {
			select {
			case device.SendChan <- data:
			default:
			}
		}
	}
}
