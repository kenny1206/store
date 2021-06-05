package signal

type worker struct {
}

func New() *worker {
	return &worker{}
}

func (w *worker) Run() error {
	return InterruptHandler()
}
