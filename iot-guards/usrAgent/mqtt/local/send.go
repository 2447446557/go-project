package local

func Send(topic string, data []byte) error {
	return Pub(topic, data)
}
