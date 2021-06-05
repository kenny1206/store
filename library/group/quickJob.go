package group

type quickJob struct {
	run       func() error
	interrupt func(error)
}

func (j *quickJob) Run() error {
	return j.run()
}

func (j *quickJob) Interrupt(err error) {
	j.interrupt(err)
}

func NewQuickJob(run func() error, interrupt func(err error)) *quickJob {
	return &quickJob{
		run:       run,
		interrupt: interrupt,
	}
}
