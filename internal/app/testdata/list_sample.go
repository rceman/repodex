package listtest

type Widget struct{}

func (w Widget) Run(x int) int {
	return x + 1
}

func Plain() {
}
