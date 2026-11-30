package provider

import (
	"context"

	"golang.org/x/sync/errgroup"
)

var HealthCheckRoundHook func(targets int) func()

type HealthProbeAdmission func(context.Context) (release func())

var NewHealthProbeAdmission func() HealthProbeAdmission

type healthProbeRound struct {
	errgroup.Group
	healthCheck *HealthCheck
	version     uint32
	admit       HealthProbeAdmission
	done        func()
	stopped     bool
}

func (hc *HealthCheck) newProbeRound(version uint32, targets int) *healthProbeRound {
	round := &healthProbeRound{healthCheck: hc, version: version}
	if HealthCheckRoundHook != nil {
		round.done = HealthCheckRoundHook(targets)
	}
	if NewHealthProbeAdmission != nil {
		round.admit = NewHealthProbeAdmission()
	}
	return round
}

func (r *healthProbeRound) finish() {
	if r.done != nil {
		r.done()
	}
}

func (r *healthProbeRound) Go(run func() error) bool {
	if r.admit == nil {
		r.Group.Go(run)
		return true
	}
	hc := r.healthCheck
	if r.stopped || hc.ctx.Err() != nil || hc.version.Load() != r.version {
		return false
	}
	release := r.admit(hc.ctx)
	if release == nil {
		r.stopped = true
		return false
	}
	r.Group.Go(func() error {
		defer release()
		if hc.ctx.Err() != nil || hc.version.Load() != r.version {
			return nil
		}
		return run()
	})
	return true
}

func (bp *baseProvider) CancelHealthChecks() {
	bp.healthCheck.close()
}
