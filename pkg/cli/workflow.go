//ff:type feature=cli type=model
//ff:what workflow — holds counters for one generated command and its current session.

package cli

type workflow struct {
	*turnRuntime
	processed int64
	outages   int
}
