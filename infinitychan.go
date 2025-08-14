package infinitychan

func MakeInfinityChan() (
	chan<- interface{},
	<-chan interface{},
) {
	chIn := make(chan interface{})
	chOut := make(chan interface{})
	go func() {
		var buffer []interface{}
	loop:
		for {
			packet, ok := <-chIn
			if !ok {
				break loop
			}
			select {
			case chOut <- packet:
				continue
			default:
			}
			buffer = append(buffer, packet)
			for len(buffer) > 0 {
				select {
				case packet, ok := <-chIn:
					if !ok {
						break loop
					}
					buffer = append(buffer, packet)
				case chOut <- buffer[0]:
					buffer = buffer[1:]
				}
			}
		}
		for len(buffer) > 0 {
			chOut <- buffer[0]
			buffer = buffer[1:]
		}
		close(chOut)
	}()
	return chIn, chOut
}
