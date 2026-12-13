package realtime

// Counter adds to the day's counts; domain/stats names them. Only counts
// leave the hub: never a device, never a message.
type Counter interface {
	Add(name string, n int)
}
