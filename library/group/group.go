package group

import (
	"errors"
	"sync"
)

type Group interface {
	Add(js ...Job) error
	Run() error
}

type Job interface {
	Run() error
}

type Interrupter interface {
	Interrupt(err error)
}

// actor implements the Job and Interrupter interfaces
//
// It is complete to be acted by group
type actor struct {
	Job
	Interrupter
}

// defaultInterrupter it would do nothing but return immediately
//
// it uses to convert a job to an actor
type defaultInterrupter struct {
}

var DefaultInterrupter = &defaultInterrupter{}

func (d *defaultInterrupter) Interrupt(_ error) {
}

var defaultError = errors.New("job closed")

// group implements the Group interface
//
// It would stop all jobs by calling Interrupt() method of them if any error happens
type State int

const (
	StateDefault = iota
	StateRunning
	StateFinished
)

type group struct {
	js chan Job
	// use wg to control exit after successfully executes
	wg *sync.WaitGroup
	m  *sync.Mutex
	// use cond to control exit when any error occurs
	c     *sync.Cond
	once  sync.Once
	err   error
	state State
}

// New create a group
//
// init its js length by count of the given Jobs

func New(ws ...Job) *group {
	wg := &sync.WaitGroup{}
	m := &sync.Mutex{}
	c := sync.NewCond(m)
	js := make(chan Job, len(ws))
	wg.Add(len(ws))
	for _, e := range ws {
		js <- e
	}
	return &group{
		js: js,
		wg: wg,
		c:  c,
		m:  m,
	}
}

// Add add jobs between New and Run, and send it to g.js to be dispatched
func (g *group) Add(js ...Job) error {
	if err := g.desireState(StateDefault); err != nil {
		return err
	}
	g.wg.Add(len(js))
	go func() {
		for _, j := range js {
			g.js <- j
		}
	}()
	return nil
}

// Run run all jobs immediately
func (g *group) Run() error {
	if err := g.desireState(StateDefault); err != nil {
		return err
	}
	go func() {
		for e := range g.js {
			a := &actor{}
			a.Job = e

			// if worker can't be interrupted, it would do nothing when receive notification
			if s, ok := e.(Interrupter); ok {
				a.Interrupter = s
			} else {
				a.Interrupter = DefaultInterrupter
			}
			g.exec(a)
		}
	}()

	g.wg.Wait()
	// release all resource after job executors completely
	g.Close(defaultError)
	return g.err
}

// desireState check if the state of group match the desired or not
func (g *group) desireState(s State) error {
	g.m.Lock()
	defer g.m.Unlock()
	if g.state == s {
		return nil
	}
	if g.state == StateFinished {
		return errors.New("group has already finished")
	}
	if g.state == StateRunning {
		return errors.New("group is running")
	}
	return errors.New("invalid state")
}

// exec execute an actor
func (g *group) exec(a *actor) {
	go func() {
		defer g.wg.Done()
		if err := a.Run(); err != nil {
			g.Close(err)
		}
	}()

	go func() {
		g.c.L.Lock()
		// waits for finished signal
		for {
			g.c.Wait()
			if err := g.desireState(StateFinished); err == nil {
				break
			}
		}
		g.c.L.Unlock()
		if g.err != defaultError {
			a.Interrupt(g.err)
		}
	}()
}

// Close change the state to StateFinished, refuse to accept new jobs and notify the actors
//
// use once to keep idempotent
func (g *group) Close(err error) {
	// once only
	g.once.Do(func() {
		g.m.Lock()
		defer g.m.Unlock()
		if err == nil {
			err = defaultError
		}
		g.err = err
		g.state = StateFinished
		// finish job group
		close(g.js)
		// notify all jobs to exit when any error occurs
		g.c.Broadcast()
	})
}
