package relay

func DeliverUnicast(devices map[string]*Device, from, to string, data []byte) {
	if device, ok := devices[from]; ok {
		select {
		case device.SendChan <- data:
		default:
		}
	}
}
